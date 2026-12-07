# Cloudflare Tunnel

Creates the remotely managed Phrasely tunnel and sends the frontend and MCP
hostnames to the regional internal Application Load Balancer. It deliberately
creates no public DNS record and no route for
`<api-private-hostname>`.

Applying this root alone does not change public DNS. The separate
`cloudflare/public-routing` root already owns the production frontend, MCP, and
WWW records that send traffic through this tunnel.

Copy `backend.hcl.example` to the ignored `backend.hcl` and set the existing
Phrasely Terraform state bucket. This root stores its state under the
`cloudflare/tunnel` prefix in that bucket.

The root also does not read the connector token. Cloudflare's Terraform token
data source stores the token in state, so retrieve it only during the connector
bootstrap described in `docs/cloudflare-tunnel.md`.

From `infra/terraform`:

```sh
cp cloudflare/tunnel/backend.hcl.example cloudflare/tunnel/backend.hcl
make init  TF_TARGET=cloudflare/tunnel
make check TF_TARGET=cloudflare/tunnel
make plan  TF_TARGET=cloudflare/tunnel
make apply TF_TARGET=cloudflare/tunnel
make output TF_TARGET=cloudflare/tunnel
```
