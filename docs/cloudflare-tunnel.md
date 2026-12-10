# Cloudflare Tunnel operations and validation

This runbook covers the production path from Cloudflare through the private
connector and regional internal Application Load Balancer to the frontend and
MCP Cloud Run services. It also covers operator access from an enrolled WARP
device to the private Cloud SQL address. Cloud SQL is authoritative and Cloud
Scheduler runs Phrase Digest.

## Safety boundaries

- Do not create a public route for `<api-private-hostname>`.
- Disable Cloud Run's default URLs only through reviewed frontend, MCP, and API
  Terraform plans after the tunnel and every private route is healthy.
- Do not enable Cloudflare Access, browser challenges, CAPTCHA, or caching on
  MCP and OAuth traffic.
- Advertise only the Cloud SQL private `/32` to WARP; do not route the whole
  application subnet or Private Service Access allocation.
- Apply MCP DNS first and validate it before changing frontend DNS.

## Provisioning order

Review every saved plan before applying it.

Both new Cloudflare roots use the existing private GCS Terraform state bucket,
with independent `cloudflare/tunnel` and `cloudflare/public-routing` prefixes.
Create each ignored `backend.hcl` from its example before initialization. The
existing Cloudflare audio roots remain on local state until a later PR.

1. Apply `google/secrets` to create the `cloudflare-tunnel-token` container.
2. Apply `google/cloud-sql`; the tunnel root reads its private IP from remote
   state.
3. Apply the Cloud Run services and `google/private-service-routing` in the
   order documented in [`cloud-run.md`](cloud-run.md); the tunnel root reads
   the internal load-balancer address from that routing state.
4. Manually remove the unused route or retired tunnel whose Terraform state is
   no longer accessible. Preserve the account's default WARP profile, then let
   this root import that profile and its fallback-domain singleton as described
   in the tunnel root README.
5. Apply `cloudflare/tunnel`. It creates the remotely managed tunnel, ingress
   configuration, database `/32` route, and WARP include profile without
   touching either production DNS record.
6. Retrieve the connector token without printing or persisting it. Disable
   shell tracing and expose it only as `TF_VAR_cloudflare_tunnel_token`.
7. Apply `google/cloudflared-connector`. Its ephemeral variable and
   `secret_data_wo` field keep the token out of plan and state.
8. Confirm tunnel health before importing or changing production DNS.
9. Configure `cloudflare/public-routing` with the tunnel ID, then import the
   existing MCP, frontend, and WWW DNS records so Terraform updates rather than
   duplicates them.
10. Apply only the MCP DNS change, validate the entire MCP path, then apply the
   frontend and WWW DNS changes plus the canonical-host redirect, and validate
   the frontend path.

The Cloudflare API token needs account-level Cloudflare Tunnel Write or
Cloudflare One Networks Write for the private route and Zero Trust Write for
the WARP profile. Public routing additionally needs zone-level DNS Write and
Dynamic URL Redirects Edit for the public application zone. The cache policy
remains owned by `cloudflare/r2-public-audio`; apply its reviewed plan to add
the explicit MCP cache bypass without creating a second zone entry-point
ruleset for the same phase.

The tunnel root owns no public DNS records, but applying it changes the default
profile for every enrolled WARP device. Review the imported singleton diff and
the new route before applying:

The live WARP profile includes `10.193.0.3/32`, routed through the
`phrasely-production` tunnel. The legacy local-domain fallback list is empty.
Continue to treat each future Terraform plan as the approval boundary for
changes to this account-wide profile.

```sh
make plan  TF_TARGET=cloudflare/tunnel
make apply TF_TARGET=cloudflare/tunnel
```

A 403 from `GET /accounts/<account-id>/devices/policy` means the Terraform
token can manage the tunnel route but cannot read/import the WARP singleton.
Grant the token account-level **Zero Trust Write**, replace
`TF_VAR_cloudflare_api_token`, discard the failed saved plan, and create a new
plan.

A 403 from `POST /accounts/<account-id>/teamnet/routes` means the token lacks
**Cloudflare One Networks Write** or **Cloudflare Tunnel Write**. The similarly
named **Cloudflare One Connector: cloudflared Write** permission is not enough.
Imports completed earlier in a failed apply remain in state, so discard that
saved plan and create a fresh one after correcting the token.

After routing and the connector are ready, import the existing DNS records into
`cloudflare/public-routing`: `cloudflare_dns_record.mcp`,
`cloudflare_dns_record.frontend`, and `cloudflare_dns_record.www`. Importing
changes state only; it does not change DNS. Use a separately reviewed target
plan for `cloudflare_dns_record.mcp`. After the MCP validation passes, use one
target plan containing `cloudflare_dns_record.frontend`,
`cloudflare_dns_record.www`, and `cloudflare_ruleset.www_redirect`. Run an
untargeted public-routing plan at the end; it must show no additional changes.

## Connector token bootstrap

After the Cloudflare root creates the tunnel, get its ID from Terraform output.
Use a Cloudflare-authenticated `cloudflared tunnel token TUNNEL_ID` command or
the equivalent Cloudflare API call. Do not use the Terraform Cloudflare tunnel
token data source because its returned token is persisted in state.

```sh
set +x
export TF_VAR_cloudflare_tunnel_token="$(cloudflared tunnel token TUNNEL_ID)"
make plan TF_TARGET=google/cloudflared-connector
make apply TF_TARGET=google/cloudflared-connector
unset TF_VAR_cloudflare_tunnel_token
```

The secret is written through Google provider's write-only field. Increment
`tunnel_token_version` for every rotation so Terraform intentionally writes a
new Secret Manager version.

## Health checks

Cloudflare must report the tunnel as healthy with one connected replica. On
Google Cloud, inspect the instance and startup output:

```sh
gcloud compute instances describe cloudflared-connector-1 \
  --project="$GCP_PROJECT_ID" \
  --zone="australia-southeast1-a"

gcloud compute instances get-serial-port-output cloudflared-connector-1 \
  --project="$GCP_PROJECT_ID" \
  --zone="australia-southeast1-a" \
  --port=1
```

The systemd service restarts automatically. Its local readiness endpoint is
`http://127.0.0.1:20241/ready`; it is intentionally not exposed through an
inbound firewall rule. Cloudflare connection status and serial/system logs are
the remote health signals for the initial connector.

After DNS changes, public health checks must return 200 and a version header:

```sh
curl --fail --show-error --silent --dump-header - \
  --output /dev/null "https://<mcp-hostname>/health"

curl --fail --show-error --silent --dump-header - \
  --output /dev/null "https://<frontend-hostname>/health"
```

Confirm `X-Phrasely-Version` matches the deployed MCP and frontend versions.

## Private database access through WARP

The tunnel root advertises only the Cloud SQL private IP as a `/32`. Its
default WARP profile uses include mode with the same `/32`, so the route and
client steering stay aligned. Cloudflare forwards that TCP flow to the
`cloudflared` connector, whose VPC address can reach Cloud SQL through Private
Service Access. No public Cloud SQL address or public authorized network is
created.

After an approved apply:

1. Confirm the Phrasely tunnel is healthy and its private route matches the
   `cloud_sql_private_route` output from the tunnel root.
2. Reconnect the Cloudflare One client and confirm the default profile uses
   WARP mode with one split-tunnel include: the database `/32`.
3. From the host, test only the TCP path with
   `nc -vz <cloud-sql-private-ip> 5432`.
4. Run `psql` only inside a disposable `postgres:18` container, using an
   operator-managed database credential and the required TLS settings. Never
   invoke a host-installed PostgreSQL client. On Docker Desktop, check for
   overlap between Docker's subnet and the database route if the host TCP test
   succeeds but the container connection fails. Use the container command in
   [`cloud-sql-runbook.md`](cloud-sql-runbook.md#reports).

The WARP route supplies network reachability only. Database roles, passwords,
IAM, and TLS remain separate controls. Do not destroy the tunnel root to roll
back database access. Apply a reviewed empty include list first, then remove
the private-route resource in a second reviewed apply while retaining the
managed default-profile singletons. Neither operation changes Cloud SQL or
application access.

## Cloudflare behavior

Inspect the effective Cloudflare configuration for both hostnames. Confirm:

- no Access application protects either production hostname;
- no managed challenge, JavaScript challenge, CAPTCHA, or browser-cookie rule
  matches MCP or OAuth requests;
- the cache status for MCP and OAuth responses is `DYNAMIC` or `BYPASS`;
- no transform rule removes `Authorization` from requests;
- no response-header rule removes `WWW-Authenticate`;
- long-lived MCP Streamable HTTP requests are not redirected or rewritten.

An unauthenticated collection-backed MCP tool call must return the MCP OAuth
challenge, including its `mcp/www_authenticate` metadata. Inspect the HTTP
response and Cloudflare trace/logs to confirm the corresponding
`WWW-Authenticate` header reaches the client unchanged.

## OAuth and MCP validation

Use a fresh dynamic client, Authorization Code flow with S256 PKCE, and a test
Phrasely account. Keep tokens in temporary shell variables or an API client;
do not write them to the repository or command history.

Validate in this order:

1. `GET /.well-known/oauth-authorization-server` returns the production MCP
   issuer and endpoints on `<mcp-hostname>`.
2. `GET /.well-known/oauth-protected-resource` identifies the MCP resource and
   authorization server.
3. `POST /register` creates a public client without a client secret.
4. Start `/authorize` with `response_type=code`, the registered redirect URI,
   a random state, and an S256 code challenge.
5. Sign in through `<frontend-hostname>`, approve consent, and confirm the redirect
   returns the same state and a short-lived authorization code.
6. `POST /token` with `grant_type=authorization_code`, `client_id`, code,
   redirect URI, and verifier returns access and refresh tokens.
7. Use the access token in `Authorization: Bearer ...` to initialize MCP and
   call `tools/list`.
8. Call `list_phrases` and `sample_phrases`, then save a disposable test entry
   with `add_phrase` and remove it through the normal product flow.
9. Call the public `explore_phrase` and `render_phrase_choices` tools. Open the
   returned inline MCP Apps UI and use a Save button to verify its nested
   `tools/call` reaches `add_phrase` with the user's token.
10. Exchange the refresh token. Confirm the new access and refresh tokens work
    and the old refresh token is rejected.
11. `POST /revoke` for the current refresh token and confirm it can no longer
    be exchanged.

Inspect MCP and API logs for an authenticated collection call. The MCP request
to the API must contain the user's OAuth bearer token in `Authorization` and a
Google-signed token for the API Cloud Run audience in
`X-Serverless-Authorization`. Success at the API plus the existing focused Go
tests confirms Cloud Run consumed the Google token without replacing the user
token. A Cloud Run 403 before an API application log usually means the MCP
runtime invoker grant or token audience is wrong.

## Frontend validation

After moving `<frontend-hostname>`:

1. Load the public home page and `/health`.
2. Request a magic link and sign in through the production hostname.
3. Load `/phrases` and confirm `/fd/phrases` succeeds.
4. Add or edit a disposable phrase and confirm the private API receives it.
5. Load `/shuffle`, request related phrases, and play phrase audio.
6. Confirm internal load-balancer logs select `frontend-internal` for the
   public request and `api-internal` for frontend-to-API calls.
7. Request `https://<www-hostname>/health?source=validation` and confirm a
   `301` redirect to
   `https://<frontend-hostname>/health?source=validation`.

Frontend-to-API logs must show the same header separation as MCP: the Phrasely
JWT remains in `Authorization`, and the Google token is sent in
`X-Serverless-Authorization`.

## Maintenance freeze, shutdown, and emergency rollback

The fastest public-ingress kill switch is disabling the public tunnel routes.
With the current single connector, stopping its service or VM also blocks new
frontend and MCP requests without changing DNS. Use this during an approved
database recovery window and wait beyond the longest request timeout. Once
replicas exist, change the Cloudflare route so every replica stops serving
consistently instead of stopping one VM.

For planned maintenance of the initial single connector:

```sh
gcloud compute instances stop cloudflared-connector-1 \
  --project="$GCP_PROJECT_ID" \
  --zone="australia-southeast1-a"
```

Stopping the connector is not sufficient by itself for database rollback. Do
not reopen it until the selected database is verified, the API revision is
ready, and the single-writer invariant is restored.

For an origin-routing recovery that does not change databases:

1. Disable the tunnel routes to stop public traffic.
2. Diagnose the connector, internal load balancer, and Cloud Run services while
   keeping them intact.
3. Restore the last reviewed Cloudflare tunnel configuration and verify both
   public health paths before reopening traffic.
4. Keep Google Cloud resources intact unless a separately reviewed plan intentionally
   removes them.

## Credential rotation and recovery

Create or rotate the Cloudflare connector token, increment
`tunnel_token_version`, and apply the connector root with the new token as its
ephemeral variable. Recreate or restart the VM so startup fetches the newest
enabled Secret Manager version. Confirm a healthy connection, then revoke or
disable the old Cloudflare credential and old Secret Manager version. Emergency
revocation should first disable the public tunnel routes, revoke the tunnel
token in Cloudflare, disable all enabled versions of
`cloudflare-tunnel-token`, and confirm Cloudflare reports no active connector.

If the VM fails, inspect its serial output and Cloud NAT errors. A reviewed
replacement of the instance recreates it from Terraform; the token remains in
Secret Manager.

For higher availability, refactor the connector instance to use a map of names
and zones, with a Terraform `moved` block mapping the existing singleton to the
`cloudflared-connector-1` map entry. Add `cloudflared-connector-2` in a different
zone in `australia-southeast1`, reusing the same service account, subnet, NAT,
and Secret Manager token. The reviewed plan must show the existing VM moved in
state without replacement and exactly one new VM. After applying:

1. Confirm Cloudflare reports two active connections in separate zones.
2. Stop `cloudflared-connector-1` and validate MCP and frontend health through
   the remaining connection, then start it again.
3. Repeat with `cloudflared-connector-2`.
4. Record both instance names and zones in this runbook. To roll back the
   replica addition, first confirm the original connector is healthy, then
   remove only the second map entry through a reviewed Terraform plan.
