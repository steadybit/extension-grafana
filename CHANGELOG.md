# Changelog

## Unreleased

- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.2.5

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.2.4

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.2.3

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: "data source" instead of "datasource" in the attribute label and error messages, as Grafana writes it
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.2.2

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: expect a discovery error for an untrusted certificate in e2e
- chore: log failed Grafana API calls at error level
- chore: stop passing the unused token to ghcr-cleanup (#130)
- ci: run the two e2e suites in parallel jobs, outside the audit (#132)
- fix: a failed annotation search is reported as an error; discovery reports an error when every data source fails
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.2.1

- chore(deps): bump github.com/KimMachineGun/automemlimit
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump the steadybit group with 2 updates
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#122)
- ci: restart test environments without the deployer token (#127)
- ci: stop passing unused secrets to the shared workflow (#126)

## v1.2.0

- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show Fail early with the other check settings
- feat: the Alert Rule check shows Fail early with the other check settings
- fix(chart): raise default memory to 32Mi request / 64Mi limit (#120)
- fix(chart): raise default memory to 32Mi request / 64Mi limit (was 16Mi / 32Mi), to leave room for large alert rule lists

## v1.1.16

- chore(deps): bump github.com/KimMachineGun/automemlimit

## v1.1.15

- chore(deps): bump action_kit_test to v1.4.13 (#116)
- feat: support Grafana with self-signed certificates (#114)

## v1.1.14

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.1.13

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.1.12

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.1.11

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.1.10

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.1.9

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine
- fix: bound requests to the Grafana API with a timeout (`STEADYBIT_EXTENSION_API_TIMEOUT`, default
- fix: bound the annotation search to the annotation's own time window. Searching `/api/annotations`
- fix: bound the annotation search to the annotation's time window (#105)
- fix: drain queued annotations on shutdown so a rolling restart does not silently discard them.
- fix: reject an `experiment-step-completed` event without step execution data instead of panicking.
- fix: stop calling the Grafana API on the request goroutine (#104)
- fix: the experiment event listeners no longer call the Grafana API on the request goroutine.

## v1.1.8

- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#101)
- chore(deps): bump steadybit kits and drop Go patch pin (#102)

## v1.1.7

- chore(deps): bump github.com/jarcoal/httpmock from 1.4.1 to 1.4.2
- feat: support filtering targets out of discovery
- fix(alert rule discovery): deduplicate targets and exclude recording rules (#99)
- fix: emit the alert rule state metric immediately on Start (#100)

## v1.1.7

- fix(alert rule discovery): deduplicate targets sharing the same id — the same rule name can appear multiple times within one Prometheus rule group (e.g. kube-prometheus-stack), which created duplicate targets on the platform
- fix(alert rule discovery): exclude recording rules from discovery — they have no alert state and cannot be checked

## v1.1.6

- chore(deps): update dependencies

## v1.1.5

- Add a "Fail early" option to the alert rule check. When enabled (the default, matching the previous behavior), the check fails as soon as a deviating state is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step.
- chore(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- chore(deps): bump go to 1.26.5 (#94)
- chore(deps): bump go-openapi/swag/loading to fix go mod tidy (#96)
- chore: add Claude Code workflows (#92)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(alert rule check): add fail early option (#93)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#95)

## v1.1.4

- chore(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#88)
- chore(deps): update dependencies
- fix: write ended_time tag on patch and keep timestamp tags untruncated

## v1.1.3

- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.1.2

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.1.1

- Bump Go to 1.26.3

## v1.0.13

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.12

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.11

- Update dependencies

## v1.0.9

- Update dependencies

## v1.0.8

- Fix nil pointer in grafana error handling
- Update dependencies

## v1.0.7

- Update dependencies

## v1.0.6

- Update dependencies

## v1.0.5

- Update dependencies

## v1.0.4

- Use uid instead of name for user statement in Dockerfile

## v1.0.1

- Fix for better handling of annotations
- Fix to handle multiple grafana targets
- Update dependencies

## v1.0.0

- Add support for Grafana Alert Rules
	- Discovery of Alert rules
 	- Check alert rules states
- Add support for Grafana annotations
	- Send Steadybit events as annotations
