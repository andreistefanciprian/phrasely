# Cloudflare Tunnel and private WARP route

Creates the remotely managed internal `phrasely-production` tunnel, sends the
configured frontend and MCP hostnames to the regional internal Application
Load Balancer, and advertises the private Cloud SQL
address to enrolled WARP clients. The database route is
the Cloud SQL private IP as a `/32`; the root does not expose the application
subnet or the full Private Service Access range.

The default WARP device profile runs in WARP mode with split-tunnel **include**
semantics. Only the database `/32` enters WARP, while ordinary Internet and
local traffic stays on the device's normal path. Database access uses the
private IP directly, so this root requires no added local-domain fallback; it
preserves the account's provider-normalized fallback list unchanged. This
network route does not grant PostgreSQL access: clients still need a database
role and password plus the TLS configuration required by the instance.

Applying this root alone does not change public DNS. The separate
`cloudflare/public-routing` root already owns the production frontend, MCP, and
WWW records that send traffic through this tunnel.

The temporary dual-hostname configuration for the active domain migration is
documented in [`docs/domain-migration.md`](../../../../docs/domain-migration.md).

Copy `backend.hcl.example` to the ignored `backend.hcl` and set the existing
Terraform state bucket. This root stores its state under the
`cloudflare/tunnel` prefix in that bucket.

The root reads the internal load-balancer address from
`google/private-service-routing` state and the database private IP from
`google/cloud-sql` state. Apply both Google roots before planning this root.

The root also does not read the connector token. Cloudflare's Terraform token
data source stores the token in state, so retrieve it only during the connector
bootstrap described in `docs/cloudflare-tunnel.md`.

## Account singleton ownership

Cloudflare exposes one default WARP profile and one default-profile
local-domain fallback list per account. This root owns the profile and retains
the fallback singleton in state while lifecycle-ignoring its domains. Keep the
committed import blocks so Terraform attaches these account singletons to this
root instead of attempting to create replacements.

The default WARP profile includes only the Cloud SQL database `/32`. The
imported local-domain fallback singleton is retained in this state, but its
`domains` field is lifecycle-ignored because Cloudflare/provider normalization
can otherwise propose an unrelated account-wide rewrite. Inspect and change
that list only through a separate, explicitly reviewed operation.

## Plan and apply

From `infra/terraform`:

```sh
cp cloudflare/tunnel/backend.hcl.example cloudflare/tunnel/backend.hcl
make init  TF_TARGET=cloudflare/tunnel
make check TF_TARGET=cloudflare/tunnel
make plan  TF_TARGET=cloudflare/tunnel
make apply TF_TARGET=cloudflare/tunnel
make output TF_TARGET=cloudflare/tunnel
```

The route is created before the WARP profile starts including the `/32`.
That dependency protects the forward apply; it does not make destroying this
multi-purpose root an appropriate database-access rollback.

The Cloudflare API token needs Cloudflare Tunnel Write or Cloudflare One
Networks Write for the private route, plus Zero Trust Write for the default
device profile and fallback list.

`Cloudflare One Connector: cloudflared Write` is narrower than both accepted
route permissions. It manages the connector/tunnel but does not authorize
`POST /accounts/<account-id>/teamnet/routes`. Add **Cloudflare One Networks
Write** or **Cloudflare Tunnel Write** explicitly.

If planning the route succeeds but importing the default profile fails with a
403 on `GET /accounts/<account-id>/devices/policy`, the token has route access
but lacks **Zero Trust Write** for that account. Edit or replace the Terraform
API token with that account-level permission, update `TF_VAR_cloudflare_api_token`,
and run a fresh plan. Do not apply the partial saved plan from the failed run.
Discard any failed saved plan and re-plan after correcting the token.

## Verify and roll back

After apply, reconnect the Cloudflare One client so it receives the updated
profile. Confirm the profile is in include mode with only the Terraform output
`cloud_sql_private_route`. From the macOS host, test only the TCP path to the
Cloud SQL private IP on port 5432. Run `psql` only in a disposable
`postgres:18` container; never invoke a host-installed PostgreSQL client.
Docker traffic should follow the host WARP path, but subnet overlap or endpoint
policy can prevent that.

Do not roll back this route by destroying the whole root; that root also owns
the production tunnel and ingress configuration. Instead, use one reviewed
change to set the managed default profile's include list to empty, apply it,
then use a second reviewed change to remove the private-route resource. Keep
the default profile and fallback singleton in the existing Terraform state.
The fallback domains remain unchanged by these plans. Removing WARP
access does not modify Cloud SQL, its credentials, the VPC, or application
connectivity.
