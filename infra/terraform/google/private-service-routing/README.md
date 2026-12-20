# Private Cloud Run service routing

Creates the regional internal Application Load Balancer, frontend, API, and MCP
serverless NEGs and backend services, host routes, and private API DNS record. It reads
the service and foundational network details from their GCS Terraform states.

Apply `private-networking` first, followed by `cloud-run-api`,
`cloud-run-mcp`, and `cloud-run-frontend`. This root comes after all four because a serverless NEG
requires its target Cloud Run service to exist.

Cloudflare remains authoritative for public frontend DNS. The frontend and MCP
hostname lists define the Host headers routed to their respective serverless
NEGs. The API
record is written only to the private Cloud DNS zone created by
`private-networking`. This root does not create public MCP DNS or a Cloudflare
route. The separate Cloudflare root connects those public hostnames through
the tunnel. It never publishes the API hostname.

The temporary dual-hostname configuration and its removal are documented in
[`docs/domain-migration.md`](../../../../docs/domain-migration.md).

## HTTP frontend decision

The internal load balancer intentionally uses HTTP on port 80. Public TLS
terminates at Cloudflare, Cloudflare Tunnel protects the path to its connector,
and the remaining load-balancer hop stays on private Google Cloud networking.
Google provides network-layer authentication, integrity protection, and
encryption for private VPC traffic; Cloud Run IAM independently authenticates
the API caller.

Using HTTPS here would also require regional certificate management through
public DNS authorization or a private CA plus client trust configuration.
Revisit that cost if compliance requires application-layer TLS on every hop or
the VPC trust boundary expands.

## Configure and apply

From `infra/terraform/google`:

```sh
cp private-service-routing/backend.hcl.example private-service-routing/backend.hcl
cp private-service-routing/terraform.tfvars.example private-service-routing/terraform.tfvars
```

Set `terraform_state_bucket` to the same bucket named in `backend.hcl`, then
review the state prefixes. From `infra/terraform`:

```sh
make init  TF_TARGET=google/private-service-routing
make check TF_TARGET=google/private-service-routing
make plan  TF_TARGET=google/private-service-routing
make apply TF_TARGET=google/private-service-routing
make output TF_TARGET=google/private-service-routing
```
