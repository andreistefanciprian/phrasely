# Cloud SQL for PostgreSQL

Creates Phrasely's private Cloud SQL PostgreSQL 18 instance and application
database. The default is a zonal Cloud SQL Enterprise `db-g1-small` instance:
an intentionally small starting point for the current two-person workload.
Automatic disk growth makes storage expansion automatic, and the machine tier
can be increased later through a reviewed Terraform plan.

The instance has no public IPv4 address. It reuses the VPC and Private Service
Access connection created by `google/private-networking`; this root does not
create another network or peering range. Cloud Run clients that connect to it,
including the API and Phrase Digest Job, attach to the application network and
subnet with `PRIVATE_RANGES_ONLY` Direct VPC egress.

Terraform does not create a database user, password, connection URL, or Secret
Manager version. This keeps credentials out of Terraform configuration, plans,
and state. Follow
[`docs/cloud-sql-recovery.md`](../../../../docs/cloud-sql-recovery.md) for the
credential boundary, backup, restore, and rollback operations outside Terraform.

## Configure and apply

Apply `google/private-networking` first. Then, from `infra/terraform/google`:

```sh
cp cloud-sql/backend.hcl.example cloud-sql/backend.hcl
cp cloud-sql/terraform.tfvars.example cloud-sql/terraform.tfvars
```

Set the state bucket and project. From `infra/terraform`:

```sh
make init  TF_TARGET=google/cloud-sql
make check TF_TARGET=google/cloud-sql
make plan  TF_TARGET=google/cloud-sql
```

Review the saved plan and the estimated monthly cost before applying it. The
plan must show PostgreSQL 18, Enterprise edition, private IP only, backups,
point-in-time recovery, and deletion protection. Apply only after approval:

```sh
make apply  TF_TARGET=google/cloud-sql
make output TF_TARGET=google/cloud-sql
```

## Scaling

Storage starts at 10 GiB and grows automatically. Cloud SQL cannot shrink an
expanded disk. To add CPU or memory, change `tier`, review the plan, and apply
during a quiet period because changing machine type restarts the instance.
Change `availability_type` to `REGIONAL` only when the additional availability
justifies approximately doubling the instance compute cost.

## Protection boundary

Both Terraform deletion protection and Cloud SQL API deletion protection are
enabled. Disabling either requires an explicit variable change and reviewed
plan. Do not destroy this root as part of an application rollback.
