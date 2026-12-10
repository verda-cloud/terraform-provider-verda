# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v1.2.0] - 2026-12-10

### Added

- feat(private-networks): Verda Private Networks, rolling out across the Verda fleet, starting with `FIN-03`. New resources `verda_private_network`, `verda_subnet` (plan-time CIDR check: IPv4 network address, `/29` or larger, inside an RFC 1918 range), `verda_network_route` (creating it takes over an existing route for the same destination; `instance_id` changes in place), `verda_private_network_default` and `verda_subnet_default` (destroying them only removes them from state). New data sources `verda_private_network` and `verda_subnet`, the provider's first. Private network and subnet deletes retry while instances on them finish deleting, up to `timeouts = { delete = "10m" }`.
- feat(instances): `network { subnet_id, private_ip, public_ip }` block places an instance on a private network subnet; `public_ip = "none"` makes it private-only. New computed `private_network_id` and `private_ip_address`. Changing the block replaces the instance, except switching `private_ip` between `auto` and the address the instance already has. Instances without the block are unchanged.
- feat(private-networks): the `verda_subnet` data source looks up a subnet by `id` alone. `private_network_id` is optional with `id`: when it is left out, the provider searches the project's private networks for the subnet and sets `private_network_id` from the result. `name` and `default` lookups still require it.

### Fixed

- fix(instances): The `verda_startup_script` resource was not recreated if changed. The API doesn't allow an upsert for existing startup scripts, so terraform has to recreate the resource if a change has happened. As a consequence, running instances are also recreated if their startup script changes.
- fix(containers): deletion polling recognises "not found" by the API status code instead of matching the error text.

### Changed

- chore: verdacloud-sdk-go v1.7.1, which requires Go 1.26.10.

## [v1.1.4] - 2026-09-24

### Fixed

- fix(instances): `terraform destroy` deletes the instance's OS volume again. `Delete` sent `volume_ids: []`, which since verdacloud-sdk-go v1.4.0 means "delete no volume" and left every OS volume detached and billed (#17). New `os_volume.on_destroy`: `delete_permanently` (default), `move_to_trash`, `keep_detached`; changing it updates state in place without touching the API. Adding or removing the whole `os_volume` object still replaces the instance.
- docs(instances): the `os_volume` and `volumes` examples and integration testdata use attribute syntax (`os_volume = { ... }`, `volumes = [{ ... }]`); block syntax fails validation.
- fix(instances): `verda_instance` create waits until the instance is `running` with an address, so `ip` is known to provisioners and dependents on the first apply; before, the resource returned as soon as the API accepted the order (`provisioning`, no address). New `timeouts { create = "20m" }`; changing it later updates state in place without touching the API, like `os_volume.on_destroy`. A terminal status (`error`, `discontinued`, `notfound`, `deleting`) fails the apply, as does running out of `timeouts.create`; the instance is kept in state as tainted, so the next apply replaces it (`terraform untaint` keeps it). `Read` keeps a known `ip` when the API momentarily reports none for a running instance.

## [v1.1.2] - 2026-02-26

### Added

- feat(volumes): Add new resource for managing shared filesystem volumes (verda_volume_attachment)

### Fixed

- fix(instances): Support multiple SSH keys without crashing

## [v1.1.1] - 2026-02-05

### Added

- feat(provider): Add User-Agent header to API requests (`verda-terraform-provider/{provider_version}(terraform/{terraform_version})`)

### Changed

- chore(deps): Update verdacloud-sdk-go from v1.2.0 to v1.2.1

## [v1.1.0] - 2026-02-03

### Changed
- chore(deps): Update verdacloud-sdk-go from v1.1.2 to v1.2.0
- refactor(Makefile): Auto-load .env file before running integration tests

### Fixed
- fix(resources): Fix time.Time formatting for CreatedAt fields (SDK breaking change)
- fix(instance): Update Delete method signature for new SDK API
- fix(integration): Use correct output attributes for container and serverless_job tests

### Removed
- Remove redundant cleanup-test-resources.sh script (t.Cleanup handles cleanup)

## [v1.0.1] - 2026-01-29

### Fixed
- fix: instance_type docs bug, improve docs, add integration tests

## [v1.0.0] - 2026-01-28

### Added
- feat: Configure GoReleaser for Terraform Registry
- feat: Add Terraform Registry publishing support

## [v0.1.0] - 2025-12-10

### Added
- Initial beta release with core resources:
  - `verda_instance` - GPU instance management
  - `verda_volume` - Storage volume management
  - `verda_ssh_key` - SSH key management
  - `verda_startup_script` - Startup script management
  - `verda_container` - Serverless container deployment
  - `verda_serverless_job` - Serverless job deployment
  - `verda_container_registry_credentials` - Registry credentials management
