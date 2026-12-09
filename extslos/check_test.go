// check_test.go
package extslos

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	actionApi "github.com/steadybit/action-kit/go/action_kit_api/v2"
)

// TestDescribe verifies that the action description is built as expected.
func TestDescribeCheck(t *testing.T) {
	action := &SloStateCheckAction{}
	desc := action.Describe()

	expectedID := fmt.Sprintf("%s.check", TargetType)
	if desc.Id != expectedID {
		t.Errorf("Describe() Id = %s; want %s", desc.Id, expectedID)
	}
	if desc.Label != "Check SLO alerts" {
		t.Errorf("Describe() Label = %s; want %s", desc.Label, "Check SLO alerts")
	}
	if desc.Description != "Check if the SLO have active alerts." {
		t.Errorf("Describe() Description = %s; want %s", desc.Description, "Check if the SLO have active alerts.")
	}
	if desc.TargetSelection == nil || desc.TargetSelection.TargetType != TargetType {
		t.Errorf("Describe() TargetSelection not set correctly")
	}
	if len(desc.Parameters) == 0 {
		t.Errorf("Expected at least one parameter in description")
	}
}

// TestPrepare verifies that Prepare populates the SloCheckState correctly.
func TestPrepare(t *testing.T) {
	action := &SloStateCheckAction{}
	state := action.NewEmptyState()
	req := actionApi.PrepareActionRequestBody{
		Target: &actionApi.Target{
			Attributes: map[string][]string{
				attributeID:   {"slo1"},
				attributeName: {"SLO One"},
			},
		},
		Config: map[string]any{
			"duration":           30000.0, // milliseconds
			"expectedStateList":  breachAlertsTriggered,
			"stateCheckMode":     stateCheckModeAllTheTime,
			"checkNewAlertsOnly": true,
		},
	}

	_, err := action.Prepare(context.Background(), &state, req)
	if err != nil {
		t.Fatalf("Prepare() returned error: %v", err)
	}
	if state.SloID != "slo1" {
		t.Errorf("Expected SloID 'slo1', got '%s'", state.SloID)
	}
	if state.SloName != "SLO One" {
		t.Errorf("Expected SloName 'SLO One', got '%s'", state.SloName)
	}
	if state.ExpectedState != breachAlertsTriggered {
		t.Errorf("Expected ExpectedState '%s', got '%s'", breachAlertsTriggered, state.ExpectedState)
	}
	if state.StateCheckMode != stateCheckModeAllTheTime {
		t.Errorf("Expected StateCheckMode '%s', got '%s'", stateCheckModeAllTheTime, state.StateCheckMode)
	}
	if !state.CheckNewAlertsOnly {
		t.Errorf("Expected CheckNewAlertsOnly to be true")
	}
	if state.Start.IsZero() || state.End.IsZero() {
		t.Errorf("Expected Start and End to be set")
	}
}

// newTestServer creates an HTTP test server for POST /v2/slo/search.
func newTestServer(respBody []byte, statusCode int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/slo/search" {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write(respBody)
	}))
}

// TestStatus_AllTheTime_NoResult tests SLOCheckStatus for AllTheTime mode when no SLO is found.
func TestStatus_AllTheTime_NoResult(t *testing.T) {
	now := time.Now()
	state := SloCheckState{
		SloID:              "slo1",
		SloName:            "SLO One",
		CheckNewAlertsOnly: false,
		Start:              now.Add(-time.Minute),
		End:                now.Add(time.Minute),
		ExpectedState:      breachAlertsTriggered,
		StateCheckMode:     stateCheckModeAllTheTime,
		FailEarly:          true,
	}
	// Simulate an empty response.
	respStruct := Response{
		Count:   0,
		Results: []Slo{},
	}
	respBytes, _ := json.Marshal(respStruct)
	ts := newTestServer(respBytes, http.StatusOK)
	defer ts.Close()

	client := resty.New().SetBaseURL(ts.URL)
	RestyClient = client

	statusResult, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error == nil {
		t.Errorf("Expected error due to no SLO found, got nil")
	} else if !strings.Contains(statusResult.Error.Title, "was not found") {
		t.Errorf("Unexpected error message: %s", statusResult.Error.Title)
	}
}

func TestStatus_AllTheTime_FailAtEnd(t *testing.T) {
	now := time.Now()
	state := SloCheckState{
		SloID:          "slo1",
		SloName:        "SLO One",
		Start:          now.Add(-time.Minute),
		End:            now.Add(time.Minute), // not yet completed
		ExpectedState:  breachAlertsTriggered,
		StateCheckMode: stateCheckModeAllTheTime,
		FailEarly:      false,
	}
	respBytes, _ := json.Marshal(Response{Count: 0, Results: []Slo{}})
	ts := newTestServer(respBytes, http.StatusOK)
	defer ts.Close()

	client := resty.New().SetBaseURL(ts.URL)
	RestyClient = client

	// Not completed: the deviation must not fail early.
	statusResult, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error != nil {
		t.Errorf("Expected no error before the step ends (fail early disabled), got %s", statusResult.Error.Title)
	}
	if !state.DeviationSeen {
		t.Error("Expected the deviation to be remembered")
	}

	// Completed: the remembered deviation is reported.
	state.End = now.Add(-time.Second)
	statusResult, err = SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error == nil {
		t.Fatal("Expected an error at the end of the step")
	}
	if !strings.Contains(statusResult.Error.Title, "was not found") {
		t.Errorf("Unexpected error message: %s", statusResult.Error.Title)
	}
}

// TestStatus_AllTheTime_Success tests SLOCheckStatus in AllTheTime mode when a matching SLO is found.
func TestStatus_AllTheTime_Success(t *testing.T) {
	now := time.Now()
	state := SloCheckState{
		SloID:              "slo1",
		SloName:            "SLO One",
		CheckNewAlertsOnly: false,
		Start:              now.Add(-time.Minute),
		End:                now.Add(time.Minute),
		ExpectedState:      breachAlertsTriggered,
		StateCheckMode:     stateCheckModeAllTheTime,
	}
	// Create a SLO that is returned.
	slo := Slo{
		ID:          "slo1",
		Name:        "SLO One",
		LastUpdated: now.Add(-2 * time.Minute).UnixMilli(),
	}
	respStruct := Response{
		Count:   1,
		Results: []Slo{slo},
	}
	respBytes, _ := json.Marshal(respStruct)
	ts := newTestServer(respBytes, http.StatusOK)
	defer ts.Close()

	client := resty.New().SetBaseURL(ts.URL)
	RestyClient = client

	statusResult, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error != nil {
		t.Errorf("Expected no error, got: %v", statusResult.Error)
	}
	if len(*statusResult.Metrics) != 1 {
		t.Errorf("Expected 1 metric, got %d", len(*statusResult.Metrics))
	}
}

// TestStatus_AtLeastOnce_Success tests SLOCheckStatus in AtLeastOnce mode when a matching SLO is found.
func TestStatus_AtLeastOnce_Success(t *testing.T) {
	now := time.Now()
	state := SloCheckState{
		SloID:              "slo1",
		SloName:            "SLO One",
		CheckNewAlertsOnly: false,
		Start:              now.Add(-5 * time.Minute),
		End:                now.Add(-1 * time.Minute), // completed
		ExpectedState:      breachAlertsTriggered,
		StateCheckMode:     stateCheckModeAtLeastOnce,
	}
	slo := Slo{
		ID:          "slo1",
		Name:        "SLO One",
		LastUpdated: now.Add(-4 * time.Minute).UnixMilli(),
	}
	respStruct := Response{
		Count:   1,
		Results: []Slo{slo},
	}
	respBytes, _ := json.Marshal(respStruct)
	ts := newTestServer(respBytes, http.StatusOK)
	defer ts.Close()

	client := resty.New().SetBaseURL(ts.URL)
	RestyClient = client

	statusResult, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error != nil {
		t.Errorf("Expected no error, got: %v", statusResult.Error)
	}
	if !state.StateCheckSuccess {
		t.Errorf("Expected StateCheckSuccess to be true")
	}
}

// TestStatus_AtLeastOnce_Failure tests SLOCheckStatus in AtLeastOnce mode when no matching SLO is found.
func TestStatus_AtLeastOnce_Failure(t *testing.T) {
	now := time.Now()
	state := SloCheckState{
		SloID:              "slo1",
		SloName:            "SLO One",
		CheckNewAlertsOnly: false,
		Start:              now.Add(-5 * time.Minute),
		End:                now.Add(-1 * time.Minute), // completed
		ExpectedState:      breachAlertsTriggered,
		StateCheckMode:     stateCheckModeAtLeastOnce,
	}
	respStruct := Response{
		Count:   0,
		Results: []Slo{},
	}
	respBytes, _ := json.Marshal(respStruct)
	ts := newTestServer(respBytes, http.StatusOK)
	defer ts.Close()

	client := resty.New().SetBaseURL(ts.URL)
	RestyClient = client

	statusResult, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err != nil {
		t.Fatalf("SLOCheckStatus returned error: %v", err)
	}
	if statusResult.Error == nil {
		t.Errorf("Expected error due to no matching SLO found, got nil")
	} else if !strings.Contains(statusResult.Error.Title, "didn't triggered") {
		t.Errorf("Unexpected error message: %s", statusResult.Error.Title)
	}
}

// TestStatus_ClientError tests that a client error is handled gracefully.
func TestStatus_ClientError(t *testing.T) {
	client := resty.New().SetTransport(&simulateClientErrorRoundTripper{})
	RestyClient = client

	state := SloCheckState{
		SloID:              "slo1",
		SloName:            "SLO One",
		CheckNewAlertsOnly: false,
		Start:              time.Now().Add(-5 * time.Minute),
		End:                time.Now().Add(5 * time.Minute),
		ExpectedState:      breachAlertsTriggered,
		StateCheckMode:     stateCheckModeAllTheTime,
	}
	_, err := SLOCheckStatus(context.Background(), &state, RestyClient)
	if err == nil {
		t.Errorf("Expected error due to client failure, got nil")
	}
}

func TestStatus_Non2xxResponse(t *testing.T) {
	ts := newTestServer([]byte(`{"message":"forbidden"}`), http.StatusForbidden)
	defer ts.Close()

	state := SloCheckState{
		SloID:          "slo1",
		SloName:        "SLO One",
		Start:          time.Now().Add(-5 * time.Minute),
		End:            time.Now().Add(5 * time.Minute),
		ExpectedState:  breachAlertsTriggered,
		StateCheckMode: stateCheckModeAllTheTime,
	}
	_, err := SLOCheckStatus(context.Background(), &state, resty.New().SetBaseURL(ts.URL))
	if err == nil {
		t.Fatal("Expected error for a 403 response, got nil")
	}
	if !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "forbidden") {
		t.Errorf("Expected status code and body in error, got %q", err.Error())
	}
}

func TestStatus_TransientErrorToleratedAtLeastOnce(t *testing.T) {
	ts := newTestServer([]byte(`{"message":"unavailable"}`), http.StatusServiceUnavailable)
	defer ts.Close()
	client := resty.New().SetBaseURL(ts.URL)

	state := SloCheckState{
		SloID:          "slo1",
		SloName:        "SLO One",
		Start:          time.Now().Add(-5 * time.Minute),
		End:            time.Now().Add(5 * time.Minute),
		ExpectedState:  breachAlertsTriggered,
		StateCheckMode: stateCheckModeAtLeastOnce,
	}

	// A 503 while the step runs is a poll without an observation, not a failure.
	result, err := SLOCheckStatus(context.Background(), &state, client)
	if err != nil {
		t.Fatalf("Expected a 503 to be tolerated, got %v", err)
	}
	if result.Completed || result.Error != nil {
		t.Fatalf("Expected a running check without error, got %+v", result)
	}

	// Still failing at the end: the check fails and names the last API error.
	state.End = time.Now().Add(-1 * time.Second)
	result, err = SLOCheckStatus(context.Background(), &state, client)
	if err != nil {
		t.Fatalf("Expected a 503 to be tolerated, got %v", err)
	}
	if !result.Completed || result.Error == nil || *result.Error.Status != actionApi.Failed {
		t.Fatalf("Expected a completed, failed check, got %+v", result)
	}
	if !strings.Contains(*result.Error.Detail, "Last API error") || !strings.Contains(*result.Error.Detail, "503") {
		t.Errorf("Expected the last API error in the detail, got %q", *result.Error.Detail)
	}
}

func TestStatus_TransportErrorToleratedAtLeastOnceKeepsCause(t *testing.T) {
	client := resty.New().SetTransport(&simulateClientErrorRoundTripper{})

	state := SloCheckState{
		SloID:          "slo1",
		SloName:        "SLO One",
		Start:          time.Now().Add(-5 * time.Minute),
		End:            time.Now().Add(-1 * time.Second),
		ExpectedState:  breachAlertsTriggered,
		StateCheckMode: stateCheckModeAtLeastOnce,
	}

	// A transport error has no response body: the cause is only in the error's detail and must not be lost.
	result, err := SLOCheckStatus(context.Background(), &state, client)
	if err != nil {
		t.Fatalf("Expected a transport error to be tolerated, got %v", err)
	}
	if !result.Completed || result.Error == nil || *result.Error.Status != actionApi.Failed {
		t.Fatalf("Expected a completed, failed check, got %+v", result)
	}
	if !strings.Contains(*result.Error.Detail, "forced error") {
		t.Errorf("Expected the transport error's cause in the detail, got %q", *result.Error.Detail)
	}
	if strings.Contains(*result.Error.Detail, "Full response:") {
		t.Errorf("Expected no empty 'Full response:' in the detail, got %q", *result.Error.Detail)
	}
	if strings.Contains(*result.Error.Detail, ".:") {
		t.Errorf("Expected no full stop before the cause in the detail, got %q", *result.Error.Detail)
	}
}

func TestStatus_TransientErrorFailsAllTheTime(t *testing.T) {
	ts := newTestServer([]byte(`{"message":"unavailable"}`), http.StatusServiceUnavailable)
	defer ts.Close()

	state := SloCheckState{
		SloID:          "slo1",
		SloName:        "SLO One",
		Start:          time.Now().Add(-5 * time.Minute),
		End:            time.Now().Add(5 * time.Minute),
		ExpectedState:  breachAlertsTriggered,
		StateCheckMode: stateCheckModeAllTheTime,
	}

	_, err := SLOCheckStatus(context.Background(), &state, resty.New().SetBaseURL(ts.URL))
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("Expected a 503 error in 'All the time' mode, got %v", err)
	}
}

// TestToMetric verifies that toMetric builds a metric correctly.
func TestToMetric(t *testing.T) {
	now := time.Now()
	// Use an existing Slo instance.
	slo := Slo{
		ID:   "slo1",
		Name: "SLO One",
	}
	// Case 1: expected state is noAlerts → metric state should be "info".
	metric := toMetric(noAlerts, slo, now)
	if metric == nil {
		t.Fatalf("toMetric returned nil")
	}
	expectedTooltip := fmt.Sprintf("SLO %s with %s found", slo.Name, noAlerts)
	if metric.Metric["tooltip"] != expectedTooltip {
		t.Errorf("Expected tooltip '%s', got '%s'", expectedTooltip, metric.Metric["tooltip"])
	}
	if !strings.Contains(metric.Metric["url"], slo.ID) {
		t.Errorf("Expected URL to contain '%s', got '%s'", slo.ID, metric.Metric["url"])
	}
	if metric.Metric["state"] != "info" {
		t.Errorf("Expected metric state 'info' for no alerts, got '%s'", metric.Metric["state"])
	}

	// Case 2: expected state is not noAlerts → metric state should be "danger".
	metric2 := toMetric(breachAlertsTriggered, slo, now)
	if metric2.Metric["state"] != "danger" {
		t.Errorf("Expected metric state 'danger' for breach alerts, got '%s'", metric2.Metric["state"])
	}
}
