# Developing the Terraform Provider for VMware Security Services Platform Installer

Build, test, and release the **Terraform Provider for VMware Security Services
Platform Installer (SSPI)** (`terraform-provider-sspi`).

For the companion runtime provider, see
[`terraform-provider-ssp`'s development guide](https://github.com/vmware/terraform-provider-ssp/blob/main/DEVELOPMENT.md).

---

## Requirements

Before building the provider, ensure you have installed:

- [Go](https://go.dev/dl/) (see [Requirements](README.md#requirements))
- [Terraform](https://developer.hashicorp.com/terraform/downloads) ≥ 1.5 (for
  local testing with HCL configurations)
- [Git](https://git-scm.com/)

---

## Building the Provider Binary

1. Clone the repository:

   ```shell
   git clone https://github.com/vmware/terraform-provider-sspi.git
   cd terraform-provider-sspi
   ```

2. Build the provider using `make`:

   ```shell
   make build
   ```

   This outputs the compiled binary to the `dist/` directory:
   `dist/terraform-provider-sspi`.

   Alternatively, build directly using Go:

   ```shell
   go build -o terraform-provider-sspi .
   ```

---

## Development Overrides (`~/.terraformrc`)

To test local provider builds with Terraform CLI without publishing to a
registry, configure **Development Overrides** in your `~/.terraformrc` file (or
`%APPDATA%\terraform.rc` on Windows):

```hcl
provider_installation {
  dev_overrides {
    "registry.terraform.io/vmware/sspi" = "/Users/<your-username>/go/src/github.com/terraform-providers/terraform-provider-sspi/dist"
  }

  direct {}
}
```

Replace the directory path with the absolute path to your local output directory
containing the built `terraform-provider-sspi` binary.

---

## Installing the Plugin Locally

To install the plugin binary into your local user plugin directory
(`~/.terraform.d/plugins`):

```shell
make install
```

---

## Test Suites Overview

The provider test suite consists of two main types of tests:

1. **Unit Tests**: Test resource/datasource schema conversions, state mapping,
   and client request/response formatting against in-memory HTTP mock servers
   (`httptest.Server`). They execute quickly and do not require live
   infrastructure.
2. **Acceptance Tests**: Run real end-to-end Terraform CRUD lifecycle operations
   against a live SSPI appliance (`172.16.111.4`).

---

## Running Unit Tests

Unit tests execute locally and perform in-memory HTTP mocking without hitting
external network endpoints.

Run all unit tests via `make`:

```shell
make test-unit
```

Or using standard `go test`:

```shell
go test -v ./internal/... -tags=unittest -count=1
```

_Note: The provider HTTP client transport automatically bypasses proxies for
`127.0.0.1` and `localhost` to ensure unit test HTTP mock servers run without
interference from `ALL_PROXY` settings._

---

## Running Acceptance Tests

Acceptance tests require network access to a live **SSPI Appliance**.

### 1. Environment Variable Credentials

```shell
export SSPI_HOST="https://172.16.111.4"
export SSPI_USERNAME="admin"
export SSPI_PASSWORD="your-sspi-password"
# Trust the appliance's CA (or its self-signed certificate), PEM encoded:
export SSPI_CA_CERT_FILE="/path/to/sspi-ca.pem"
```

To skip TLS verification on a throwaway lab instead, set `SSPI_INSECURE="true"`
and leave `SSPI_CA_CERT_FILE` unset (the two cannot be combined). This exposes
the credentials to man-in-the-middle attacks, so prefer the CA file.
`SSPI_ENDPOINT` is accepted as an alias for `SSPI_HOST`.

### 2. Test Inputs (`SSP_TEST_*`)

These variables describe the lab the tests run against. A test whose required
variables are unset **skips** and names the missing one (see "What Happens If
Nothing Is Configured" below). Secrets, IP pools, FQDNs and names have no
default because they are secret or would collide with other objects in the lab.
Placement and networking values default to a lab snapshot in
`internal/provider/resource_provider_platform_acc_test.go`; those IDs go stale,
so a `404` usually means you need to override them.

#### Destructive opt-in switches

Every switch defaults to **on**, so a plain `TF_ACC=1 make testacc` deletes
platforms, restores backups and resets passwords on the target appliance.
Unset or empty means on; set a switch to anything other than `true` (for
example `false`) to skip those tests on an appliance that must not be touched.

| Variable                              | Default | Effect when on                                                                                     |
| ------------------------------------- | ------- | -------------------------------------------------------------------------------------------------- |
| `SSP_TEST_ALLOW_DESTROY_EXISTING`     | true    | Deletes every existing `sspi_platform` and `sspi_vsphere_provider` before the platform tests run   |
| `SSP_TEST_ALLOW_RESTORE`              | true    | `sspi_installer_restore` rolls the appliance back to a backup                                      |
| `SSP_TEST_ALLOW_USER_PASSWORD_RESET`  | true    | `sspi_user_password` permanently changes the password of `SSP_TEST_USER_PASSWORD_TARGET`           |
| `SSP_TEST_ALLOW_ROLE_BINDING`         | true    | Adds the role-binding steps to the identity test (needs `SSP_TEST_ROLE_BINDING_ENTITY`)            |

#### vCenter provider and platform deploy

Needed by `testAccVsphereProviderAndPlatform`, which deploys a real platform
and can take hours.

| Variable                                                             | Default                                  | Notes                                                |
| -------------------------------------------------------------------- | ---------------------------------------- | ---------------------------------------------------- |
| `SSP_TEST_VSPHERE_SERVER`, `_USER`, `_PASSWORD`, `_CERTIFICATE`      | none (required)                          | vCenter to register                                  |
| `SSP_TEST_VSPHERE_USER_ALT`, `_PASSWORD_ALT`                         | none (required)                          | Second account, used to update a provider in use     |
| `SSP_TEST_PLATFORM_DISPLAY_NAME`                                     | none (required)                          | Must not collide with an existing platform           |
| `SSP_TEST_PLATFORM_NODE_IP_POOL`, `_SERVICE_IP_POOL`                 | none (required)                          | IP ranges, for example `172.16.111.50-172.16.111.60` |
| `SSP_TEST_PLATFORM_INGRESS_FQDN`, `_KAFKA_FQDN`                      | none (required)                          |                                                      |
| `SSP_TEST_PLATFORM_ADMIN_PASSWORD`, `_AUDIT_PASSWORD`                | none (required)                          | At least 15 characters, not weak                     |
| `SSP_TEST_PLATFORM_FORM_FACTOR`                                      | `MEDIUM`                                 |                                                      |
| `SSP_TEST_PLATFORM_WORKER_COUNT`, `_CONTROLLER_COUNT`                | `2`, `3`                                 |                                                      |
| `SSP_TEST_PLATFORM_DATACENTER_ID`, `_CLUSTER_ID`                     | `datacenter-3`, `domain-c9`              | vCenter managed-object IDs                           |
| `SSP_TEST_PLATFORM_CONTENT_DATASTORE_ID`, `_STORAGE_POLICY_ID`       | `datastore-45`, a lab policy UUID        |                                                      |
| `SSP_TEST_PLATFORM_NETWORK_ID`, `_PORTGROUP_ID`                      | `dvs-47`, `dvportgroup-49`               |                                                      |
| `SSP_TEST_PLATFORM_DOMAIN`                                           | `nsbucqesystem.test`                     |                                                      |
| `SSP_TEST_PLATFORM_DNS_SERVER`, `_NTP_SERVER`                        | `172.16.111.1`, `ntp.broadcom.net`       |                                                      |
| `SSP_TEST_PLATFORM_DEFAULT_GATEWAY`, `_SUBNET`                       | `172.16.111.1`, `172.16.111.1/24`        |                                                      |
| `SSP_TEST_PLATFORM_BUNDLE_ID`                                        | a lab bundle UUID                        | A bundle already on the appliance                    |

#### Bundles, LDAP, backup and users

| Variable                                                                                | Default                               | Enables                                                         |
| --------------------------------------------------------------------------------------- | ------------------------------------- | --------------------------------------------------------------- |
| `SSP_TEST_BUNDLE_URL`                                                                   | none (test skips)                     | `sspi_installer_bundle_remote`                                  |
| `SSP_TEST_BUNDLE_URL_ALT`                                                               | none (test skips)                     | Replace test for the remote bundle                              |
| `SSP_TEST_BUNDLE_FILE`                                                                  | none (test skips)                     | `sspi_installer_bundle_local` (a readable file)                 |
| `SSP_TEST_LDAP_SERVER`, `_DOMAIN`, `_BASE_DN`, `_ADMIN_DN`, `_PASSWORD`, `_CERT_FILE`   | none (test skips)                     | `sspi_ldap_identity_source`; `_ADMIN_DN` is `user@domain`       |
| `SSP_TEST_LDAP_PORT`                                                                    | `636`                                 |                                                                 |
| `SSP_TEST_ROLE_BINDING_ENTITY`                                                          | none (steps skip)                     | Existing LDAP user (`user@domain`) for the role-binding steps   |
| `SSP_TEST_BACKUP_SERVER_ADDRESS`, `_USERNAME`, `_PASSWORD`, `_PASSPHRASE`, `_SSH_PUBLIC_KEY` | none (test skips)               | Backup config, backup and restore (an SFTP server)              |
| `SSP_TEST_BACKUP_LOCATION`                                                              | `/home/worker`                        | Directory on the SFTP server                                    |
| `SSP_TEST_USER_PASSWORD_TARGET`                                                         | `audit`                               | Local user whose password is reset; not `SSPI_USERNAME`         |
| `SSP_TEST_USER_PASSWORD_FIRST`, `_SECOND`                                               | `AccTest-P@ss1-2026!`, `AccTest-P@ss2-2026!` | Passwords set in turn                                    |

### 3. Executing Acceptance Tests

To enable acceptance testing, set `TF_ACC=1`:

```shell
make testacc
```

#### Running Specific Acceptance Tests

To run a specific test suite or test case, pass the `TESTARGS` variable:

```shell
make testacc TESTARGS="-run=TestAccPlatformResource"
```

To run a single test case directly with `go test`:

```shell
TF_ACC=1 go test -v ./internal/provider -run=TestAccVsphereProviderResource -timeout 5m
```

---

## Running Acceptance Tests Before Submitting a Pull Request

There's no automatic per-PR acceptance-test trigger yet. Until then, this is how
to self-check a change against a real SSPI appliance before opening or updating
a pull request.

### Option 1: Run Locally

```shell
export SSPI_HOST="https://<your-testbed>"
export SSPI_USERNAME="admin"
export SSPI_PASSWORD="..."
export SSPI_CA_CERT_FILE="/path/to/sspi-ca.pem"   # or SSPI_INSECURE="true" on a lab
make testacc
```

Fastest feedback loop: no CI latency, and you see failures in your own
terminal.

### Option 2: Run Using GitHub Actions Against Your Branch

The "Acceptance Tests" workflow (`.github/workflows/acceptance-tests.yml`)
supports `workflow_dispatch`, which can run from **any branch**, including a
feature branch before a PR exists:

1. Push your branch.
2. Actions tab → "Acceptance Tests" → **Run workflow** → pick your branch.
3. Fill in `sspi_host`/`sspi_username`/`sspi_password` (and any `SSP_TEST_*`
   inputs) in the form.
4. Check the run's summary and log; once it's green, open or update the PR.

This gives you a logged, shareable CI run instead of just local terminal output,
but you still have to trigger it yourself each time. It isn't wired to fire
automatically on push or PR open.

### What Happens If Nothing Is Configured

Both options above **skip cleanly rather than failing** if the SSPI connection
details aren't set. `testAccPreCheck` (`internal/provider/provider_test.go`)
calls `t.Skip(...)` if `SSPI_HOST` (or `SSPI_ENDPOINT`), `SSPI_USERNAME`, or
`SSPI_PASSWORD` is empty. Every `TestAcc*` test reports `SKIP` with a message
naming the missing variable, and the overall run still reports success (exit
code 0). Separately, if `TF_ACC` itself isn't set, the
`terraform-plugin-testing` framework skips every acceptance test before
`testAccPreCheck` even runs, for the same reason.

The one case that **does** fail rather than skip: `SSPI_HOST` is set but wrong
or unreachable. Then the test gets past the `t.Skip()` checks and fails with a
real connection/HTTP error. So a green "Acceptance Tests" run with all tests
reported `SKIP` means "nothing was actually configured," not "the tests passed".
Check the log, not just the overall pass/fail status.

---

## SOCKS5 Proxy and Testbed Connectivity Setup

When running acceptance tests against isolated lab environments (e.g., Nimbus
testbeds accessible only via a jump host), route HTTP traffic through an SSH
SOCKS5 proxy tunnel.

### 1. Establishing the SSH SOCKS5 Tunnel

Open a SOCKS5 proxy on local port `9999` using the jump host:

```shell
ssh worker@<jump_host_ip> -D 9999 -N
```

### 2. Proxy Environment Variables (`socks5h://`)

Configure proxy environment variables before running acceptance tests.
**Crucially, use `socks5h://` (with `h`) to mandate remote DNS resolution on the
jump host:**

```shell
export ALL_PROXY="socks5h://127.0.0.1:9999"
export HTTPS_PROXY="socks5h://127.0.0.1:9999"
export HTTP_PROXY="socks5h://127.0.0.1:9999"
export NO_PROXY="127.0.0.1,localhost,::1"
```

---

## Troubleshooting and Testing Diagnosis Guide

| Symptoms / Error Message                                                                                                            | Root Cause                                                                                                      | Resolution / Fix                                                                                                                                                                                    |
| ----------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dial tcp: lookup <hostname>: no such host`                                                                                         | Using standard `socks5://` scheme causing local DNS lookup for internal domain names (e.g. `.nimbus.internal`). | Change proxy protocol scheme to `socks5h://` (e.g., `ALL_PROXY="socks5h://127.0.0.1:9999"`). The `h` suffix forces DNS resolution via the remote SOCKS proxy.                                       |
| `socks connect tcp 127.0.0.1:9999->127.0.0.1:XXXXX: dial tcp ... connection refused`                                                | `ALL_PROXY` environment variable routing local `httptest.Server` unit test calls into the SOCKS proxy.          | Ensure `export NO_PROXY="127.0.0.1,localhost"` is set. The provider client automatically disables proxying for `127.0.0.1` and `localhost` targets.                                                 |
| `Unexpected response status code: 404` in `TestAccPlatformResource` or `TestAccVsphereProviderResource`                              | Lab default IDs in `resource_provider_platform_acc_test.go` (datacenter, cluster, datastore, network, bundle) do not exist on this testbed. | Query the appliance API (`/sspi/bundles`, `/sspi/platforms`, `/sspi/providers`) and vCenter with `curl`, then export the matching `SSP_TEST_PLATFORM_*` values (for example `SSP_TEST_PLATFORM_BUNDLE_ID`). |
| `ssh: connect to host ... port 22: Operation timed out`                                                                             | Jump host IP or port 22 is blocked by local firewall or VPN routing.                                            | Verify network route to jump host and ensure corporate VPN or host route is active.                                                                                                                 |

---

## Querying Live Testbed Objects Using a SOCKS Proxy

To inspect existing resources on a live testbed to obtain valid IDs for
acceptance tests:

```shell
# Query SSPI Bundles
curl -s -x socks5h://127.0.0.1:9999 -k -u admin:<password> https://<sspi_ip>/sspi/bundles

# Query SSPI Platforms
curl -s -x socks5h://127.0.0.1:9999 -k -u admin:<password> https://<sspi_ip>/sspi/platforms

# Query SSPI Registered vCenter Providers
curl -s -x socks5h://127.0.0.1:9999 -k -u admin:<password> https://<sspi_ip>/sspi/providers
```

---

## Releasing

Versions are built, signed, released on GitHub, and published to the
[Terraform Registry](https://registry.terraform.io/providers/vmware/sspi).

### Versioning

Releases follow [Semantic Versioning](https://semver.org/) and are identified by
a signed Git tag of the form:

- `vX.Y.Z` for stable releases (e.g. `v1.2.3`)
- `vX.Y.Z-<label>` for pre-releases (e.g. `v1.2.3-beta`, `v1.2.3-rc.1`)

Only tags on these two patterns trigger a release. See
`.github/workflows/release.yml`.

### What Happens When You Push a Tag

1. `.github/workflows/release.yml` fires on
   `push: tags: ['v*.*.*', 'v*.*.*-*']`.
2. It checks out the full history (`fetch-depth: 0`, required by GoReleaser for
   changelog generation), sets up Go, and runs the golangci-lint composite
   action as a release gate.
3. It imports the signing key from the `GPG_PRIVATE_KEY` / `GPG_PASSPHRASE`
   repository secrets via
   [`crazy-max/ghaction-import-gpg`](https://github.com/crazy-max/ghaction-import-gpg).
4. It runs [GoReleaser](https://goreleaser.com/) (`.goreleaser.yml`), which:
   - Builds binaries for `linux/windows/darwin/freebsd` × `amd64/386/arm/arm64`
     (see `builds:`).
   - Packages each as a `.zip` archive named
     `terraform-provider-sspi_<version>_<os>_<arch>.zip`.
   - Produces a `terraform-provider-sspi_<version>_SHA256SUMS` checksum file.
   - Attaches a copy of `terraform-registry-manifest.json` to the release,
     renamed to `terraform-provider-sspi_<version>_manifest.json`. This is what
     tells the registry which Terraform plugin protocol version(s) this provider
     supports.
   - **GPG-signs** the checksum file, producing `..._SHA256SUMS.sig`. This
     signature is what the Terraform Registry verifies against the public key on
     file for the `vmware` publisher account before it will serve a release to
     `terraform init`.

### The GitHub Release Is Created as a Draft

`.goreleaser.yml` sets `release: draft: true`. This is deliberate. It gives a
human a chance to review the generated changelog and assets before they go live.
**This means every release needs a manual step**: after the workflow finishes,
go to the repo's
[Releases page](https://github.com/vmware/terraform-provider-sspi/releases),
open the new draft, review it, and click **Publish release**.

The Terraform Registry only ingests a version once its GitHub release is
published (non-draft). Skipping this step is the most common reason a tag
"doesn't show up" on the registry.

### Maintainer Release Checklist

1. Ensure `main` is green (all required PR checks passing).
2. Update `CHANGELOG.md` with the notable changes for this version.
3. Sign the tag and push it. The tag message is `chore(release):` plus the
   version, for example `chore(release): v1.0.0`:

   ```shell
   git tag -s vX.Y.Z -m "chore(release): vX.Y.Z"
   git push origin vX.Y.Z
   ```

4. Watch the `Release` workflow run to completion.
5. Open the repo's Releases page and **publish the draft** GoReleaser created.
6. Verify the version appears at
   `https://registry.terraform.io/v1/providers/vmware/sspi/versions` (may take a
   few minutes).
7. Run `terraform init -upgrade` against a test configuration pinned to the new
   version to confirm it installs cleanly.
