# Public Cloudflare routing

Owns the production DNS records that route public traffic through the
Cloudflare Tunnel, plus the canonical-host redirect:

- `<mcp-hostname>`
- `<frontend-hostname>`
- `<www-hostname>` (301 redirect to `<frontend-hostname>`, preserving path and
  query string)

All three DNS records carry a `Managed by Terraform` Cloudflare comment. This
metadata field does not affect DNS responses.

This root owns only public DNS and the canonical-host redirect. Keeping its
state separate from the tunnel, connector, Cloud Run services, and internal
load balancer ensures routing plans remain scoped and independently reviewable.

Copy `backend.hcl.example` to the ignored `backend.hcl` and set the existing
Phrasely Terraform state bucket. This root stores its state under the
`cloudflare/public-routing` prefix in that bucket.

When adopting existing records, record their IDs, values, proxy settings, and
TTLs, then import all three so Terraform updates them rather than attempting to
create duplicates. Review DNS-only plans independently from tunnel and service
changes. See `docs/cloudflare-tunnel.md` for validation and recovery.

The API token needs `DNS Write` and `Dynamic URL Redirects Edit` for the
configured public application zone.
