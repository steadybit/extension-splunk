# Changelog

## Unreleased

- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.0.31

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.0.30

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.0.29

- fix: the detector and SLO checks are in the "Monitoring" category instead of "Splunk"
- fix: texts quote values and labels with double quotes instead of single quotes
- fix: the prefill query labels of the detector and SLO checks say what they are filled with ("Detector ID", "SLO ID") instead of "Default"
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: error titles of the detector and SLO checks no longer contain the Splunk response body or the last API error of failed polls, the detail shows them
- fix: grammar of the detector and SLO check descriptions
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

## v1.0.28

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: end the Splunk check error titles without a full stop
- chore: fail the detector and SLO checks on API errors
- chore: fail the detector and SLO discoveries on API errors
- chore: import action_kit_api once in the check tests
- chore: keep the cause of a tolerated Splunk API error
- chore: let the discovery SDK log a failed Splunk discovery
- chore: log failed Splunk API calls at error level
- chore: stop passing the unused token to ghcr-cleanup (#88)
- chore: tolerate transient Splunk errors in at least once mode
- fix: authentication errors (401/403) are reported as errors in checks and discoveries instead of being evaluated as empty results
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.0.27

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit
- chore: remove invalid artifacthub.io/images annotation
- ci: restart test environments without the deployer token (#86)
- ci: stop passing unused secrets to the shared workflow (#83)

## v1.0.26

- fix: Attack (step target) events now carry the run id in `execution_id` and the experiment key in a new `experiment_key` tag. Previously `execution_id` held the experiment key, so Splunk searches that relied on that value need to be updated.
- build(deps): bump the steadybit group with 2 updates

## v1.0.25

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: The detector and SLO checks show Fail early with the other check settings
- feat: show Fail early with the other check settings

## v1.0.24

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit

## v1.0.23

- Maintenance release

## v1.0.22

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.0.21

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.20

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.0.19

- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0

## v1.0.18

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.17

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- build(deps): bump github.com/stretchr/testify from 1.12.0 to 1.12.1
- build(deps): bump golang from 1.26-alpine to 1.27-alpine

## v1.0.16

- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.0
- chore(deps): bump steadybit kits and drop Go patch pin (#65)

## v1.0.15

- feat: support filtering targets out of discovery
- fix: emit detector/SLO check metrics immediately on Start

## v1.0.14

- chore(deps): update dependencies

## v1.0.13

- Add a "Fail early" option to the detector and SLO checks. When enabled (the default, matching the previous behavior), the check fails as soon as a deviating state is observed. When disabled, the check keeps collecting events for the whole duration and only fails at the end of the step (with a past-tense message, since the state may have recovered by then).
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump github.com/steadybit/event-kit/go/event_kit_api
- build(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump go to 1.26.5 (#62)
- chore: add Claude Code workflows (#55)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(detector & SLO checks): add fail early option (#57)
- fix: guard detector/SLO checks against a missing name attribute
- fix: guard the detector and SLO checks against targets missing the name attribute instead of panicking
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#63)

## v1.0.12


## v1.0.11

- build(deps): bump alpine from 3.23 to 3.24
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#50)

## v1.0.10

- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.0.9

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.8

- Bump Go to 1.26.3
- Update dependencies

## v1.0.7

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.6

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.5

- Update dependencies

## v1.0.4

- Update dependencies

## v1.0.3

- Update dependencies

## v1.0.2

- update dependencies

## v1.0.1

- update dependencies

## v1.0.0

 - Initial release
