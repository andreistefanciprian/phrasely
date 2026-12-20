# Google Cloud Foundation

This directory manages the Google Cloud folders and projects used by Living Vocabulary.

It currently does four things:

- Creates the `Production` folder under the existing Google Cloud organization
- Adds the existing Phrasely Production project to Terraform state
- Moves that project into the `Production` folder
- Protects managed folders and projects from accidental deletion

Folders and projects are configured separately. You can add a folder without
creating a project. When you need another project, you can add it and choose
which folder it belongs to.

This directory does not create Cloud Run, Cloud SQL, Artifact Registry,
networking, application secrets, a Terraform service account, or Workload
Identity Federation. We will add those resources separately.

## Before you start

Complete the authentication, tools, and setup steps in the
[Google Cloud Terraform README](../README.md).

You must already have:

- A Google Cloud organization
- The Phrasely Production project
- An existing, active billing account linked to the production project
- The Terraform state bucket created by `setup.sh`

## Configure the foundation

From `infra/terraform/google`:

```sh
cp foundation/backend.hcl.example foundation/backend.hcl
cp foundation/terraform.tfvars.example foundation/terraform.tfvars
```

Edit both files and add the organization, project, billing account, and state
bucket values. Use the project ID, not the project name or project number.

Git ignores `backend.hcl`, `terraform.tfvars`, and saved plan files. Keep your
real Google Cloud values in these local files and do not commit them.

## Build the foundation

Run Terraform from `infra/terraform`:

```sh
make init TF_TARGET=google/foundation
make check TF_TARGET=google/foundation
make plan TF_TARGET=google/foundation
```

Check the plan before you apply it. The first plan should:

- Create the `Production` folder
- Import the existing production project
- Move the project into the new folder

The plan must not replace or delete the production project.

Apply the saved plan:

```sh
make apply TF_TARGET=google/foundation
```

Terraform stores its state in the Google Cloud Storage bucket configured in
`backend.hcl`. The state is not stored in GitHub.

If `apply` fails, or someone changes the folders or projects in Google Cloud,
run `make plan` again. Review and apply the new plan. Do not reuse the old plan.

## Add another environment later

Add the new folder to `folders` in `terraform.tfvars`. Add an entry to `projects`
only when you need a real Google Cloud project. This lets us add development,
non-production, or shared folders later without creating unused projects now.

## Deletion protection

Terraform protects these folders and projects from accidental deletion. A
destroy command will fail while deletion protection is enabled. To delete them,
you must first remove the protection from the Terraform configuration and apply
that change.
