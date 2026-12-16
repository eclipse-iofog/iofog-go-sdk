# Changelog

## [v3.9.6]

### Changed

- **Go 1.27.5** minimum (see `go.mod`). Modules that import the SDK need Go 1.27.5 or newer. CI and the govulncheck workflow use the same toolchain. Clears [GO-2026-7037](https://pkg.go.dev/vuln/GO-2026-7037), [GO-2026-7039](https://pkg.go.dev/vuln/GO-2026-7039) and [GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049), and the standard-library part of [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051) and [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052).
- Build tools raised so they load Go 1.27 code: golangci-lint v2.16.0, gosec v2.30.0, govulncheck v1.11.0 and deepcopy-gen v0.37.4. `make gen` no longer passes `--bounding-dirs`, which deepcopy-gen v0.37 removed; the generated code is unchanged.
- Dependency bump so `make vulncheck` is clean: `golang.org/x/net` v0.64.0 ([GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051), [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052); also clears [GO-2026-6860](https://pkg.go.dev/vuln/GO-2026-6860) and [GO-2026-6866](https://pkg.go.dev/vuln/GO-2026-6866)), with `golang.org/x/sync` v0.25.0, `golang.org/x/sys` v0.50.0, `golang.org/x/term` v0.48.0 and `golang.org/x/text` v0.44.0.

## [v3.9.5]

### Changed

- **Go 1.26.11** minimum (see `go.mod`).

## [v3.9.4]

### Added

- **Microservice `imagePullStatus`** on GET microservice and application status (`pkg/client.MicroserviceStatusInfo` and YAML `pkg/apps.MicroserviceStatusInfo`). `"failed"` means the desired image is not on the device; `""` means no outstanding pull failure. Observed `status` stays as Controller sent it (`RUNNING` or `QUEUED`). Older Controllers omit the key; decode leaves the string empty. Re-encoding a decoded status keeps the empty key. Create, update, and YAML deploy do not send this field.


## [v3.9.3]

### Added

- **Microservice `supplementalGroups`** on `MicroserviceInfo` and YAML `container.supplementalGroups`: extra host group IDs, separate from `runAsGroup`. GET returns an array (`[]` when there are none). On YAML, omit the key to leave the stored list unchanged; an empty list clears it.


## [v3.9.2]

### Changed

- **Go 1.26.10** minimum (see `go.mod`). CI and the govulncheck workflow use the same toolchain. Clears [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809) (`crypto/x509` distrust of compromised intermediate certificates), reachable from `client.CreateCertificateFromYaml` via `x509.Certificate.Verify`. `make vulncheck` is clean.


## [v3.9.1]

### Added

- **govulncheck workflow** (`.github/workflows/govulncheck.yml`): runs on pushes that change `go.sum`, daily, and on manual dispatch. Uses Go 1.26.9 and govulncheck v1.1.4, the same script as `make vulncheck`.

### Changed

- **Go 1.26.9** minimum (see `go.mod`).
- Dependency bumps so `make vulncheck` is clean: `golang.org/x/net` v0.60.0 ([GO-2026-6603](https://pkg.go.dev/vuln/GO-2026-6603), [GO-2026-6610](https://pkg.go.dev/vuln/GO-2026-6610), [GO-2026-6611](https://pkg.go.dev/vuln/GO-2026-6611), [GO-2026-6612](https://pkg.go.dev/vuln/GO-2026-6612), [GO-2026-6617](https://pkg.go.dev/vuln/GO-2026-6617)), with `golang.org/x/sync` v0.23.0, `golang.org/x/sys` v0.48.0, `golang.org/x/term` v0.46.0, and `golang.org/x/text` v0.42.0.


## [v3.9.0] - 26 September 2026

Stable release of the Controller REST **v3.9** client and YAML deploy surface. No functional changes since **v3.9.0-rc.6**; incremental pre-release notes remain below (`v3.9.0-rc.2` … `v3.9.0-rc.6`).


## [v3.9.0-rc.6]

### Added

- **`pkg/client` — fog host status on `AgentInfo`:** optional read-only fields on `GET /iofog/{uuid}` and list (`ListAgents` / `GetAgentByID`): `systemCpus`, `systemTotalMemory`, `systemTotalDisk`, `systemOs`, `systemOsVersion`, `systemKernelVersion`. Byte fields are host RAM or `diskDirectory` filesystem capacity and free space. `systemTotalCpu` is host CPU busy **0–100%** (not core count — use `systemCpus`). Older Controllers or agents omit keys; decode uses zero values.

### Changed

- **`pkg/client.AgentInfo` — host metrics JSON alignment:** `systemAvailableMemory`, `systemAvailableDisk`, and byte totals use `int64`. Wire key for CPU utilization is `systemTotalCpu` (Controller `IOFogNodeInfoResponse`). **`diskUsage`** remains Edgelet data-directory usage in **GiB**, not host disk totals.

## [v3.9.0-rc.5]

### Added

- **`pkg/client` — Fleet Knowledge:** JSON CRUD, YAML create/upsert, and fog link/unlink (`ListKnowledge`, `GetKnowledge`, `CreateKnowledge`, `UpdateKnowledge`, `DeleteKnowledge`, `CreateKnowledgeFromYAML`, `UpsertKnowledgeFromYAML`, `GetKnowledgeLink`, `LinkKnowledge`, `UnlinkKnowledge`).
- **`pkg/client` — `PatchMicroserviceKnowledge`:** catalog-only PATCH on user microservices (`PATCH /microservices/{uuid}/knowledge`).
- **`pkg/apps` — `kind: Knowledge`** (`KnowledgeKind`) and **`spec.knowledge`** on microservice YAML. There is no `DeployKnowledge`; YAML upload uses the client methods.
- **Fog GET status:** `knowledgeStatus`, `activeKnowledge`, `knowledgeLastUpdate`. `knowledgeStatus` is a JSON string for the caller to parse. `knowledgeLastUpdate` is Unix milliseconds.

### Changed

- **`modelLastUpdate`** on fog GET is documented as Unix **milliseconds** (godoc and `pkg/client` README). It was previously described as seconds.

## [v3.9.0-rc.4]

### Added
- **Volume mapping `scope`** on `pkg/client.MicroserviceVolumeMappingInfo` and YAML `pkg/apps.MicroserviceVolumeMapping`: `private` (default) or `shared`. Meaningful only when `type` is `volume`. Omit on create → Controller stores `private`. GET always returns the key. No prune/reclaim client.

## [v3.9.0-rc.3]

### Added
- **Microservice status extras** on GET microservice / application (`pkg/client.MicroserviceStatusInfo` and YAML `pkg/apps.MicroserviceStatusInfo`): `lastError`, `lastErrorAt`, `restartCount`. Older Controllers omit them; decode uses zeros.

## [v3.9.0-rc.2]

Controller REST **v3.9** client and YAML deploy surface.

### Breaking changes

- **Fog / agent config:** removed `deviceScanFrequency`, `bluetoothEnabled`, and `abstractedHardwareEnabled` from fog GET (`AgentInfo`) and agent configuration (`AgentConfiguration` in `pkg/client` and `pkg/apps`). Edge Guard (`edgeGuardFrequency`) is unchanged. The client does not expose HAL hardware/USB inventory endpoints.
- **Registry:** removed `isSecure`, `certificate`, and `requiresCert`. Use `type` (`oci` | `hf`), `ca` (optional extra trust), and `insecure` instead.

### Changed

- **`pkg/apps` — `MicroserviceImages.registry` and `CatalogItem.registry`:** type changed from `string` to `RegistryRef`. Unmarshal accepts int, numeric string, or aliases `remote` (1) and `local` (2); marshal emits an unquoted integer (fixes describe output `registry: "5"` → `registry: 5`).
- **`pkg/apps` — canonical YAML field order:** reordered struct fields on `Microservice`, `MicroserviceImages`, `MicroserviceContainer`, and `CatalogItem` so `yaml.v2` marshal matches deploy/describe templates (`application` after `uuid`, `models` before `container`, `registry` first in image blocks, runtime/security fields first in `container`). Optional `omitempty` on `catalogId`, `riscv64`, and `arm` in image blocks.
- **`pkg/apps` — `ArbitraryJSON` YAML unmarshal:** normalize `yaml.v2` map/list values before JSON encoding so `config` and `annotations` round-trip on microservice describe/redeploy.

### Added

- **`pkg/apps` — `Microservice.serviceAccount`:** optional `roleRef` binding for microservice RBAC (`RoleRef`, `MicroserviceServiceAccountRef` on `apps.Microservice`; YAML describe/redeploy round-trip without importing `pkg/client`).
- **`pkg/apps` — `RegistryRef`:** shared registry id type for microservice image and catalog item YAML fields.
- **`pkg/client` — Fleet Model:** JSON CRUD, YAML create/upsert, and fog link/unlink (`ListModels`, `CreateModel`, `GetModel`, `UpdateModel`, `DeleteModel`, `CreateModelFromYAML`, `UpsertModelFromYAML`, `GetModelLink`, `LinkModel`, `UnlinkModel`).
- **`pkg/client` — RuntimeClass:** JSON CRUD, YAML create/upsert, and fog link/unlink (`ListRuntimeClasses`, `CreateRuntimeClass`, `GetRuntimeClass`, `UpdateRuntimeClass`, `DeleteRuntimeClass`, `CreateRuntimeClassFromYAML`, `UpsertRuntimeClassFromYAML`, `GetRuntimeClassLink`, `LinkRuntimeClass`, `UnlinkRuntimeClass`).
- **`pkg/client` — MicroserviceTemplate:** JSON CRUD and YAML create/update (`ListMicroserviceTemplates`, `CreateMicroserviceTemplate`, `GetMicroserviceTemplate`, `UpdateMicroserviceTemplate`, `DeleteMicroserviceTemplate`, `CreateMicroserviceTemplateFromYAML`, `UpdateMicroserviceTemplateFromYAML`).
- **`pkg/client` — `PatchMicroserviceModels`:** catalog-only PATCH of bound fleet models on a microservice.
- **`pkg/apps` — `DeployMicroserviceTemplate`:** YAML create/upsert for `kind: MicroserviceTemplate` (honors `WithAPIVersion`).
- **`pkg/apps` — `kind: Microservice`:** optional `spec.template` (instantiate from a microservice template) and `spec.models` (fleet model catalog bind).
- **Microservice 3.9 container/status fields** on `MicroserviceInfo` and YAML `MicroserviceContainer` / status: `models`, `runAsGroup`, `readOnlyRootFilesystem`, `entrypoint`, `workingDir`, `cpus`, `memoryReservation`, `memorySwap`, `shmSize`, `sysctls`, `ulimits`, `devices`, `tmpfs`, and status `podId`.
- **Fog GET status:** `runtimeClasses`, `availableCdiDevices`, `modelStatus`, `activeModels`, `modelLastUpdate`.

## [v3.8.3] - 20 August 2026

### Changed

- **Go 1.26.6** minimum (see `go.mod`).
- Dependency bumps so `make vulncheck` is clean: `golang.org/x/text` v0.39.0 ([GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970)), `golang.org/x/net` v0.56.0 ([GO-2026-5942](https://pkg.go.dev/vuln/GO-2026-5942)), `golang.org/x/oauth2` v0.27.0 ([GO-2025-3488](https://pkg.go.dev/vuln/GO-2025-3488)).

## [v3.8.2] - 15 July 2026

### Added

- **`pkg/client` — node version commands:** optional target `semver` on upgrade/rollback via `SetNodeVersionCommand`, `UpgradeNode`, `RollbackNode`, and extended `UpgradeAgent` / `RollbackAgent`. Matches Controller v3.8 `POST /iofog/{uuid}/version/{versionCommand}` body.

### Changed

- **`UpgradeAgent` / `RollbackAgent` signatures:** both now take an optional `semver *string` (`nil` keeps Controller default). Callers that used `UpgradeAgent(name)` / `RollbackAgent(name)` must pass `nil` as the second argument.

## [v3.8.1] - 10 July 2026

### Fixed

- **`pkg/client` — ConfigMaps:** align `ConfigMapInfo`, `ConfigMapCreateRequest`, and `ConfigMapUpdateRequest` with Controller REST JSON (`useVault`, `created_at`, `updated_at`); use pointer booleans for `immutable` and `useVault` so explicit `false` values are encoded on create/update.

### Changed

- **Go 1.26.5** minimum (see `go.mod`).

## [v3.8.0] - 17 June 2026

### Breaking changes

- **Module path:** `github.com/eclipse-iofog/iofog-go-sdk/v3` (neutral upstream). Update imports from `github.com/datasance/iofog-go-sdk/v3`.
- **Go 1.26.4** minimum (see `go.mod`).
- **`pkg/microservices` — EdgeletAPI v1:** greenfield renames with no deprecated aliases:
  - `IoFogClient` → `EdgeletAPIClient`
  - `NewIoFogClient` / `NewIoFogClientV3` → `NewEdgeletAPIClient(id string, opts ...ClientOption)`
  - `NewDefaultIoFogClient` / `NewDefaultIoFogClientV3` → `NewDefaultEdgeletAPIClient`
  - `V3APIError` → `EdgeletAPIError`
  - `PortIoFog` → `PortEdgeletAPI`
  - Defaults and routes target **EdgeletAPI v1** (`/v1/microservices/*` on port 54321).
- **`pkg/apps`:** default deploy YAML `apiVersion` is `iofog.org/v3`. Datasance-flavored callers use `apps.WithAPIVersion("datasance.com/v3")`.
- **`pkg/apps` deploy types:** canonical image keys `amd64`, `arm64`, `riscv64`, `arm` (removed `x86`/`arm`); `flow` → `application`; `dockerUrl` → `containerEngineUrl`.
- **`pkg/client` — Controller REST v3.8:** `fogTypeId`/`FogType`/`agentType` → `archId`/`ArchID`/`arch`; flow APIs removed in favor of application name; auth endpoint updates (`POST /users`, `POST /user/change-password`); `RefreshUserSubscriptionKey` removed.
- **`pkg/client` — microservice exec:** removed `AttachExecMicroservice`, `DetachExecMicroservice`, `AttachExecSystemMicroservice`, and `DetachExecSystemMicroservice`. Use WebSocket dial instead of REST enable/disable before exec.
- **`pkg/client` — WebSocket errors:** removed `ErrExecRouterUnavailable`; use `ErrWsRelayUnavailable` for close 1013 on exec and log sessions. Removed `ErrExecAgentTimeout`; use shared `ErrWsAgentTimeout` for pending agent timeout on exec and log (close 1008).

### Added

- `pkg/apps.DefaultAPIVersion` and `WithAPIVersion` deploy option.
- `pkg/arch` shared architecture codes for Controller v3.8.
- GitHub Actions CI (`.github/workflows/ci.yml`): `make lint`, `make security-code`, `make vulncheck`.
- `SECURITY.md` maintainer security gates and documented gosec exceptions.
- `NOTICE` Eclipse ioFog attribution; per-file Datasance copyright headers removed from `pkg/**`.
- **`pkg/client` — exec sessions:** `DialMicroserviceExec`, `DialSystemMicroserviceExec`, `ExecSession` IO (`Read`, `WriteStdin`, `WriteControl`, `Close`), `DialExecOptions` (`WaitForAgentReady`, `OnStatusLine`), and exec WebSocket error constants. Fog debug provision unchanged (`AttachExecToAgent` / `DetachExecFromAgent`).
- **`pkg/client` — log streaming:** `DialMicroserviceLogs`, `DialSystemMicroserviceLogs`, `DialFogLogs`, `LogSession` (`Read`, `Close`), `LogTailOptions` (`tail`, `follow`, `since`, `until`), and log WebSocket error constants (`ErrLogSessionUnavailable`, `ErrLogAuthenticationFailed`, `ErrAgentNotRunning`, etc.).

### Changed

- Copyright attribution consolidated in `NOTICE`.
- golangci-lint v2 config; gosec runs via `make security-code` (not inside golangci-lint).
- **`pkg/client` — WebSocket sessions:** `ExecSession.Close` and `LogSession.Close` are idempotent.
- **`pkg/client` — WebSocket close errors (R112):** cross-replica relay failures map to shared `ErrWsRelayUnavailable` (close 1013) for both exec and log; server drain maps to `ErrWsServerDraining` (1001); pending agent timeout maps to shared `ErrWsAgentTimeout` (1008) for both exec and log. Replaces exec-only `ErrExecRouterUnavailable` and `ErrExecAgentTimeout`.

### Removed

- Azure Pipelines workflow (`azure-pipelines.yml`).
- Deprecated `IoFogClient` / `V3APIError` aliases and legacy four-argument `NewIoFogClient` constructor.
- **`pkg/client`:** microservice exec REST attach/detach methods (`AttachExecMicroservice`, `DetachExecMicroservice`, system variants).

### Migration

Replace Datasance module imports with the neutral upstream path:

```go
// before
import "github.com/datasance/iofog-go-sdk/v3/pkg/microservices"

// after
import "github.com/eclipse-iofog/iofog-go-sdk/v3/pkg/microservices"
```

Update microservice client construction:

```go
client, err := msvcs.NewDefaultEdgeletAPIClient()
```

For Datasance-flavored deploy YAML, pass the apiVersion override at the caller:

```go
apps.DeployApplication(ctrl, app, name, apps.WithAPIVersion("datasance.com/v3"))
```

The Datasance git mirror (`github.com/Datasance/iofog-go-sdk`) ships the same commit SHA as `eclipse-iofog/iofog-go-sdk`; only the **module import path** changes.

Remote log tailing: replace local WebSocket URL/auth assembly with `DialMicroserviceLogs`, `DialSystemMicroserviceLogs`, or `DialFogLogs` (see `pkg/client/README.md`).

Microservice exec: replace `AttachExecMicroservice` / detach REST calls with `DialMicroserviceExec` or `DialSystemMicroserviceExec`; close the session locally instead of REST detach.

## [v3.0.0-beta1] - 13 Auguest 2021

* No changes since alpha2

## [v3.0.0-alpha2] - 28 July 2021

* REST client initialized with Controller base URL
* Go 1.16

## [v3.0.0-alpha1] - 11 March 2021

* Add k8s/operator pkg for operator SDK helpers
* Decrease default timeout for Controller REST client (120s->4s)
* Allow users to specify timeout seconds for Controller REST client
* Add support for EdgeResources
* Add support for Application Templates
* Add supports for Agent upgrade and rollback in Controller REST client
* Update Controller REST client to be aware of backend version
* Add support for new Application routes in Controller REST client

## [v2.0.0]

* Added type to volume mapping
* Update WaitForLoadBalancer to get hostname too
* Fix error reporting in WaitForLoadBalancer func
* Update GetAgentByName to take system flag
* Update ListAgents and allow users to specify filters and system flag
* Remove iofogctl resource kinds
* Update AgentConfiguration for configuring docker frequency
### Bugs

* Stop passing ListAgentsRequest into body of request

## [v2.0.0-alpha] - 2020-03-10

### Features

* Add PutDefaultProxy function to client pkg
* Set retries as optional on new client
* Add retry policy to client
* Add omitempty to optional PATCH msvc args
* Add GetAllMicroservicePublicPorts function
* Move port validation to be run in application deployment too
* Add PublicLink to msvcPortMapping and update microservice update to detect public port mapping changes
* Add DefaultRouterName constant
* Update publicPort json key
* Add router fields to AgentConfiguration struct
* Update agent info to contain router info 
* Update routerConfig in agent config yaml
* Add networkRouter to AgentConfiguration
* Add isSystem in agent and applications
* Update AgentCreateRequest to allow for configuration
* Add Agent Prune API call
* Add PORT to apps.Microservice.Container
* Make CMD optional on microservice update
* Allows CMD in microservice creation and update

### Bugs

* Fix make gen to update file in $PWD/pkg/apps

## [v1.3.0]

* Add client package to the repo
* Re-organize the repo to maintain multiple packages
  
[Unreleased]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.9.0..HEAD
[v3.9.0]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.8.3..v3.9.0
[v3.8.3]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.8.2..v3.8.3
[v3.8.2]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.8.1..v3.8.2
[v3.8.1]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.8.0..v3.8.1
[v3.8.0]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v3.8.0-beta.2..v3.8.0
[v2.0.0-beta3]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v2.0.0-beta2..v2.0.0-beta3
[v2.0.0-beta]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v2.0.0-alpha..v2.0.0-beta2
[v2.0.0-alpha]: https://github.com/eclipse-iofog/iofog-go-sdk/compare/v1.3.0..v2.0.0-beta
[v1.3.0]: https://github.com/eclipse-iofog/iofog-go-sdk/tree/v1.3.0
