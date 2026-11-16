# Draft: Railway to Google Cloud migration plan

> Selected architecture for implementation review. This is a plan, not an
> implementation record. No infrastructure described here has been applied.

## Goals

- Move the frontend, API, MCP server, phrase-digest worker, and PostgreSQL from
  Railway to Google Cloud.
- Keep public Cloud Run origins private and expose only the intended frontend
  and MCP hostnames through Cloudflare Tunnel.
- Keep the API reachable only through the private GCP network.
- Preserve Phrasely JWT and OAuth authentication.
- Require Google workload IAM between services from the first private API
  integration.
- Keep migration steps reversible and avoid a big-bang cutover.

## Proposed production architecture

```text
Public users                         ChatGPT
     |                                  |
     v                                  v
getphrasely.com                  mcp.getphrasely.com
     |                                  |
     +------------ Cloudflare ----------+
                       |
                Cloudflare Tunnel
                       |
              cloudflared VM replica(s)
                       |
                       v
       Regional Internal Application Load Balancer
          |                    |                    |
          v                    v                    v
   Frontend Cloud Run     MCP Cloud Run       API Cloud Run
   host: getphrasely.com  host: mcp...         private host only
                                                |
                                                v
                                      Cloud SQL for PostgreSQL

Cloud Scheduler -> Phrase Digest Cloud Run Job -> Cloud SQL + Resend
```

The internal load balancer uses one forwarding rule and host-based routing:

- `getphrasely.com` -> frontend serverless NEG
- `mcp.getphrasely.com` -> MCP serverless NEG
- `api.internal.getphrasely.com` -> API serverless NEG

Only the frontend and MCP hostnames receive public Cloudflare routes. The API
hostname exists only in private Cloud DNS.

Cloudflare remains authoritative for the public `getphrasely.com` DNS zone.
Google Cloud DNS hosts only a private `internal.getphrasely.com` zone attached
to the application VPC. This is split-horizon DNS: it requires no public zone
delegation and no public Cloudflare record for `api.internal.getphrasely.com`.

## Security model for the initial migration

- Frontend, MCP, and API use internal-only Cloud Run ingress.
- Their default `run.app` URLs are disabled only after the private paths have
  been tested and rollback is ready.
- Cloudflare Tunnel is the only public path to the frontend and MCP origins.
- The API is not published through Cloudflare.
- API invocation requires both private network reachability and Google workload
  IAM from day one.
- Frontend and MCP use separate runtime service accounts. Only those identities
  receive `roles/run.invoker` on the API.
- Frontend and MCP attach a cached Google-signed ID token in
  `X-Serverless-Authorization`. The token audience is the API Cloud Run service
  URL (or an explicitly configured custom audience).
- The user's Phrasely JWT or OAuth token remains in `Authorization`, preserving
  the existing application-authentication contract.
- The API keeps `invoker_iam_disabled = false`, as it is in the current
  Terraform.

## Initial implementation review

The proposed private-origin path is supported by Google Cloud, subject to these
constraints:

- The regional internal Application Load Balancer, each serverless NEG, and
  its backing Cloud Run service must be in the same region. Keep all of them in
  `australia-southeast1`.
- Cloud Run callers must route requests through the VPC for the traffic to be
  considered internal. Frontend and MCP therefore need Direct VPC egress, and
  `API_HOST` must resolve to the internal load balancer's private address.
- The load balancer path and Cloud Run ingress restriction are separate from
  the Cloud Run IAM invocation check. Every caller must satisfy both the
  network path and `roles/run.invoker` requirements.
- Disabling the default `run.app` URL is still a pre-GA Cloud Run feature. Treat
  it as an optional final hardening step with a tested rollback, not as a
  prerequisite for private ingress. Internal-only ingress already blocks
  internet requests to that URL.

References:

- [Set up a regional internal Application Load Balancer with Cloud Run](https://cloud.google.com/load-balancing/docs/l7-internal/setting-up-l7-internal-serverless)
- [Private networking and Cloud Run](https://cloud.google.com/run/docs/securing/private-networking)
- [Restrict network endpoint ingress for Cloud Run](https://cloud.google.com/run/docs/securing/ingress)

## Proposed PR sequence

### PR 1: Private API networking

`feat(infra): add private Cloud Run API ingress`

- Create the shared VPC and required regional subnets.
- Create separate application and proxy-only subnets in
  `australia-southeast1`; enable Private Google Access on the application
  subnet.
- Reserve a Private Service Access range and connection for the later Cloud SQL
  root.
- Keep foundational networking independent of every service Terraform state.
- Add a separate private-service-routing root after the API exists. It creates
  the regional internal Application Load Balancer, API serverless NEG, host
  route, and private API DNS record.
- Read the API service and foundational network details through
  `terraform_remote_state` rather than duplicating them in routing variables.
- Configure frontend Direct VPC egress for private ranges.
- Point frontend `API_HOST` at the private API hostname.
- Read the network, subnet, private API origin, API service name, and workload
  token audience from the networking, routing, and API remote states.
- Keep API IAM invocation checks enabled and grant the frontend runtime service
  account `roles/run.invoker` on the API only.
- Add cached Google-signed ID-token injection to the frontend API client using
  `X-Serverless-Authorization`, without changing the Phrasely user token in
  `Authorization`.
- Keep local development free of Google credentials by enabling workload-token
  injection only when its audience is explicitly configured.
- Add focused tests for service-token injection, application-token
  preservation, caching, and the no-audience local-development path.
- Merge, release, deploy, and health-check the compatible frontend image while
  it still uses the previous API configuration. Only then apply the frontend
  Terraform changes that switch `API_HOST` and enable workload authentication.
- Retain the API `run.app` URL during validation, protected by internal-only
  ingress.
- After apply, verify API `/health` through Cloud Run readiness and verify
  magic-link requests, authenticated API proxying, and audio proxying from the
  frontend through the private hostname. These checks remain pending until the
  reviewed Terraform plans are applied.
- Document provisioning, verification, and rollback, including restoring the
  previous `API_HOST` and detaching Direct VPC egress.

### PR 2: Cloud SQL foundation

`feat(infra): provision Cloud SQL for PostgreSQL`

- Provision PostgreSQL 18 with private networking, backups, and deletion
  protection.
- Reuse the Private Service Access connection created by the network
  foundation; do not create a second VPC or peering range.
- Store credentials in Secret Manager; do not place values in Terraform state.
- Add a Railway-to-Cloud-SQL migration and rollback runbook.
- Perform a test restore without cutting production over.

### PR 3: MCP on Cloud Run

`feat(infra): deploy MCP service to Cloud Run`

- Add the MCP runtime identity and service configuration.
- Grant the MCP runtime service account `roles/run.invoker` on the API only and
  add the same cached `X-Serverless-Authorization` token mechanism used by the
  frontend.
- Add Artifact Registry publish and Cloud Run deployment workflows.
- Add an MCP serverless NEG and internal load-balancer host route.
- Prepare the internal load-balancer host route; add the public or staging
  Cloudflare route with the Tunnel connector in PR 5.
- Treat the successful startup probe, matching ready revision, versioned-image
  verification, and green release workflow as PR 3's deployment validation.
- Defer end-to-end OAuth, MCP, inline UI, workload-authentication, and
  Cloudflare behavior checks until PR 5 provides the real tunnel path; do not
  create a temporary VPC client solely for pre-tunnel validation.

### PR 4: Phrase Digest as a Cloud Run Job

`feat(infra): deploy phrase digest Cloud Run job`

- Deploy the existing one-shot worker image as a Cloud Run Job.
- Give it a dedicated runtime identity and only its required secret access.
- Add a Cloud Scheduler trigger, initially disabled.
- Add manual execution and delivery-verification instructions.
- Do not add a load balancer or serving URL.

### PR 5: Private frontend and Cloudflare Tunnel

`feat(infra): route private frontend through Cloudflare Tunnel`

- Add a small `cloudflared` connector VM with no public inbound access.
- Store the tunnel credential in Secret Manager.
- Add the frontend serverless NEG and load-balancer host route.
- Add public Cloudflare routes for frontend and MCP only.
- Through `mcp.getphrasely.com`, test health, OAuth discovery, registration,
  authorization, token exchange, refresh, revocation, MCP initialization,
  tools, and the inline UI. Confirm MCP-to-API workload authentication and
  preservation of the user's OAuth token.
- Ensure Cloudflare does not cache or challenge MCP and OAuth routes and
  preserves `Authorization` and `WWW-Authenticate` headers.
- Add tunnel health, shutdown, credential-revocation, and recovery runbooks.
- Start with one connector for validation; use replicas in different zones for
  production availability.

### PR 6: Lock down origins and cut over

`feat(infra): complete GCP production cutover`

- Validate all private load-balancer and tunnel routes.
- Disable default `run.app` URLs for frontend, MCP, and API.
- Freeze Railway writes during a short maintenance window.
- Perform the final PostgreSQL migration and verification.
- Switch production Cloudflare routes to the tunnel.
- Enable the phrase-digest schedule.
- Keep Railway intact but read-only during the rollback window.
- Retire Railway only after an agreed observation period.

## Cloudflare considerations

- Cloudflare Tunnel makes the origin private; it does not make the public
  product accessible only to employees.
- Do not put the production frontend or MCP endpoint behind an interactive
  Cloudflare Access login.
- Cloudflare Access is appropriate for staging or administrative hostnames.
- The MCP hostname must support machine clients without JavaScript challenges,
  CAPTCHA, or browser-cookie requirements.
- Disabling a Cloudflare route or tunnel is an emergency public-ingress kill
  switch. With multiple connector replicas, stop access at Cloudflare rather
  than stopping VMs one by one.

## Internal load-balancer TLS decision

Use HTTP on the regional internal Application Load Balancer frontend for the
initial migration. Public TLS terminates at Cloudflare, and Cloudflare Tunnel
protects traffic between Cloudflare and the `cloudflared` connector. Traffic
from the connector or a Cloud Run caller to the internal load balancer stays on
private Google Cloud networking, which provides network-layer authentication,
integrity protection, and encryption. API requests additionally require a
Google-signed workload identity token.

This avoids introducing regional certificate lifecycle, public DNS
authorization, or a private CA and custom client trust solely for an internal
hop. Reconsider HTTPS if a compliance requirement mandates application-layer
TLS on every hop, untrusted workloads share the VPC, or hybrid clients cross a
separate trust boundary.

## Cost expectations

- A regional internal Application Load Balancer has a minimum allocation of
  three managed proxy instances.
- At current list pricing, the minimum is approximately USD 54.75 per month,
  plus low usage-based data-processing charges.
- One forwarding rule can route all three services, avoiding another
  three-proxy minimum.
- Private Cloud DNS is approximately USD 0.20 per managed zone per month plus
  query charges.
- Connector VM, Cloud Run, Cloud SQL, logging, storage, and network traffic are
  additional.
- The current Google for Startups credit is USD 2,000, valid from 15 October
  2026 to 15 October 2027. The load-balancer minimum would consume roughly
  USD 605 from mid-November 2026 through credit expiry.
- The design should remain affordable without assuming another startup grant.

## Migration and rollback principles

- Build and test every GCP service before moving production traffic.
- Test a database restore before the final database cutover.
- Do not run the Railway and Cloud SQL databases as independent writable
  primaries.
- During cutover, freeze writes, migrate, verify, then switch traffic.
- Keep Railway services and database available in a read-only rollback state.
- Define objective rollback triggers, owners, and the rollback-window duration
  before cutover.
- Do not apply Terraform, deploy, change Cloudflare production routes, or
  retire Railway without explicit review and approval.

## Questions for review

1. Confirmed for implementation: use one regional internal Application Load
   Balancer with one serverless NEG and backend service per Cloud Run service,
   all in `australia-southeast1`.
2. Resolved: TLS terminates at Cloudflare and the regional internal load
   balancer uses HTTP, protected by private networking, Google network-layer
   encryption, and workload IAM.
3. Given that disabling the default Cloud Run URL remains pre-GA, should it be
   omitted from the initial production cutover and reconsidered separately?
4. Should the connector start as one VM or two zonally separated replicas?
5. What Cloud SQL size, availability mode, backup retention, and point-in-time
   recovery settings fit the current user base and recovery objectives?
6. What maintenance window and maximum acceptable data-loss interval should
   govern the database cutover?
7. Resolved: workload IAM is required from the first private API integration;
   there is no network-trust-only migration phase.
8. Should frontend, MCP, and API infrastructure live in separate Terraform
   roots or in a shared networking/service-routing root?
9. Which Cloudflare WAF, bot, rate-limit, caching, and timeout rules are needed
   without breaking MCP Streamable HTTP and OAuth?
10. What observation period is required before Railway is retired?
