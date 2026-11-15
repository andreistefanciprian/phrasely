# Private network foundation

Creates the shared VPC, application and proxy-only subnets, private Cloud DNS
zone, and Private Service Access connection used later by Cloud SQL. It has no
dependency on Cloud Run, PostgreSQL, or another Terraform state, so apply this
root before the application services.

Cloudflare remains authoritative for the public `getphrasely.com` zone. Google
Cloud DNS hosts only the VPC-visible `internal.getphrasely.com` private zone.
Service-specific DNS records are owned by downstream routing roots.

## Configure and apply

From `infra/terraform/google`:

```sh
cp private-networking/backend.hcl.example private-networking/backend.hcl
cp private-networking/terraform.tfvars.example private-networking/terraform.tfvars
```

Review the CIDR ranges and existing VPCs before applying. The automatically
allocated private-services range must not overlap any existing or planned VPC
range. From `infra/terraform`:

```sh
make init  TF_TARGET=google/private-networking
make check TF_TARGET=google/private-networking
make plan  TF_TARGET=google/private-networking
make apply TF_TARGET=google/private-networking
make output TF_TARGET=google/private-networking
```
