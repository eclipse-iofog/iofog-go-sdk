---
title: NATS control plane
description: Reference for the Controller client methods that manage NATS accounts, users, MQTT bearers, bootstrap and account and user rules.
audience: developer
---

# NATS control plane

These methods live on `client.Client` under `/api/v3/nats`. They manage accounts, users, and rules. They do not publish or subscribe. Application data uses a NATS client with the creds this API returns.

`GetNatsBootstrap` returns HTTP 403 unless the Controller is running on the Kubernetes control plane. The response includes operator JWT, public key, and seed, plus system account JWT, public key, and system user creds (`sysUserCredsBase64`). Treat the seed and creds as secrets.

`JwtBundle` (`jwtBundle`) in the same response holds the complete set of account claims for the hub, the system account included. It is a map with the keys `<account public key>.jwt` for each account and `<account public key>.delete-claim` for each deleted one. Load it before the first NATS server starts, so that the server knows the accounts of existing streams. The map is nil when the Controller does not send the field. Use `SystemAccountJwt` and `SystemAccountPublicKey` then.

## Operator and hub

| Method | HTTP |
| --- | --- |
| `GetNatsOperator() (NatsOperatorResponse, error)` | `GET /nats/operator` |
| `RotateNatsOperator()` | `POST /nats/operator/rotate` |
| `GetNatsBootstrap() (NatsBootstrapResponse, error)` | `GET /nats/bootstrap` |
| `GetNatsHub() (NatsHubResponse, error)` | `GET /nats/hub` |
| `UpsertNatsHub(*NatsHubRequest)` | `PUT /nats/hub` |
| `RemoveNatsHubPeers(*NatsHubPeersRemoveRequest) (NatsHubPeersRemoveResponse, error)` | `POST /nats/hub/peers/remove` |

`NatsOperatorResponse`: `name`, `publicKey`, `jwt`.

`NatsHubResponse`: `host`, `serverPort`, `clusterPort`, `leafPort`, `mqttPort`, `httpPort`. The request uses pointers so omitted fields stay out of the JSON.

### Remove hub peers

`RemoveNatsHubPeers` removes NATS servers that are gone for good from the JetStream cluster. It works on every control plane. Use it for:

- Hub pods, after the hub scales down on Kubernetes.
- Agents whose NATS server is gone but still counted as a member.

`NatsHubPeersRemoveRequest`: `servers`, the NATS server names. A hub pod is `nats-<N>`. The server of an agent has the agent's name. Send at least one name and no duplicates.

`NatsHubPeersRemoveResponse`: `removed` lists the servers this call removed. `notMembers` lists the servers that were not JetStream peers. A misspelled name also ends up there, not in an error. After a success, none of the named servers is a peer and the storage of removed hub pods can be deleted.

| Status | Error type | Meaning | Retry |
| --- | --- | --- | --- |
| 400 | `*HTTPError` | The list is empty or has duplicates, or a name is empty or longer than 255 characters. | No |
| 403 | `*HTTPError` | The role lacks the `update` verb on `natsHub`. | No |
| 404 | `*NotFoundError` | The Controller does not have this endpoint. | No |
| 409 | `*HTTPError` | Nothing was removed. See the causes below. | Depends on the cause |
| 503 | `*HTTPError` | The hub is unreachable, has no JetStream leader, or is changing another member. Some peers may already be gone. | Later, with the same list |

Read the status from `HTTPError.Code` with `errors.As`. See [Errors and retries](errors.md).

Causes of a 409:

| Cause | What to do |
| --- | --- |
| A server is still online. | Retry after it has shut down. |
| A hub pod is still within the hub's replica count. | Scale down the hub first. |
| An agent runs a NATS server under that name. | Leave the name out. The server is in use. |
| An agent is named while the last NATS server runs without a cluster. | Retry when a second server has joined. |
| A hub pod is named and the hub StatefulSet does not exist. | Check the hub deployment. |
| The hub is neither on Kubernetes nor an agent. | The Controller can't remove peers from this hub. |

Without a majority of the JetStream peers online, the hub has no leader and a retry after 503 does not help. To avoid that, scale down one server at a time and remove its peer before the next.

The Controller can take longer than the default client timeout of 10 seconds. Set `Options.Timeout` higher, or repeat the call with the same list after a timeout. Repeating is safe.

## Accounts and users

Accounts are keyed by application name.

| Method | HTTP |
| --- | --- |
| `ListNatsAccounts` | `GET /nats/accounts` |
| `GetNatsAccount(appName)` | `GET /nats/accounts/{appName}` |
| `EnsureNatsAccount(appName, *NatsEnsureAccountRequest)` | `POST /nats/accounts/{appName}` |
| `ListNatsUsers` | `GET /nats/users` |
| `ListNatsAccountUsers(appName)` | `GET /nats/accounts/{appName}/users` |
| `CreateNatsUser(appName, *NatsCreateUserRequest)` | `POST /nats/accounts/{appName}/users` |
| `GetNatsUserCreds(appName, userName)` | `GET /nats/accounts/{appName}/users/{userName}/creds` |
| `DeleteNatsUser(appName, userName)` | `DELETE /nats/accounts/{appName}/users/{userName}` |
| `CreateNatsMqttBearer(appName, *NatsCreateMqttBearerRequest)` | `POST /nats/accounts/{appName}/mqtt-bearer` |
| `DeleteNatsMqttBearer(appName, userName)` | `DELETE /nats/accounts/{appName}/mqtt-bearer/{userName}` |

`NatsEnsureAccountRequest` and the user create bodies accept optional `natsRule`. User create also accepts `name` and optional `expiresIn`.

`NatsUserCredsResponse.CredsBase64` is the creds file, base64-encoded.

`NatsAccountInfo`: `id`, `name`, `publicKey`, `jwt`, `isSystem`, optional `isLeafSystem`, optional `applicationId`.

`NatsUserInfo`: `id`, `name`, `publicKey`, `jwt`, `isBearer`, and optional account, application, and `microserviceUuid`.

Application and microservice specs carry the same switch in YAML and JSON:

```yaml
natsConfig:
  natsAccess: true
  natsRule: default-rule
```

Types: `client.ApplicationNatsConfig`, `client.MicroserviceNatsConfig`, and the matching `apps` structs.

Fog-side mode is `AgentInfo.NatsMode` (`none`, `leaf`, `server`) plus port and storage fields. See [Client](client.md).

## Rules

Account rules and user rules share `NatsRuleInfo` on list and write responses. Create and update JSON bodies are `NatsAccountRulePayload` and `NatsUserRulePayload` (`map[string]any`). The Controller validates the schema. Numeric fields on `NatsRuleInfo` use `FlexInt` and `FlexInt64`, which accept a JSON number or a numeric string. `FlexStringSlice` accepts a JSON array or a string that itself contains a JSON array.

| Method | HTTP | YAML field |
| --- | --- | --- |
| `ListNatsAccountRules` | `GET /nats/account-rules` | None |
| `CreateNatsAccountRule(payload)` | `POST /nats/account-rules` | None |
| `CreateNatsAccountRuleFromYAML(io.Reader)` | `POST /nats/account-rules/yaml` | `natsAccountRule` |
| `UpdateNatsAccountRule(name, payload)` | `PATCH /nats/account-rules/{name}` | None |
| `UpdateNatsAccountRuleFromYAML(name, file)` | `PATCH /nats/account-rules/yaml/{name}` | `natsAccountRule` |
| `DeleteNatsAccountRule(name)` | `DELETE /nats/account-rules/{name}` | None |
| `ListNatsUserRules` | `GET /nats/user-rules` | None |
| `CreateNatsUserRule` | `POST /nats/user-rules` | None |
| `CreateNatsUserRuleFromYAML` | `POST /nats/user-rules/yaml` | `natsUserRule` |
| `UpdateNatsUserRule` | `PATCH /nats/user-rules/{name}` | None |
| `UpdateNatsUserRuleFromYAML` | `PATCH /nats/user-rules/yaml/{name}` | `natsUserRule` |
| `DeleteNatsUserRule` | `DELETE /nats/user-rules/{name}` | None |

`NatsRuleInfo` covers connection caps, import and export documents, JetStream storage, response permissions, pub/sub allow and deny, bearer and proxy flags, and time windows. Fields the Controller omits stay nil. Pass through unknown nested objects with the map payload instead of the struct when you need a field the struct types as `any` and you must resubmit it unchanged.

## Related

- [Messaging](../explanation/messaging.md)
- [Client](client.md)
