/*
 * Copyright 2024 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package extalertrules

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-grafana/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
)

type AlertRuleStateCheckAction struct{}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[AlertRuleCheckState]           = (*AlertRuleStateCheckAction)(nil)
	_ action_kit_sdk.ActionWithStatus[AlertRuleCheckState] = (*AlertRuleStateCheckAction)(nil)
)

type AlertRuleCheckState struct {
	AlertRuleId         string
	AlertRuleDatasource string
	AlertRuleName       string
	End                 time.Time
	ExpectedState       []string
	StateCheckMode      string
	StateCheckSuccess   bool
	FailEarly           bool
	// DeviationSeen and DeviationTitle are used in 'fail at end' mode (FailEarly = false) to remember
	// that a deviating state was observed during the step so the failure can be reported once the step ends.
	DeviationSeen  bool
	DeviationTitle string
}

func NewAlertRuleStateCheckAction() action_kit_sdk.Action[AlertRuleCheckState] {
	return &AlertRuleStateCheckAction{}
}

func (m *AlertRuleStateCheckAction) NewEmptyState() AlertRuleCheckState {
	return AlertRuleCheckState{}
}

func (m *AlertRuleStateCheckAction) Describe() action_kit_api.ActionDescription {
	return action_kit_api.ActionDescription{
		Id:          fmt.Sprintf("%s.check", TargetType),
		Label:       "Alert rule check",
		Description: "Collects information about the alert rule state and optionally verifies that the state value is the one expected.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(targetIcon),
		TargetSelection: new(action_kit_api.TargetSelection{
			TargetType:          TargetType,
			QuantityRestriction: extutil.Ptr(action_kit_api.QuantityRestrictionAll),
			SelectionTemplates: new([]action_kit_api.TargetSelectionTemplate{
				{
					Label:       "Alert rule ID",
					Description: new("Find alert rule by ID"),
					Query:       "grafana.alert-rule.id=\"\"",
				},
			}),
		}),
		Technology: new("Grafana"),

		Kind:        action_kit_api.Check,
		TimeControl: action_kit_api.TimeControlInternal,
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:         "duration",
				Label:        "Duration",
				Description:  new(""),
				Type:         action_kit_api.ActionParameterTypeDuration,
				DefaultValue: new("30s"),
				Order:        new(1),
				Required:     new(true),
			},
			{
				Name:        "expectedStateList",
				Label:       "Expected state list",
				Description: new(""),
				Type:        action_kit_api.ActionParameterTypeStringArray,
				Options: new([]action_kit_api.ParameterOption{
					action_kit_api.ExplicitParameterOption{
						Label: "Firing",
						Value: "firing",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Pending",
						Value: "pending",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Normal",
						Value: "normal",
					},
					action_kit_api.ExplicitParameterOption{
						Label: "Inactive",
						Value: "inactive",
					},
				}),
				Required: new(false),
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
				Title: "Grafana Prometheus alert rule state",
				Identity: action_kit_api.StateOverTimeWidgetIdentityConfig{
					From: "grafana.alert-rule.id",
				},
				Label: action_kit_api.StateOverTimeWidgetLabelConfig{
					From: "grafana.alert-rule.name",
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

func (m *AlertRuleStateCheckAction) Prepare(_ context.Context, state *AlertRuleCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	alertRuleId := request.Target.Attributes["grafana.alert-rule.id"]
	if len(alertRuleId) == 0 {
		return nil, new(extension_kit.ToError("Target is missing the \"grafana.alert-rule.id\" attribute", nil))
	}

	duration := request.Config["duration"].(float64)
	end := time.Now().Add(time.Millisecond * time.Duration(duration))

	var expectedState []string
	if request.Config["expectedStateList"] != nil {
		expectedState = extutil.ToStringArray(request.Config["expectedStateList"])
	}

	var stateCheckMode string
	if request.Config["stateCheckMode"] != nil {
		stateCheckMode = fmt.Sprintf("%v", request.Config["stateCheckMode"])
	}

	// Default to failing early to preserve the previous behavior for experiments that don't set this parameter.
	state.FailEarly = true
	if request.Config["failEarly"] != nil {
		state.FailEarly = extutil.ToBool(request.Config["failEarly"])
	}

	state.AlertRuleId = alertRuleId[0]
	state.AlertRuleDatasource = request.Target.Attributes["grafana.alert-rule.datasource"][0]
	state.AlertRuleName = request.Target.Attributes["grafana.alert-rule.name"][0]
	state.End = end
	state.ExpectedState = expectedState
	state.StateCheckMode = stateCheckMode

	return nil, nil
}

func (m *AlertRuleStateCheckAction) Start(ctx context.Context, state *AlertRuleCheckState) (*action_kit_api.StartResult, error) {
	statusResult, err := AlertRuleCheckStatus(ctx, state, RestyClient)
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

func (m *AlertRuleStateCheckAction) Status(ctx context.Context, state *AlertRuleCheckState) (*action_kit_api.StatusResult, error) {
	return AlertRuleCheckStatus(ctx, state, RestyClient)
}

func AlertRuleCheckStatus(ctx context.Context, state *AlertRuleCheckState, client *resty.Client) (*action_kit_api.StatusResult, error) {
	now := time.Now()

	alertRule, err := getAlertState(ctx, state, client)
	if err != nil {
		return nil, err
	}

	completed := now.After(state.End)
	var checkError *action_kit_api.ActionKitError

	if len(state.ExpectedState) > 0 {
		if state.StateCheckMode == stateCheckModeAllTheTime {
			if !slices.Contains(state.ExpectedState, alertRule.State) {
				if state.FailEarly {
					// Fail as soon as a deviating state is observed (present tense - it is deviating now).
					checkError = new(action_kit_api.ActionKitError{
						Title: fmt.Sprintf("Alert rule \"%s\" has state \"%s\" whereas \"%s\" is expected",
							alertRule.Name,
							alertRule.State,
							state.ExpectedState),
						Status: extutil.Ptr(action_kit_api.Failed),
					})
				} else {
					// Keep collecting events and remember the deviation to report it at the end of the
					// step (past tense - the state may have recovered by the time this is reported).
					state.DeviationSeen = true
					state.DeviationTitle = fmt.Sprintf("Alert rule \"%s\" had state \"%s\" whereas \"%s\" is expected",
						alertRule.Name,
						alertRule.State,
						state.ExpectedState)
				}
			}
			if !state.FailEarly && completed && state.DeviationSeen {
				checkError = new(action_kit_api.ActionKitError{
					Title:  state.DeviationTitle,
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		} else if state.StateCheckMode == stateCheckModeAtLeastOnce {
			if slices.Contains(state.ExpectedState, alertRule.State) {
				state.StateCheckSuccess = true
			}
			if completed && !state.StateCheckSuccess {
				checkError = new(action_kit_api.ActionKitError{
					Title: fmt.Sprintf("Alert rule \"%s\" didn't have status \"%s\" at least once",
						alertRule.Name,
						state.ExpectedState),
					Status: extutil.Ptr(action_kit_api.Failed),
				})
			}
		}
	}

	return &action_kit_api.StatusResult{
		Completed: completed,
		Error:     checkError,
		Metrics: &[]action_kit_api.Metric{
			*toMetric(state.AlertRuleId, alertRule, now),
		},
	}, nil
}

func getAlertState(ctx context.Context, state *AlertRuleCheckState, client *resty.Client) (*AlertRule, error) {
	var grafanaResponse AlertsStates
	uri := fmt.Sprintf("/api/prometheus/%s/api/v1/rules", state.AlertRuleDatasource)
	res, err := client.R().
		SetContext(ctx).
		SetResult(&grafanaResponse).
		Get(uri)

	if err != nil {
		return nil, extension_kit.ToError(fmt.Sprintf("Failed to retrieve alerts states from Grafana for data source %s with URI %s", state.AlertRuleDatasource, uri), err)
	}

	if !res.IsSuccess() {
		return nil, &extension_kit.ExtensionError{
			Title:  fmt.Sprintf("Grafana API responded with unexpected status code %d while retrieving alert rule states for data source %s", res.StatusCode(), state.AlertRuleDatasource),
			Detail: new(fmt.Sprintf("Full response: %s", res.String())),
		}
	}

	for _, alertGroup := range grafanaResponse.AlertsData.AlertsGroups {
		if idx := slices.IndexFunc(alertGroup.AlertsRules, func(c AlertRule) bool { return c.Name == state.AlertRuleName }); idx != -1 {
			return &alertGroup.AlertsRules[idx], nil
		}
	}

	return nil, &extension_kit.ExtensionError{
		Title:  fmt.Sprintf("Failed to retrieve your alert rule %s from Grafana for data source %s", state.AlertRuleName, state.AlertRuleDatasource),
		Detail: new(fmt.Sprintf("Full response: %s", res.String())),
	}
}

func toMetric(alertRuleID string, alertRule *AlertRule, now time.Time) *action_kit_api.Metric {
	var tooltip string
	var state string

	tooltip = fmt.Sprintf("Alert rule state is: %s", alertRule.State)
	if alertRule.State == "normal" {
		state = "success"
	} else if alertRule.State == "pending" {
		state = "warn"
	} else if alertRule.State == "inactive" {
		state = "success"
	} else if alertRule.State == "firing" {
		state = "danger"
	}

	return new(action_kit_api.Metric{
		Name: new("grafana_alert_rule_state"),
		Metric: map[string]string{
			"grafana.alert-rule.id":   alertRuleID,
			"grafana.alert-rule.name": alertRule.Name,
			"state":                   state,
			"tooltip":                 tooltip,
			"url":                     fmt.Sprintf("%s/alerting/list?search=%s", config.Config.ApiBaseUrl, url.QueryEscape(alertRule.Name)),
		},
		Timestamp: now,
		Value:     0,
	})
}
