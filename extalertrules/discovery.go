/*
 * Copyright 2024 steadybit GmbH. All rights reserved.
 */

// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2022 Steadybit GmbH

package extalertrules

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/discovery-kit/go/discovery_kit_api"
	"github.com/steadybit/discovery-kit/go/discovery_kit_commons"
	"github.com/steadybit/discovery-kit/go/discovery_kit_sdk"
	"github.com/steadybit/extension-grafana/config"
	"github.com/steadybit/extension-kit/extbuild"
)

type alertDiscovery struct {
}

var (
	_ discovery_kit_sdk.TargetDescriber    = (*alertDiscovery)(nil)
	_ discovery_kit_sdk.AttributeDescriber = (*alertDiscovery)(nil)
)

func NewAlertDiscovery() discovery_kit_sdk.TargetDiscovery {
	discovery := &alertDiscovery{}
	return discovery_kit_sdk.NewCachedTargetDiscovery(discovery,
		discovery_kit_sdk.WithRefreshTargetsNow(),
		discovery_kit_sdk.WithRefreshTargetsInterval(context.Background(), 1*time.Minute),
	)
}

func (d *alertDiscovery) Describe() discovery_kit_api.DiscoveryDescription {
	return discovery_kit_api.DiscoveryDescription{
		Id: TargetType,
		Discover: discovery_kit_api.DescribingEndpointReferenceWithCallInterval{
			CallInterval: new("1m"),
		},
	}
}

func (d *alertDiscovery) DescribeTarget() discovery_kit_api.TargetDescription {
	return discovery_kit_api.TargetDescription{
		Id:       TargetType,
		Label:    discovery_kit_api.PluralLabel{One: "Grafana alert rule", Other: "Grafana alert rules"},
		Category: new("Monitoring"),
		Version:  extbuild.GetSemverVersionStringOrUnknown(),
		Icon:     new(targetIcon),
		Table: discovery_kit_api.Table{
			Columns: []discovery_kit_api.Column{
				{Attribute: "grafana.alert-rule.name"},
				{Attribute: "grafana.alert-rule.group"},
				{Attribute: "grafana.alert-rule.datasource"},
			},
			OrderBy: []discovery_kit_api.OrderBy{
				{
					Attribute: "grafana.alert-rule.name",
					Direction: "ASC",
				},
			},
		},
	}
}

func (d *alertDiscovery) DescribeAttributes() []discovery_kit_api.AttributeDescription {
	return []discovery_kit_api.AttributeDescription{
		{
			Attribute: "grafana.alert-rule.name",
			Label: discovery_kit_api.PluralLabel{
				One:   "Alert rule",
				Other: "Alert rules",
			},
		}, {
			Attribute: "grafana.alert-rule.group",
			Label: discovery_kit_api.PluralLabel{
				One:   "Grafana alert group",
				Other: "Grafana alert groups",
			},
		}, {
			Attribute: "grafana.alert-rule.datasource",
			Label: discovery_kit_api.PluralLabel{
				One:   "Grafana data source",
				Other: "Grafana data sources",
			},
		},
	}
}

func (d *alertDiscovery) DiscoverTargets(ctx context.Context) ([]discovery_kit_api.Target, error) {
	return getAllAlertRules(ctx, RestyClient)
}

// getAllAlertRules returns an error only if every source failed (the datasource list or all
// datasources, and the Grafana-managed rules); a partial failure keeps the targets found so far.
func getAllAlertRules(ctx context.Context, client *resty.Client) ([]discovery_kit_api.Target, error) {
	result := make([]discovery_kit_api.Target, 0, 1000)
	urlParsed, _ := url.Parse(client.BaseURL)
	grafanaHost := urlParsed.Hostname()

	var errs []error
	sources := 1 // the Grafana-managed rules
	datasources, err := getAllCompatibleDatasource(ctx, client)
	if err != nil {
		sources++
		errs = append(errs, err)
	}
	sources += len(datasources)
	// for every datasource compatible
	for _, datasource := range datasources {
		var perDatasourceResponse AlertsStates
		res, err := client.R().
			SetContext(ctx).
			SetResult(&perDatasourceResponse).
			Get(fmt.Sprintf("/api/prometheus/%s/api/v1/rules", datasource.UID))

		if err != nil {
			log.Err(err).Msgf("Failed to retrieve alerts states from Grafana for datasource %s.", datasource.Name)
			errs = append(errs, fmt.Errorf("failed to retrieve alert rules of data source %s: %w", datasource.Name, err))
			continue
		}

		if res.StatusCode() != 200 && res.StatusCode() != 404 {
			log.Warn().Msgf("Grafana API responded with unexpected status code %d while retrieving alert states for datasource %s. Full response: %v",
				res.StatusCode(),
				datasource.Name,
				res.String())
			errs = append(errs, fmt.Errorf("grafana API responded with unexpected status code %d while retrieving alert rules of data source %s: %s", res.StatusCode(), datasource.Name, strings.TrimSpace(res.String())))
			continue
		} else {
			log.Trace().Msgf("Grafana response: %v", perDatasourceResponse.AlertsData)

			for _, alertGroup := range perDatasourceResponse.AlertsData.AlertsGroups {
				for _, rule := range alertGroup.AlertsRules {
					if !isAlertingRule(rule) {
						continue
					}
					Id := fmt.Sprintf("%s-%s-%s-%s", grafanaHost, datasource.Name, alertGroup.Name, rule.Name)
					result = append(result, discovery_kit_api.Target{
						Id:         Id,
						TargetType: TargetType,
						Label:      rule.Name,
						Attributes: map[string][]string{
							"grafana.alert-rule.type":       {rule.Type},
							"grafana.alert-rule.datasource": {datasource.UID},
							"grafana.alert-rule.group":      {alertGroup.Name},
							"grafana.alert-rule.name":       {rule.Name},
							"grafana.alert-rule.id":         {Id},
							"grafana.host":                  {grafanaHost},
						}})
				}
			}
		}
	}

	// add the grafana ones also
	datasource := DataSource{Name: "Grafana", Type: "grafana", UID: "grafana"}
	var grafanaAlertRules AlertsStates
	res, err := client.R().
		SetContext(ctx).
		SetResult(&grafanaAlertRules).
		Get("/api/prometheus/grafana/api/v1/rules")

	if err != nil {
		log.Err(err).Msg("Failed to retrieve Grafana-managed alerts states from Grafana.")
		errs = append(errs, fmt.Errorf("failed to retrieve Grafana-managed alert rules: %w", err))
	} else if res.StatusCode() != 200 && res.StatusCode() != 404 {
		log.Warn().Msgf("Grafana API responded with unexpected status code %d while retrieving alert states. Full response: %v",
			res.StatusCode(),
			res.String())
		errs = append(errs, fmt.Errorf("grafana API responded with unexpected status code %d while retrieving Grafana-managed alert rules: %s", res.StatusCode(), strings.TrimSpace(res.String())))
	} else {
		log.Trace().Msgf("Grafana response: %v", grafanaAlertRules.AlertsData)

		for _, alertGroup := range grafanaAlertRules.AlertsData.AlertsGroups {
			for _, rule := range alertGroup.AlertsRules {
				if !isAlertingRule(rule) {
					continue
				}
				Id := fmt.Sprintf("%s-%s-%s-%s", grafanaHost, datasource.Name, alertGroup.Name, rule.Name)
				result = append(result, discovery_kit_api.Target{
					Id:         Id,
					TargetType: TargetType,
					Label:      rule.Name,
					Attributes: map[string][]string{
						"grafana.alert-rule.type":       {rule.Type},
						"grafana.alert-rule.datasource": {datasource.UID},
						"grafana.alert-rule.group":      {alertGroup.Name},
						"grafana.alert-rule.name":       {rule.Name},
						"grafana.alert-rule.id":         {Id},
						"grafana.host":                  {grafanaHost},
					}})
			}
		}
	}

	if len(errs) == sources {
		return nil, errors.Join(errs...)
	}
	return discovery_kit_commons.ApplyAttributeExcludes(dedupeTargetsById(result), config.Config.DiscoveryAttributesExcludesAlert), nil
}

// isAlertingRule filters out recording rules: they have no alert state, so they cannot be checked.
// An empty type is kept for backwards compatibility with Grafana versions not reporting the field.
func isAlertingRule(rule AlertRule) bool {
	return rule.Type == "alerting" || rule.Type == ""
}

// dedupeTargetsById drops targets sharing an already seen id. The same rule name may appear multiple
// times within one rule group (e.g. kube-prometheus-stack defines KubePersistentVolumeFillingUp twice
// with different thresholds), but the check action resolves rules by name only, so such targets are
// interchangeable and reporting them all would create duplicate targets on the platform.
func dedupeTargetsById(targets []discovery_kit_api.Target) []discovery_kit_api.Target {
	seen := make(map[string]struct{}, len(targets))
	deduped := make([]discovery_kit_api.Target, 0, len(targets))
	for _, target := range targets {
		if _, ok := seen[target.Id]; ok {
			log.Debug().Msgf("Skipping duplicate alert rule target '%s'", target.Id)
			continue
		}
		seen[target.Id] = struct{}{}
		deduped = append(deduped, target)
	}
	return deduped
}

func getAllCompatibleDatasource(ctx context.Context, client *resty.Client) ([]DataSource, error) {
	var grafanaResponse []DataSource
	res, err := client.R().
		SetContext(ctx).
		SetResult(&grafanaResponse).
		Get("/api/datasources")

	if err != nil {
		log.Err(err).Msg("Failed to retrieve datasources from Grafana.")
		return nil, fmt.Errorf("failed to retrieve data sources: %w", err)
	}

	grafanaResponseFiltered := make([]DataSource, 0)
	if res.StatusCode() != 200 {
		log.Warn().Msgf("Grafana API responded with unexpected status code %d while retrieving alert states. Full response: %v",
			res.StatusCode(),
			res.String())
		return nil, fmt.Errorf("grafana API responded with unexpected status code %d while retrieving data sources: %s", res.StatusCode(), strings.TrimSpace(res.String()))
	} else {
		for _, ds := range grafanaResponse {
			if isAlertRuleCompatible(ds) && isDatasourceHealthy(ctx, client, ds) {
				grafanaResponseFiltered = append(grafanaResponseFiltered, ds)
			}
		}
		log.Trace().Msgf("Grafana response: %v", grafanaResponse)
		log.Trace().Msgf("Grafana filtered response: %v", grafanaResponseFiltered)
	}
	return grafanaResponseFiltered, nil
}

func isAlertRuleCompatible(ds DataSource) bool {
	// Only some datasources are compatibles with alert rules https://grafana.com/docs/grafana/latest/alerting/fundamentals/alert-rules/#data-source-managed-alert-rules
	compatibleDatasources := map[string]bool{
		"prometheus": true,
		"loki":       true,
	}
	return compatibleDatasources[ds.Type]
}

func isDatasourceHealthy(ctx context.Context, client *resty.Client, ds DataSource) bool {
	res, _ := client.R().
		SetContext(ctx).
		Get(fmt.Sprintf("/api/datasources/uid/%s/health", ds.UID))
	// Use new endpoint because of deprecated id usage: https://grafana.com/whats-new/2026-04-14-deprecated-data-source-apis-disabled-by-default/
	if res.StatusCode() != 200 {
		log.Warn().Msgf("Datasource %s is not healthy, skipping discovery of alert rules for this one..", ds.Name)
	}

	return res.StatusCode() == 200
}
