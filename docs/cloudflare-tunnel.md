# Cloudflare Tunnel operations and validation

This runbook covers the PR 5 validation path from Cloudflare through the
private connector and regional internal Application Load Balancer to the
frontend and MCP Cloud Run services. Railway remains the rollback target and
its database and Phrase Digest cron remain authoritative during this phase.

## Safety boundaries

- Do not create a public route for `<api-private-hostname>`.
- Do not disable Cloud Run's default URLs in this phase.
- Do not enable Cloudflare Access, browser challenges, CAPTCHA, or caching on
  MCP and OAuth traffic.
- Do not cut the database over or enable the Cloud Scheduler job.
- Record the existing Railway DNS record IDs, types, values, proxy settings,
  and TTLs before changing either production hostname.
- Apply MCP DNS first and validate it before changing frontend DNS.

## Provisioning order

Review every saved plan before applying it.

Both new Cloudflare roots use the existing private GCS Terraform state bucket,
with independent `cloudflare/tunnel` and `cloudflare/public-routing` prefixes.
Create each ignored `backend.hcl` from its example before initialization. The
existing Cloudflare audio roots remain on local state until a later PR.

1. Apply `google/secrets` to create the `cloudflare-tunnel-token` container.
2. Apply `cloudflare/tunnel`. It creates the remotely managed tunnel and its
   ingress configuration without touching either production DNS record.
3. Retrieve the connector token without printing or persisting it. Disable
   shell tracing and expose it only as `TF_VAR_cloudflare_tunnel_token`.
4. Apply `google/cloudflared-connector`. Its ephemeral variable and
   `secret_data_wo` field keep the token out of plan and state.
5. Apply `google/cloud-run-frontend`, then `google/private-service-routing`.
6. Confirm tunnel health before importing or changing production DNS.
7. Configure `cloudflare/public-routing` with the tunnel ID, then import the
   existing MCP, frontend, and WWW DNS records so Terraform updates rather than
   duplicates them.
8. Apply only the MCP DNS change, validate the entire MCP path, then apply the
   frontend and WWW DNS changes plus the canonical-host redirect, and validate
   the frontend path.

The Cloudflare API token needs account-level Cloudflare One Connector:
cloudflared Write, plus zone-level DNS Write and Dynamic URL Redirects Edit for
the public application zone. The cache policy remains owned by
`cloudflare/r2-public-audio`; apply its reviewed plan to add the explicit MCP
cache bypass without creating a second zone entry-point ruleset for the same
phase.

The tunnel root is safe to apply during provisioning because it owns no public
DNS records:

```sh
make plan  TF_TARGET=cloudflare/tunnel
make apply TF_TARGET=cloudflare/tunnel
```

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

## Shutdown and emergency rollback

The fastest public-ingress kill switch is disabling the public tunnel routes
or restoring the recorded Railway DNS records. Do not stop only the connector
VM once replicas exist; change the Cloudflare route so all replicas stop
serving consistently.

For planned maintenance of the initial single connector, stop its service or
VM only after public DNS has been restored to Railway:

```sh
gcloud compute instances stop cloudflared-connector-1 \
  --project="$GCP_PROJECT_ID" \
  --zone="australia-southeast1-a"
```

For validation rollback:

1. Restore the recorded Railway MCP DNS record and verify Railway MCP health.
2. Restore the recorded Railway frontend DNS record and verify Railway health
   and authentication.
3. Restore the recorded Railway WWW DNS record and disable the WWW redirect if
   the Railway frontend must serve that hostname during rollback.
4. Leave Railway's database and Phrase Digest cron unchanged throughout.
5. Keep the GCP connector, load balancer, and Cloud Run services intact for
   diagnosis unless a separately reviewed plan intentionally removes them.

## Credential rotation and recovery

Create or rotate the Cloudflare connector token, increment
`tunnel_token_version`, and apply the connector root with the new token as its
ephemeral variable. Recreate or restart the VM so startup fetches the newest
enabled Secret Manager version. Confirm a healthy connection, then revoke or
disable the old Cloudflare credential and old Secret Manager version. Emergency
revocation should first restore Railway DNS, revoke the tunnel token in
Cloudflare, disable all enabled versions of `cloudflare-tunnel-token`, and
confirm Cloudflare reports no active connector.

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
