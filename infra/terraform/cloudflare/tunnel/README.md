# Cloudflare Tunnel

Creates the remotely managed Phrasely tunnel and sends the frontend and MCP
hostnames to the regional internal Application Load Balancer. It deliberately
creates no public DNS record and no route for
`api.internal.getphrasely.com`.

Applying this root does not redirect production traffic. Railway remains
authoritative until the separate `cloudflare/public-routing` root is applied.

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
