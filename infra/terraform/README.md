# Terraform infrastructure

Infrastructure that lives outside Railway is defined here with Terraform. Today
that is two [Cloudflare R2](https://developers.cloudflare.com/r2/) buckets
(S3-compatible file storage) holding phrase audio. They are kept apart on
purpose: public landing-page audio can never expose a user's private audio.

| Folder | What it creates |
| --- | --- |
| [`cloudflare/r2-private-audio/`](cloudflare/r2-private-audio/README.md) | Private bucket for signed-in users' phrase audio |
| [`cloudflare/r2-public-audio/`](cloudflare/r2-public-audio/README.md) | Public bucket for landing-page audio on `assets.getphrasely.com` |

Each folder is managed on its own, with its own state, provider lock file and
README. Folders are grouped by provider (`cloudflare/`).

## Requirements

Only Docker. Terraform runs in a container, so it does not need to be installed.

## Setup

```sh
cd infra/terraform
cp .env.example .env
```

Fill in `.env` with the Cloudflare account ID, zone ID and an API token. This
token only creates infrastructure; the app never uses it. Each folder's README
lists the token permissions it needs.

## Commands

Run from `infra/terraform/`, always naming the folder with `TF_TARGET`:

```sh
make init   TF_TARGET=cloudflare/r2-private-audio  # download the provider
make check  TF_TARGET=cloudflare/r2-private-audio  # format check and validate
make plan   TF_TARGET=cloudflare/r2-private-audio  # preview changes, save the plan
make apply  TF_TARGET=cloudflare/r2-private-audio  # apply the saved plan
make output TF_TARGET=cloudflare/r2-private-audio  # print outputs
```

`make apply` applies the saved plan without asking again, so read the whole
`make plan` output first. Leaving out `TF_TARGET` stops with an error rather
than guessing a folder.

## State

Terraform state is stored locally in each folder's `terraform.tfstate`, which
Git ignores (as are `.env`, plan files and `.terraform/`). Back these files up:
losing one means Terraform no longer knows about the resources it created.

## Adding a folder

Create it under its provider (for example `cloudflare/<name>/`), add a short
README, and add the path to `TF_TARGETS` in the `Makefile`.
