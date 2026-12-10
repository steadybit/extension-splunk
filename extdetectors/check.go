/*
 * Copyright 2025 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extdetectors

import (
	"context"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
	"github.com/steadybit/extension-splunk/config"
	"net/http"
	"strings"
	"time"
)

type DetectorStateCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[DetectorCheckState]           = (*DetectorStateCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[DetectorCheckState] = (*DetectorStateCheckAction)(nil)
)

const (
	NoIncident       = "No Incidents"
	Anomalous        = "ANOMALOUS"
	ManuallyResolved = "MANUALLY_RESOLVED"
	Ok               = "OK"
	Stopped          = "STOPPED"
)

type DetectorCheckState struct {
	DetectorId            string
	DetectorName          string
	CheckNewIncidentsOnly bool
	Start                 time.Time
	End                   time.Time
	ExpectedState         string
	StateCheckMode        string
	StateCheckSuccess     bool
	FailEarly             bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
	// LastApiError remembers the last transient API error (transport error, 429 or 5xx) tolerated in
	// 'At least once' mode, so a check that never saw the expected state can name it.
	LastApiError string
}

func NewDetectorStateCheckAction() action_kit_sdk.Action[DetectorCheckState] {
	return &DetectorStateCheckAction{}
}

func (m *DetectorStateCheckAction) NewEmptyState() DetectorCheckState {
	return DetectorCheckState{}
}

func (m *DetectorStateCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", TargetType),
		Label:       "Check detector incidents",
		Description: "Check if the detector has active incidents.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(targetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          TargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Detector ID",
					Description: new("Find detector by ID"),
					Query:       "splunk.detector.id=\"\"",
				},
			}),
		}),
		Technology:  new("Splunk"),
		Category:    new("Monitoring"),
		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Required:     new(true),
			},
			{
				Name:         "checkNewIncidentsOnly",
				Label:        "Check new incidents only",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("false"),
				Required:     new(false),
			},
			{
				Name:        "expectedStateList",
				Label:       "Expected incident anomaly state",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeString,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "No incidents at all",
						Value: NoIncident,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Anomalous",
						Value: Anomalous,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Manually resolved",
						Value: ManuallyResolved,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "OK",
						Value: Ok,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Stopped",
						Value: Stopped,
					},
				}),
				Required: new(true),
				Order:    new(2),
			},
			{
				Name:         "stateCheckMode",
				Label:        "Check mode",
				Description:  new("Should the step succeed if the expected state is observed at least once or all the time?"),
				Type:         action_kit_api.ActionParameterTypeString,
				DefaultValue: new(stateCheckModeAllTheTime),
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "All the time",
						Value: stateCheckModeAllTheTime,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "At least once",
						Value: stateCheckModeAtLeastOnce,
					},
				}),
				Required: new(true),
				Order:    new(3),
			},
			{
				Name:         "failEarly",
				Label:        "Fail early",
				Description:  new("If enabled, the check fails as soon as a deviating state is observed. If disabled, the check keeps collecting events for the whole duration and only fails at the end of the step. Only affects the \"All the time\" mode; \"At least once\" can only be evaluated at the end of the step."),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("true"),
				Required:     new(false),
				Order:        new(4),
			},
		},
		Widgets: new([]action_kit_api.Widget{
			action_kit_api.StateOverTimeWidget{
				Type:  action_kit_api.ComSteadybitWidgetStateOverTime,
				Title: "Splunk detector incidents state",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "splunk.metric.id",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "splunk.metric.label",
				},
				State: action_kit_api.StateOverTimeWidgetStateConfig{
					From: "state",
				},
				Tooltip: action_kit_api.StateOverTimeWidgetTooltipConfig{
					From: "tooltip",
				},
				Url: new(action_kit_api.StateOverTimeWidgetUrlConfig{
					From: new("url"),
				}),
				Value: new(action_kit_api.StateOverTimeWidgetValueConfig{
					Hide: new(true),
				}),
			},
		}),
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("1s"),
		}),
	}
}

func (m *DetectorStateCheckAction) Prepare(_ context.Context, state *DetectorCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	detectorId := request.Target.Attributes[attributeID]
	if len(detectorId) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \""+attributeID+"\" attribute", nil))
	}

	duration := request.Config["duration"].(float64)
	start := time.Now()
	end := start.Add(time.Millisecond * time.Duration(duration))

	var expectedState string
	if request.Config["expectedStateList"] != nil {
		expectedState = fmt.Sprintf("%v", request.Config["expectedStateList"])
	}

	var stateCheckMode string
	if request.Config["stateCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["stateCheckMode"])
	}

	if request.Config["checkNewIncidentsOnly"] != nil {
		state.CheckNewIncidentsOnly = extutil.ToBool(request.Config["checkNewIncidentsOnly"])
	}

	detectorName := request.Target.Attributes[attributeName]
	if len(detectorName) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \""+attributeName+"\" attribute", nil))
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	state.DetectorId = detectorId[0]
	state.DetectorName = detectorName[0]
	state.Start = start
	state.End = end
	state.ExpectedState = expectedState
	state.StateCheckMode = stateCheckMode

	return nil, nil
}

func (m *DetectorStateCheckAction) Start(ctx context.Context, state *DetectorCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := DetectorCheckStatus(ctx, state, RestyClient)
	if statusResult == nil {
		return nil, err
	}
	return &action_kit_api.StartResult{
		Artifacts: statusResult.Artifacts,
		Error:     statusResult.Error,
		Messages:  statusResult.Messages,
		Metrics:   statusResult.Metrics,
	}, err
}

func (m *DetectorStateCheckAction) Status(ctx context.Context, state *DetectorCheckState) (*action_kit_api.StatusResult, error) {
	return DetectorCheckStatus(ctx, state, RestyClient)
}

// apiError builds the error of a failed Splunk API call. The title says what failed; the detail carries the
// cause of a transport error (timeout, DNS, connection refused) and the response body, if there is one.
func apiError(title string, res *resty.Response, err error) *extension_kit.ExtensionError {
	apiErr := extension_kit.ToError(title, err)
	if body := strings.TrimSpace(res.String()); body != "" {
		detail := "Response: " + body
		if apiErr.Detail != nil && *apiErr.Detail != "" {
			detail = *apiErr.Detail + ". " + detail
		}
		apiErr.Detail = &detail
	}
	return &apiErr
}

func DetectorCheckStatus(ctx context.Context, state *DetectorCheckState, client *resty.Client) (*action_kit_api.StatusResult, error) {
	now := time.Now()
	var incidents []Incident

	uri := "/v2/detector/" + state.DetectorId + "/incidents"
	res, err := client.R().
		SetContext(ctx).
		SetResult(&incidents).
		Get(uri)

	var apiErr *extension_kit.ExtensionError
	transient := false
	if err != nil {
		apiErr = apiError(fmt.Sprintf("Failed to retrieve detector incidents from Splunk for detector %s with uri %s", state.DetectorId, uri), res, err)
		transient = true
	} else if !res.IsSuccess() {
		apiErr = apiError(fmt.Sprintf("Splunk API responded with unexpected status code %d while retrieving detector incidents for detector %s", res.StatusCode(), state.DetectorId), res, nil)
		transient = res.StatusCode() == http.StatusTooManyRequests || res.StatusCode() >= 500
	}
	if apiErr != nil {
		// A transient error is a poll without an observation where a later poll can still pass the check: in
		// 'At least once' mode, or without an expected state. Anything else, like a 4xx (wrong token or id) or
		// any error in 'All the time' mode, fails the check at once.
		if !transient || (len(state.ExpectedState) > 0 && state.StateCheckMode != stateCheckModeAtLeastOnce) {
			return nil, apiErr
		}
		// Error() keeps the detail, where a transport error carries its cause.
		state.LastApiError = apiErr.Error()
		log.Warn().Msgf("Tolerating a failed poll of detector '%s' (%s), a later poll can still pass the check: %s", state.DetectorName, state.DetectorId, state.LastApiError)
		completed := now.After(state.End)
		var checkError *action_kit_api.ActionKitError
		if completed && len(state.ExpectedState) > 0 && !state.StateCheckSuccess {
			checkError = new(action_kit_api.ActionKitError{
				Title:  fmt.Sprintf("Detector \"%s\" incidents didn't have status \"%s\" at least once", state.DetectorName, state.ExpectedState),
				Detail: new("Last API error: " + state.LastApiError),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
		return &action_kit_api.StatusResult{Completed: completed, Error: checkError}, nil
	}

	if state.CheckNewIncidentsOnly {
		var filteredIncidents []Incident
		for _, incident := range incidents {
			if time.UnixMilli(incident.AnomalyStateUpdateTimestamp).After(state.Start) {
				filteredIncidents = append(filteredIncidents, incident)
			}
		}
		incidents = filteredIncidents
	}

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError

	// recordDeviation either fails immediately (fail early) or remembers the deviation so it can be
	// reported once the step ends (fail at end, using the past-tense message since the state may have
	// recovered by then).
	recordDeviation := func(present, past string) {
		if state.FailEarly {
			checkError = new(action_kit_api.ActionKitError{
				Title:  present,
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		} else {
			state.DeviationSeen = true
			state.DeviationTitle = past
		}
	}

	if len(state.ExpectedState) > 0 {
		if state.StateCheckMode == stateCheckModeAllTheTime {
			for _, incident := range incidents {
				if state.ExpectedState != incident.AnomalyState {
					recordDeviation(
						fmt.Sprintf("One of the incidents of the detector \"%s\" has state \"%s\" whereas \"%s\" is expected",
							state.DetectorName, incident.AnomalyState, state.ExpectedState),
						fmt.Sprintf("One of the incidents of the detector \"%s\" had state \"%s\" whereas \"%s\" is expected",
							state.DetectorName, incident.AnomalyState, state.ExpectedState))
					break
				}
			}
			if state.ExpectedState != NoIncident {
				if len(incidents) == 0 {
					recordDeviation(
						fmt.Sprintf("No incidents found for detector \"%s\" whereas incident(s) with \"%s\" state is expected",
							state.DetectorName, state.ExpectedState),
						fmt.Sprintf("No incidents were found for detector \"%s\" whereas incident(s) with \"%s\" state is expected",
							state.DetectorName, state.ExpectedState))
				}
			}
			if !state.FailEarly && completed && state.DeviationSeen {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
			for _, incident := range incidents {
				if state.ExpectedState == incident.AnomalyState {
					state.StateCheckSuccess = true
				}
			}

			if completed && !state.StateCheckSuccess {
				title := fmt.Sprintf("Detector \"%s\" incidents didn't have status \"%s\" at least once",
					state.DetectorName,
					state.ExpectedState)
				checkError = new(action_kit_api.ActionKitError{
					Title:  title,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
				if state.LastApiError != "" {
					checkError.Detail = new("Some polls failed. Last API error: " + state.LastApiError)
				}
			}
		}
	}

	var metrics []action_kit_api.Metric
	for _, incident := range incidents {
		metrics = append(metrics, *toMetric(state.DetectorId, state.DetectorName, incident, now))
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toMetric(detectorID string, detectorName string, incident Incident, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string
	var url string

	tooltip = fmt.Sprintf("Detector incident state is: %s", incident.AnomalyState)
	url = fmt.Sprintf("%s/#/detector-wizard/%s/edit", strings.TrimRight(strings.Replace(config.Config.ApiBaseUrl, "https://api", "https://app", 1), "/"), detectorID)

	if incident.AnomalyState == Ok {
		state = "success"
	} else if incident.AnomalyState == Stopped {
		state = "warn"
	} else if incident.AnomalyState == ManuallyResolved {
		state = "success"
	} else if incident.AnomalyState == Anomalous {
		state = "danger"
	} else {
		state = "info"
	}

	return new(action_kit_api.Metric{
		Name: new("splunk_detector_incident_state"),
		Metric: map[string]string{
			"splunk.metric.id":    detectorID,
			"splunk.metric.label": detectorName,
			"state":               state,
			"tooltip":             tooltip,
			"url":                 url,
		},
		Timestamp: now,
		Value:     0,
	})
}
