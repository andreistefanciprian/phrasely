# Artifact Registry and GitHub Actions authentication

This Terraform root creates a private Docker repository, a Workload Identity
Pool and GitHub OIDC provider, and a repository-level
`roles/artifactregistry.writer` grant for Phrasely's federated GitHub identity.

Authentication uses direct Workload Identity Federation. It creates no service
account and no long-lived JSON key. Trust is limited to the immutable GitHub
repository and owner IDs and to workflows running on `main`.

## Configure

From `infra/terraform/google`:

```sh
cp artifact-registry/backend.hcl.example artifact-registry/backend.hcl
cp artifact-registry/terraform.tfvars.example artifact-registry/terraform.tfvars
```

Set the state bucket, Google Cloud project ID, and region in those local files.
Both files are ignored by Git.

## Deploy

From `infra/terraform`:

```sh
make init  TF_TARGET=google/artifact-registry
make check TF_TARGET=google/artifact-registry
make plan  TF_TARGET=google/artifact-registry
make apply TF_TARGET=google/artifact-registry
make output TF_TARGET=google/artifact-registry
```

Review the saved plan before applying it.

## Use from GitHub Actions

The job must grant GitHub permission to mint an OIDC token. Authenticate after
checking out the repository, then configure Docker:

```yaml
permissions:
  contents: read
  id-token: write

steps:
  - uses: actions/checkout@v7
  - uses: google-github-actions/auth@v3
    with:
      project_id: YOUR_PROJECT_ID
      workload_identity_provider: YOUR_WORKLOAD_IDENTITY_PROVIDER_OUTPUT
  - uses: google-github-actions/setup-gcloud@v3
  - run: gcloud auth configure-docker australia-southeast1-docker.pkg.dev --quiet
  - run: |
      docker build -t australia-southeast1-docker.pkg.dev/YOUR_PROJECT_ID/phrasely/IMAGE:TAG .
      docker push australia-southeast1-docker.pkg.dev/YOUR_PROJECT_ID/phrasely/IMAGE:TAG
```

Use the `workload_identity_provider`, `docker_registry`, and `repository_url`
Terraform outputs for the corresponding placeholders. The provider only accepts
tokens from `refs/heads/main`; change `github_ref` deliberately if releases are
published from another ref.
