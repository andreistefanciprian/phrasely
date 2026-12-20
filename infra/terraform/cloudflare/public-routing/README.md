# Public Cloudflare routing

Owns the configured public DNS records and canonical redirects across the
application zones:

- `<mcp-hostname>`
- `<frontend-hostname>`
- `<www-hostname>` (301 redirect to `<frontend-hostname>`, preserving path and
  query string)

All DNS records carry a `Managed by Terraform` Cloudflare comment. This
metadata field does not affect DNS responses.

This root owns only public DNS and the canonical-host redirect. Keeping its
state separate from the tunnel, connector, Cloud Run services, and internal
load balancer ensures routing plans remain scoped and independently reviewable.

Copy `backend.hcl.example` to the ignored `backend.hcl` and set the existing
Terraform state bucket. This root stores its state under the
`cloudflare/public-routing` prefix in that bucket.

The temporary zone overlap, redirect switch, state moves, verification,
rollback, and cleanup are documented only in
[`docs/domain-migration.md`](../../../../docs/domain-migration.md). Review
DNS-only plans independently from tunnel and service changes.

The API token needs `DNS Write` and `Dynamic URL Redirects Edit` for both the
canonical and legacy application zones.
