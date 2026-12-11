# KIM Snatch

The KIM Snatch operator has the following core responsibilities: 
- Dynamically managing its `MutatingWebhookConfiguration` 
- Modifying Pod resources to enforce scheduling policies

## General Architecture

![Data Model for Certificate and Webhook](./assets/block_diagram.drawio.png)

## `MutatingWebhookConfiguration` Management

![Webhook Configuration Update Flow](./assets/regenerate_webhook_configuration.drawio.png)

1. The Gardener Certificate Management Controller issues a certificate for the webhook and stores it as a Secret in the `kyma-system` namespace. This Secret contains the `ca.crt`.
2. KIM Snatch watches this specific Secret for creation or update events.
3. If it detects a change, it reads the `ca.crt`.
4. It generates a new webhook configuration, embedding the `ca.crt` into the **clientConfig.caBundle** field of its `MutatingWebhookConfiguration`.
5. KIM Snatch fetches the current `MutatingWebhookConfiguration` from the API Server.
6. If the new configuration differs from the active one, it issues an update request to the API Server.

## Pod Node Affinity Injection

KIM Snatch uses its configured webhook to implement a custom scheduling policy. It specifically targets Kyma workloads to ensure they are scheduled on appropriate nodes.

![Pod Mutation Flow](./assets/webhook.drawio.png)

1. A REST Client sends a request to the API Server to create a new object.
2. If the object is a Pod, the API Server sends an admission request to the KIM Snatch webhook endpoint.
3. KIM Snatch inspects the Pod specification to determine if it is a Kyma workload.
4. If it is identified as a Kyma workload, the operator injects a node affinity rule into the Pod's specification. This forces the Kubernetes scheduler to place the Pod on a specific set of nodes.
5. If the object is not a Pod or not a Kyma workload, no changes are made.
6. KIM Snatch returns the (potentially modified) object to the API server, which then proceeds with object creation.

## Certificate/Issuer Lifecycle

KIM Snatch does not manage Certificate/Issuer lifecycle.
For more information, see the Gardener documentation: [Certificate Management](https://github.com/gardener/cert-management).

## Webhook Server Timeouts

To protect against clients that hold connections open by sending request bodies very slowly, the webhook server enforces request deadlines. You can adjust them with the following Deployment arguments:

| Argument | Default | Description |
|---|---|---|
| `--webhook-read-timeout` | `15s` | Maximum duration for reading an entire request, including the body. Keep it above the `timeoutSeconds` of the webhook (10s by default), otherwise valid admission requests can be cut off. |
| `--webhook-write-timeout` | `30s` | Maximum duration for writing a response. 30s is the maximum `timeoutSeconds` the API server allows. |

Values must be positive durations, for example `20s`. Zero or negative values are rejected at startup, because they would disable the protection.

## Monitoring KIM Snatch Health

To ensure KIM Snatch is healthy, monitor the following key functions: 
- The dynamic webhook configuration
- The Pod mutation logic

### Key Monitoring Checklist

1. Check the KIM Snatch Pod: Ensure the `kim-snatch` Pod is in a `Running` state in its designated namespace.
2. Monitor certificate Secret: The system's stability depends on the Secret containing the webhook's certificate authority.
    * Resource to watch: The Secret named `kim-snatch-certificates` in the `kyma-system` namespace.
    * Action: Verify this Secret exists and contains a `ca.crt` key. Its absence or invalidity breaks the webhook.
3. Inspect the Webhook Configuration:
    * Resource to watch: The `MutatingWebhookConfiguration` object used by KIM Snatch.
    * Action: Check that the **caBundle** field within this configuration matches the `ca.crt` from the Secret. A mismatch causes the API Server to reject calls to the webhook.
4. Review KIM Snatch Logs: Check the logs of the `kim-snatch` Pod for errors related to reading the certificate or updating the webhook configuration.

## Troubleshooting

For troubleshooting guides, see [Troubleshooting KIM Snatch](https://github.com/kyma-project/kim-snatch/blob/main/docs/operator/troubleshooting.md).
