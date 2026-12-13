# Google Cloud production architecture record

Living Vocabulary runs entirely on Google Cloud application and database services, with
Cloudflare providing public DNS and private origin ingress. This document
records the resulting architecture and its intentional boundaries. Operational
details live in [`cloud-run.md`](cloud-run.md),
[`cloud-sql-runbook.md`](cloud-sql-runbook.md), and
[`cloudflare-tunnel.md`](cloudflare-tunnel.md).

## Production architecture

```text
Public users                         ChatGPT
     |                                  |
     v                                  v
livingvocabulary.com        mcp.livingvocabulary.com
     |                                  |
     +------------ Cloudflare ----------+
                       |
                Cloudflare Tunnel
                       |
              cloudflared connector
                       |
                       v
       Regional Internal Application Load Balancer
          |                    |                    |
          v                    v                    v
   Frontend Cloud Run     MCP Cloud Run       API Cloud Run
                                                |
                                      Direct VPC egress
                                                |
                                                v
                                      Cloud SQL PostgreSQL 18

Cloud Scheduler -> Phrase Digest Cloud Run Job -> Cloud SQL + Resend

Enrolled operator -> WARP -> Cloudflare Tunnel -> Cloud SQL private /32
```

The internal load balancer uses one forwarding rule and three host routes:

- configured frontend Host headers -> frontend serverless NEG
- configured MCP Host headers -> MCP serverless NEG
- `<api-private-hostname>` -> API serverless NEG

Only frontend and MCP receive public Cloudflare routes. The API hostname exists
only in private Cloud DNS. All three Cloud Run services use internal-only
ingress and have their default `run.app` routes disabled.

## Security model

- Cloudflare Tunnel is the only public origin path.
- API invocation requires private reachability and Cloud Run IAM.
- Frontend and MCP have separate runtime identities and scoped API
  `roles/run.invoker` grants.
- Each caller sends a Google ID token in `X-Serverless-Authorization` while the
  user's Living Vocabulary JWT or OAuth token remains in `Authorization`.
- The API pins an explicit numeric database-secret version and reaches
  private-IP Cloud SQL through `PRIVATE_RANGES_ONLY` Direct VPC egress.
- Database credentials and secret versions remain operator-managed and outside
  Terraform state.
- The Cloudflare tunnel Terraform root advertises only the Cloud SQL private
  `/32` through WARP; PostgreSQL authentication and TLS remain required after
  the network path is established.
- Phrase Digest has a dedicated runtime identity that can read only its two
  required secret containers. Cloud Scheduler invokes only that Job.

## Ownership boundaries

- Terraform owns service configuration, networking, IAM, Scheduler state,
  Cloud SQL infrastructure, Cloudflare Tunnel, the default WARP include
  profile, and DNS routing.
- GitHub Actions owns versioned images and deployed image updates.
- Operators own database roles, secret values and versions, backup/restore
  operations, and destructive approvals.
- Cloud Run owns revisions, instances, startup probes, and traffic execution.

Each Terraform root has independent GCS state. Cross-root dependencies use
`terraform_remote_state`; credentials never cross those boundaries.

## Intentional trade-offs

- The internal Application Load Balancer uses HTTP because the hop remains on
  private Google networking; public TLS terminates at Cloudflare and IAM
  independently authenticates API callers.
- Cloud SQL starts on zonal `db-g1-small`, proportional to the current workload.
  Increase the tier or switch to regional availability only after observed need.
- The tunnel currently uses one connector VM. A second zonal replica is an
  availability improvement, not a correctness requirement.
- Public frontend and MCP traffic share one regional internal load balancer to
  avoid another minimum proxy allocation.

## Operational invariants

- Do not create a public API route.
- Do not place interactive Cloudflare Access or browser challenges in front of
  MCP or OAuth routes.
- Do not run two writable production databases.
- Pause Cloud Scheduler before database-secret rotation or a deliberate manual
  Phrase Digest execution.
- Review and save every Terraform plan before apply.
- Never delete Cloud SQL, backups, dumps, or old secret versions as part of an
  application rollback.
- Keep public DNS, tunnel ingress, and load-balancer Host rules aligned for each
  public hostname.

## Production commissioning and validation record

On 6 December 2026, the approved maintenance window froze writes, restored the
final PostgreSQL 18 backup into Cloud SQL, and completed schema, extension,
index, ownership, count, and application-read verification. Secret Manager
version `3` was pinned for the API; its new revision became ready and received
100% of traffic before ingress reopened. Acceptance covered health, magic-link
authentication, phrase CRUD, semantic search, OAuth, MCP tools and inline UI,
and frontend `/fd` behavior. A separately approved manual Phrase Digest run
succeeded, after which Cloud Scheduler was enabled for `30 8 * * *` in
`Australia/Adelaide` (8:30 AM).

The observation window completed successfully. On 7 December 2026, the owner
explicitly approved retirement of the former production environment.
