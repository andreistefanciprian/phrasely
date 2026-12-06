# Public Cloudflare routing

Owns the production DNS records that switch public traffic from Railway to the
already healthy Cloudflare Tunnel, plus the canonical-host redirect:

- `<mcp-hostname>`
- `<frontend-hostname>`
- `<www-hostname>` (301 redirect to `<frontend-hostname>`, preserving path and
  query string)

All three DNS records carry a `Managed by Terraform` Cloudflare comment. This
metadata field does not affect DNS responses.

This root is the PR 5 cutover boundary. Do not apply it while provisioning the
tunnel, connector, Cloud Run services, or internal load-balancer routes.

Copy `backend.hcl.example` to the ignored `backend.hcl` and set the existing
Phrasely Terraform state bucket. This root stores its state under the
`cloudflare/public-routing` prefix in that bucket.

Before the first plan, record the current Railway record IDs, values, proxy
settings, and TTLs. Import all three existing records so Terraform updates them
rather than attempting to create duplicates. Review and apply the MCP record
first, complete the MCP/OAuth validation, and only then apply the frontend and
WWW resources. See `docs/cloudflare-tunnel.md` for the staged commands and
rollback.

The API token needs `DNS Write` and `Dynamic URL Redirects Edit` for the
configured public application zone.
