# Steadybit extension-splunk

A [Steadybit](https://www.steadybit.com/) extension to integrate [Splunk Observability Cloud](https://www.splunk.com/en_us/products/observability-cloud.html) into Steadybit.

Learn about the capabilities of this extension in
our [Reliability Hub](https://hub.steadybit.com/extension/com.steadybit.extension_splunk).

## Prerequisites

You need to have
a [Splunk Organization ingest token](https://docs.splunk.com/observability/en/admin/authentication/authentication-tokens/org-tokens.html#admin-org-tokens).
The token must have the following permissions:

- ingest custom events
- read from splunk observability cloud api

## Configuration

| Environment Variable                                         | Helm value                               | Meaning                                                                                                                  | Required | Default |
|--------------------------------------------------------------|------------------------------------------|--------------------------------------------------------------------------------------------------------------------------|----------|---------|
| `STEADYBIT_EXTENSION_ACCESS_TOKEN`                           | `splunk.accessToken`                     | The access token needed to access your splunk observability cloud api and ingest custom events.                          | Yes      |         |
| `STEADYBIT_EXTENSION_API_BASE_URL`                           | `splunk.apiBaseUrl`                      | The api url for Splunk Observability Cloud, for example `https://app.{realm}.signalfx.com/`                              | Yes      |         |
| `STEADYBIT_EXTENSION_INGEST_BASE_URL`                        | `splunk.ingestBaseUrl`                   | The ingest url for Splunk Observability Cloud, for example `https://ingest.{realm}.signalfx.com/`                        | Yes      |         |
| `STEADYBIT_EXTENSION_DISCOVERY_ATTRIBUTES_EXCLUDES_DETECTOR` | `discovery.attributes.excludes.detector` | List of Detector Attributes which will be excluded during discovery. Checked by key equality and supporting trailing "*" | No       |         |

Beyond the settings above, this extension supports the configuration common to all Steadybit
extensions:

- [extension-kit](https://github.com/steadybit/extension-kit#environment-variables) — HTTP and
  health ports, TLS and mutual TLS, unix domain socket, logging, and pprof.
- [Target Filtering](https://github.com/steadybit/discovery-kit/blob/main/docs/target-filtering.md) —
  stop the extension reporting targets you do not want.
- [Group Matching](https://github.com/steadybit/discovery-kit/blob/main/docs/target-enrichment.md#group-matching) —
  tag discovered targets with a group, so enrichment rules only match within it.

## Installation

### Kubernetes

Detailed information about agent and extension installation in kubernetes can also be found in
our [documentation](https://docs.steadybit.com/install-and-configure/install-agent/install-on-kubernetes).

#### Recommended (via agent helm chart)

All extensions provide a helm chart that is also integrated in the
[helm-chart](https://github.com/steadybit/helm-charts/tree/main/charts/steadybit-agent) of the agent.

You must provide additional values to activate this extension.

```
--set extension-splunk.enabled=true \
```

Additional configuration options can be found in
the [helm-chart](https://github.com/steadybit/extension-splunk/blob/main/charts/steadybit-extension-splunk/values.yaml)
of the
extension.

#### Alternative (via own helm chart)

If you need more control, you can install the extension via its
dedicated [helm-chart](https://github.com/steadybit/extension-splunk/blob/main/charts/steadybit-extension-splunk).

```bash
helm repo add steadybit-extension-splunk https://steadybit.github.io/extension-splunk
helm repo update
helm upgrade steadybit-extension-splunk \
    --install \
    --wait \
    --timeout 5m0s \
    --create-namespace \
    --namespace steadybit-agent \
    steadybit-extension-splunk/steadybit-extension-splunk
```

#### Restricting access to the extension

The extension executes every request it receives on its port. To only admit the Steadybit agent, enable the
NetworkPolicy of the Helm chart with `--set networkPolicy.create=true` (requires a network plugin that enforces
network policies), or configure mutual TLS. See
[Extension Network Policy](https://github.com/steadybit/helm-charts/blob/main/docs/extension/network-policy.md).

### Linux package

Use
our [agent-linux.sh script](https://docs.steadybit.com/install-and-configure/install-agent/install-on-linux-hosts)
to install the extension on your Linux machine. The script will download the latest version of the extension and install
it using the package manager.

After installing, configure the extension by editing `/etc/steadybit/extension-splunk` and then restart the service.

## Extension registration

Make sure that the extension is registered with the agent. In most cases this is done automatically. See
the [documentation](https://docs.steadybit.com/install-and-configure/install-agent/extension-registration) for more
information about extension registration and how to verify.

## Version and revision

The version and revision of the extension:

- are printed during the startup of the extension
- are added as a Docker label to the image
- are available via the `version.txt`/`revision.txt` files in the root of the image
