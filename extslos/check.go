/*
 * Copyright 2025 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2025 Steadybit GmbH

package extslos

import (
	"context"
	"encoding/json"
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

type SloStateCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[SloCheckState]           = (*SloStateCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[SloCheckState] = (*SloStateCheckAction)(nil)
)

const (
	noAlerts                       = "no alerts"
	breachAlertsTriggered          = "breach alerts"
	burnRateAlertsTriggered        = "burn rate alerts"
	errorBudgetLeftAlertsTriggered = "error budget alerts"
)

type SloCheckState struct {
	SloID              string
	SloName            string
	CheckNewAlertsOnly bool
	Start              time.Time
	End                time.Time
	ExpectedState      string
	StateCheckMode     string
	StateCheckSuccess  bool
	FailEarly          bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
	// LastApiError remembers the last transient API error (transport error, 429 or 5xx) tolerated in
	// 'At least once' mode, so a check that never saw the expected state can name it.
	LastApiError string
}

func NewSloStateCheckAction() action_kit_sdk.Action[SloCheckState] {
	return &SloStateCheckAction{}
}

func (m *SloStateCheckAction) NewEmptyState() SloCheckState {
	return SloCheckState{}
}

func (m *SloStateCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", TargetType),
		Label:       "Check SLO alerts",
		Description: "Check if the SLO has active alerts.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(targetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          TargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "SLO ID",
					Description: new("Find SLO by ID"),
					Query:       "splunk.slo.id=\"\"",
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
				Name:         "checkNewAlertsOnly",
				Label:        "Check new alerts only",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeBoolean,
				DefaultValue: new("false"),
				Required:     new(false),
			},
			{
				Name:        "expectedStateList",
				Label:       "Expected SLO alerts triggered",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeString,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "No alert",
						Value: noAlerts,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Breach alert",
						Value: breachAlertsTriggered,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Burn rate alert",
						Value: burnRateAlertsTriggered,
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Error budget left alert",
						Value: errorBudgetLeftAlertsTriggered,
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
				Title: "Splunk SLO active alerts",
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
			CallInterval: new("2s"),
		}),
	}
}

func (m *SloStateCheckAction) Prepare(_ context.Context, state *SloCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	sloId := request.Target.Attributes[attributeID]
	if len(sloId) == 0 {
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

	if request.Config["checkNewAlertsOnly"] != nil {
		state.CheckNewAlertsOnly = extutil.ToBool(request.Config["checkNewAlertsOnly"])
	}

	sloName := request.Target.Attributes[attributeName]
	if len(sloName) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \""+attributeName+"\" attribute", nil))
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	state.SloID = sloId[0]
	state.SloName = sloName[0]
	state.Start = start
	state.End = end
	state.ExpectedState = expectedState
	state.StateCheckMode = stateCheckMode

	return nil, nil
}

func (m *SloStateCheckAction) Start(ctx context.Context, state *SloCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := SLOCheckStatus(ctx, state, RestyClient)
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

func (m *SloStateCheckAction) Status(ctx context.Context, state *SloCheckState) (*action_kit_api.StatusResult, error) {
	return SLOCheckStatus(ctx, state, RestyClient)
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

func SLOCheckStatus(ctx context.Context, state *SloCheckState, client *resty.Client) (*action_kit_api.StatusResult, error) {
	now := time.Now()
	breachAlertsTriggered := strings.Contains(state.ExpectedState, breachAlertsTriggered)
	burnRateAlertsTriggered := strings.Contains(state.ExpectedState, burnRateAlertsTriggered)
	errorBudgetLeftAlertsTriggered := strings.Contains(state.ExpectedState, errorBudgetLeftAlertsTriggered)

	var jsonData []byte
	var err error
	if state.ExpectedState == noAlerts {
		jsonData, err = json.Marshal(SLOSearchConfig{
			BreachAlertsTriggered:          false,
			BurnRateAlertsTriggered:        false,
			ErrorBudgetLeftAlertsTriggered: false,
			SLOIds:                         []string{state.SloID},
		})
	} else {
		jsonData, err = json.Marshal(SLOSearchConfig{
			BreachAlertsTriggered:          breachAlertsTriggered,
			BurnRateAlertsTriggered:        burnRateAlertsTriggered,
			ErrorBudgetLeftAlertsTriggered: errorBudgetLeftAlertsTriggered,
			SLOIds:                         []string{state.SloID},
		})
	}
	if err != nil {
		return nil, extension_kit.ToError("SLOCheckStatus, marshal error", err)
	}

	var slosFound Response
	res, err := client.R().
		SetContext(ctx).
		SetResult(&slosFound).
		SetBody(jsonData).
		Post("/v2/slo/search")

	var apiErr *extension_kit.ExtensionError
	transient := false
	if err != nil {
		apiErr = apiError(fmt.Sprintf("Failed to retrieve SLOs from Splunk for ID %s", state.SloID), res, err)
		transient = true
	} else if !res.IsSuccess() {
		apiErr = apiError(fmt.Sprintf("Splunk API responded with unexpected status code %d while retrieving SLOs for ID %s", res.StatusCode(), state.SloID), res, nil)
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
		log.Warn().Msgf("Tolerating a failed poll of SLO '%s' (%s), a later poll can still pass the check: %s", state.SloName, state.SloID, state.LastApiError)
		completed := now.After(state.End)
		var checkError *action_kit_api.ActionKitError
		if completed && len(state.ExpectedState) > 0 && !state.StateCheckSuccess {
			checkError = new(action_kit_api.ActionKitError{
				Title:  fmt.Sprintf("The SLO \"%s\" didn't trigger alerts of type \"%s\" at least once", state.SloName, state.ExpectedState),
				Detail: new("Last API error: " + state.LastApiError),
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
		return &action_kit_api.StatusResult{Completed: completed, Error: checkError}, nil
	}

	if state.CheckNewAlertsOnly {
		var filteredSlos []Slo
		for _, slo := range slosFound.Results {
			if time.UnixMilli(slo.LastUpdated).After(state.Start) {
				filteredSlos = append(filteredSlos, slo)
			}
		}
		slosFound.Results = filteredSlos
	}

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError

	if state.StateCheckMode == stateCheckModeAllTheTime {
		if slosFound.Count == 0 {
			// The message is already phrased in the past tense, so it reads correctly whether reported
			// immediately (fail early) or at the end of the step (fail at end).
			title := fmt.Sprintf("The SLO \"%s\" was not found with the expected state \"%s\"",
				state.SloName,
				state.ExpectedState)
			if state.FailEarly {
				checkError = new(action_kit_api.ActionKitError{
					Title:  title,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			} else {
				state.DeviationSeen = true
				state.DeviationTitle = title
			}
		}
		if !state.FailEarly && completed && state.DeviationSeen {
			checkError = new(action_kit_api.ActionKitError{
				Title:  state.DeviationTitle,
				Status: extutil.Ptr(action_kit_api.Failed),
			})
		}
	} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
		if slosFound.Count > 0 {
			state.StateCheckSuccess = true
		}

		if completed && !state.StateCheckSuccess {
			title := fmt.Sprintf("The SLO \"%s\" didn't trigger alerts of type \"%s\" at least once",
				state.SloName,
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

	var metrics []action_kit_api.Metric
	for _, slo := range slosFound.Results {
		metrics = append(metrics, *toMetric(state.ExpectedState, slo, now))
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics:   new(metrics),
	}, nil
}

func toMetric(expectedState string, slo Slo, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string
	var url string

	tooltip = fmt.Sprintf("SLO %s with %s found", slo.Name, expectedState)
	url = fmt.Sprintf("%s/#/alerts?query=%s", strings.TrimRight(strings.Replace(config.Config.ApiBaseUrl, "https://api", "https://app", 1), "/"), slo.ID)

	if expectedState == noAlerts {
		state = "info"
	} else {
		state = "danger"
	}

	return new(action_kit_api.Metric{
		Name: new("splunk_detector_incident_state"),
		Metric: map[string]string{
			"splunk.metric.id":    slo.ID + "-" + expectedState,
			"splunk.metric.label": expectedState,
			"state":               state,
			"tooltip":             tooltip,
			"url":                 url,
		},
		Timestamp: now,
		Value:     0,
	})
}
