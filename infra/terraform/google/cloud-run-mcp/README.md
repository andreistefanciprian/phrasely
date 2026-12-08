# MCP on Cloud Run

Creates the internal-only `mcp` Cloud Run service and its dedicated runtime
identity. Public traffic reaches it only through the internal load balancer and
Cloudflare Tunnel; its default `run.app` URI is disabled.

The service configuration sets `LOG_LEVEL=DEBUG` for request-level diagnostics.

The service uses Direct VPC egress to call the private API through the regional
internal load balancer. It obtains a Google-signed ID token from the metadata
server and sends it in `X-Serverless-Authorization`; the user's OAuth token
remains in `Authorization`. Only the MCP runtime identity receives
`roles/run.invoker` on the API.

## Required image gate

Publish a versioned MCP image containing workload-token injection before
applying this root. An older image cannot invoke the IAM-protected API.

## Configure and apply

From `infra/terraform/google`:

```sh
cp cloud-run-mcp/backend.hcl.example cloud-run-mcp/backend.hcl
cp cloud-run-mcp/terraform.tfvars.example cloud-run-mcp/terraform.tfvars
```

Set the state bucket, project, versioned image, deployer identity, private API
hostname, and remote-state prefixes. Then run from `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-run-mcp
make check TF_TARGET=google/cloud-run-mcp
make plan  TF_TARGET=google/cloud-run-mcp
make apply TF_TARGET=google/cloud-run-mcp
make output TF_TARGET=google/cloud-run-mcp
```

## Configure GitHub Actions

After applying the Terraform root, configure the service name used by the MCP
deployment workflow:

```sh
gh variable set GCP_MCP_CLOUD_RUN_SERVICE --body "mcp"
```

The existing Google Cloud, Workload Identity, deployer service account, and
Artifact Registry variables are reused. The complete repository-variable setup
is documented in [`docs/cloud-run.md`](../../../../docs/cloud-run.md#github-repository-variables).

Do not run or rerun the MCP deployment workflow before this Terraform root has
created the service. `gcloud run services update` can otherwise attempt to
create it with the default Compute Engine service account, which the scoped
GitHub deployer cannot impersonate. Terraform creates the dedicated `mcp-run`
identity and grants the deployer permission to use it.

After the service exists, apply `private-service-routing` to add its serverless
NEG and `<mcp-hostname>` host route. This root does not create a public
Cloudflare route; that route is owned by the separate Cloudflare roots.
