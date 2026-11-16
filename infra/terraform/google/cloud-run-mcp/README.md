# MCP on Cloud Run

Creates the internal-only `mcp` Cloud Run service and its dedicated runtime
identity. Railway continues to receive production MCP traffic until the
Cloudflare Tunnel cutover in PR 5.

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

After the service exists, apply `private-service-routing` to add its serverless
NEG and `mcp.getphrasely.com` host route. This root does not create a public
Cloudflare route; PR 5 connects that route through Cloudflare Tunnel.
