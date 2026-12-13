# Domain migration: getphrasely.com to livingvocabulary.com

This is a temporary operator runbook for the active public-domain migration.
Delete it, and the links to it, after the compatibility cleanup is complete.
It does not authorize an apply, deployment, DNS edit, secret change, or other
production mutation; each of those remains a separately reviewed action.

## Result and temporary compatibility

The target public origins are:

- frontend: `https://livingvocabulary.com`
- MCP and OAuth: `https://mcp.livingvocabulary.com`
- editorial audio: `https://assets.livingvocabulary.com`

The `getphrasely.com` apex and `www` host remain proxied so Cloudflare can issue
path-and-query-preserving redirects. During migration only, the internal load
balancer and Tunnel accept both old and new frontend and MCP Host headers, the
old MCP DNS record remains available for routing rollback, and the old asset
hostname remains available while cached or indexed URLs age out. Existing
old-host MCP connections cease to be valid when canonical discovery metadata
is deployed, as called out in the sequence below. Internal `phrasely` resource
names and provider-side IDs remain stable. The committed Terraform `moved`
blocks rename selected state addresses without replacing those resources.

## Ownership and dependency order

| Root | Responsibility during migration |
| --- | --- |
| `google/private-service-routing` | Accept canonical and old frontend/MCP Host headers at the internal load balancer |
| `cloudflare/tunnel` | Send those hostnames to the load balancer |
| `cloudflare/public-routing` | Own both zones, canonical DNS, compatibility DNS, and website redirects |
| `cloudflare/r2-public-audio` | Serve and cache canonical and compatibility audio hostnames |
| Cloud Run roots | Advertise canonical frontend, MCP/OAuth, magic-link, and audio origins |

Apply origin acceptance before public routing: private service routing, Tunnel,
public routing and audio, then application configuration. Never publish the
private API hostname.

## Preconditions

- Use ignored production `backend.hcl` and `terraform.tfvars` files; never
  commit credentials, state, saved plans, or secret values.
- Confirm the GCS state bucket has object versioning or another tested state
  recovery mechanism before applying the address moves. Do not store a state
  snapshot in the repository.
- Put the canonical hostname first and the old hostname second in the
  `frontend_hostnames` and `mcp_hostnames` lists used by private service routing
  and Tunnel.
- Set every `legacy_*` hostname and `legacy_zone_id` input to the exact hostname
  and zone already represented by the production state. The committed `moved`
  blocks are non-destructive only when those inputs identify the existing
  resources.
- Confirm the Cloudflare token has the documented permissions for both zones.
- Verify a `livingvocabulary.com` sender domain in Resend before changing
  `EMAIL_FROM` for the API or Phrase Digest worker.
- Build and test application images that understand the canonical origins
  before changing Cloud Run environment variables.
- Create fresh, untargeted plans and review cost, IAM, ingress, secrets,
  deletions, replacements, and moved resources before each separately approved
  apply. Do not use a targeted apply for this migration.

## Migration sequence

1. Update the ignored production inputs for
   `google/private-service-routing` and `cloudflare/tunnel` with canonical-first
   dual hostname lists.
2. Plan and apply `google/private-service-routing`. The plan should add Host
   rules without replacing the internal load balancer or its backends.
3. Plan and apply `cloudflare/tunnel`. The plan should add ingress rules without
   replacing the tunnel, connector, WARP route, or account singletons.
4. Configure `cloudflare/public-routing` with both zone IDs and the existing
   tunnel ID. Its first migration plan must show the committed moves of the old
   apex, MCP, `www`, and redirect resources without destroy/create replacement,
   plus creation of the canonical records. Keep
   `legacy_redirect_enabled = false` for this apply so old website traffic
   continues to use its pre-migration route.
5. Plan and apply `cloudflare/r2-public-audio`. Add the canonical asset custom
   domain and canonical-zone cache rules while retaining the old asset domain.
6. Wait for Cloudflare certificate issuance. Verify the canonical frontend,
   MCP/OAuth discovery, and a representative audio object before changing
   application-advertised URLs.
7. Release the compatible API, MCP, frontend, and Phrase Digest images. Phrase
   Digest uses the backend release version and must be deployed before its new
   `BASE_URL` configuration is applied.
8. Separately plan and apply `google/cloud-run-api` with
   `BASE_URL=https://livingvocabulary.com` and
   `google/cloud-run-phrase-digest` with
   `BASE_URL=https://livingvocabulary.com`; then apply
   `google/cloud-run-frontend` with
   `AUDIO_PUBLIC_BASE_URL=https://assets.livingvocabulary.com`.
9. Plan and apply `google/cloud-run-mcp` with canonical MCP and frontend base
   URLs. This makes the old MCP host return discovery metadata for the new
   issuer and resource, so existing old-host connections should be treated as
   invalid from this point. Immediately update the ChatGPT/OpenAI app
   configuration to use `https://mcp.livingvocabulary.com/mcp`, complete any
   required domain verification, refresh the connector definitions, and
   reconnect both private users. The existing app ID remains unchanged.
10. If the new Resend domain is verified, update `EMAIL_FROM` for both the API
   and Phrase Digest worker in separately reviewed service plans.
11. Update the ignored landing-audio publisher configuration so
    `PUBLIC_AUDIO_BASE_URL=https://assets.livingvocabulary.com`, run
    `task publish-landing-audio`, inspect the manifest diff, and confirm every
    manifest object resolves on the canonical asset host.
12. Complete the verification below. Users must request a new magic link and
    sign in on `livingvocabulary.com` because the frontend authentication
    cookies are host-only and do not transfer from the old origin.
13. Set `legacy_redirect_enabled = true`, create a fresh untargeted
    `cloudflare/public-routing` plan, and apply the old apex and `www` redirect.
    Confirm both preserve the original path and query string.
14. After the permanent redirects are live and verified, submit the domain
    move in Google Search Console using Change of Address and submit the
    canonical sitemap. Keep both verified properties available while Google
    processes the move.

## Verification

- `https://livingvocabulary.com/health` succeeds and browser sign-in via a new
  magic link returns to the canonical frontend.
- Phrase list, create, update, delete, search, Shuffle, related phrases, and
  phrase audio work through the frontend proxy.
- OAuth discovery, dynamic registration, authorization with PKCE, token and
  refresh exchange, revocation, MCP initialization, authenticated tools, public
  exploration tools, and the inline save UI work at the canonical MCP origin.
- Landing-page audio is served from `assets.livingvocabulary.com` with the
  expected cache and content headers.
- Canonical pages, `robots.txt`, `sitemap.xml`, `llms.txt`, and Open Graph data
  expose only the canonical public URLs.
- `https://www.livingvocabulary.com/health?source=validation` redirects once to
  `https://livingvocabulary.com/health?source=validation`.
- After redirects are enabled, both `https://getphrasely.com/guide?source=validation`
  and `https://www.getphrasely.com/guide?source=validation` redirect once to
  `https://livingvocabulary.com/guide?source=validation`.
- Cloud Run and application logs show the expected backend selections and no
  authentication, redirect-loop, certificate, or cache-policy errors.

## Rollback

Before enabling old-site redirects, leave the old route serving while the
canonical path is repaired. After enabling them, set
`legacy_redirect_enabled = false` and apply only a newly reviewed
`cloudflare/public-routing` plan to restore compatibility routing. If an
application-origin change is faulty, restore the previous Cloud Run public base
URLs and deploy known-good API, MCP, frontend, and Phrase Digest images through
the normal release path. Digest links and the MCP widget domain follow
`BASE_URL` and `MCP_BASE_URL`; restore those variables with the corresponding
known-good images. The frontend audio origin also has a compiled local default,
so retain its explicit production environment value during rollback.

Do not roll back by destroying the shared tunnel, internal load balancer, R2
bucket, Cloud Run services, DNS zones, Terraform state, or compatibility
resources. Retaining the dual Host rules makes a non-destructive rollback
possible.

## Final cleanup

After both private users have reconnected and the canonical flows have remained
healthy for an agreed observation window:

1. Remove the old MCP DNS record, Tunnel ingress rule, and load-balancer Host
   rule together in coordinated, reviewed plans.
2. Remove the old website hostname from the Tunnel and load balancer after the
   Cloudflare edge redirect is confirmed healthy. Keep its proxied redirect DNS
   and redirect rule for as long as the old domain is retained.
3. Remove the old asset custom domain and legacy cache branch only after logs
   show it is no longer needed for cached, indexed, or linked content.
4. Reduce the production `frontend_hostnames` and `mcp_hostnames` inputs to the
   canonical hostnames only. In a follow-up cleanup, consider replacing the
   temporary list variables with singular variables if no future multi-host
   contract is required.
5. Remove compatibility-only MCP variables and resources after their state has
   been safely removed. Remove committed `moved` blocks only after every
   relevant state has adopted the destination addresses and a later plan is
   clean.
6. Confirm canonical-only frontend, MCP, OAuth, magic-link, SEO, email, and
   audio behavior again.
7. Delete this file and remove every `domain-migration.md` pointer from the
   permanent documentation.

The migration is complete only when the compatibility MCP and origin routes are
gone, the old website redirect remains intentional, canonical-only validation
passes, and permanent documentation describes only the resulting system.
