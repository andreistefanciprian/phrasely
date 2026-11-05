#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${ENV_FILE:-$SCRIPT_DIR/.env}"

if ! command -v gcloud >/dev/null 2>&1; then
  echo "gcloud is not installed. See: https://cloud.google.com/sdk/docs/install"
  exit 1
fi

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Missing $ENV_FILE"
  echo "Run: cp $SCRIPT_DIR/env.example $ENV_FILE"
  exit 1
fi

# shellcheck disable=SC1090
source "$ENV_FILE"

required_values=(
  GCP_PROJECT_ID
  GCP_REGION
  GCP_TERRAFORM_STATE_BUCKET
)

for name in "${required_values[@]}"; do
  if [[ -z "${!name:-}" ]]; then
    echo "Missing $name in $ENV_FILE"
    exit 1
  fi
done

GCP_ACCOUNT="$(gcloud auth list --filter=status:ACTIVE --format='value(account)' | head -n1)"
if [[ -z "$GCP_ACCOUNT" ]]; then
  echo "No active Google Cloud account. Run: gcloud auth login"
  exit 1
fi

echo "Google Cloud setup"
echo "  Account:      $GCP_ACCOUNT"
echo "  Project:      $GCP_PROJECT_ID"
echo "  Region:       $GCP_REGION"
echo "  State bucket: gs://$GCP_TERRAFORM_STATE_BUCKET"
echo
read -r -p "Continue? [y/N] " reply
[[ "$reply" =~ ^[Yy]$ ]] || exit 0

# The project and its billing association must already exist.
if ! gcloud projects describe "$GCP_PROJECT_ID" >/dev/null 2>&1; then
  echo "Cannot access project ID: $GCP_PROJECT_ID"
  echo "Use the PROJECT_ID value, not the project display name."
  echo
  gcloud projects list --format='table(projectId,name,projectNumber)'
  exit 1
fi

# Configure the local gcloud defaults.
gcloud config set project "$GCP_PROJECT_ID"
gcloud config set compute/region "$GCP_REGION"

# Enable only the APIs Terraform needs to start managing the project.
gcloud services enable \
  cloudbilling.googleapis.com \
  cloudresourcemanager.googleapis.com \
  serviceusage.googleapis.com \
  storage.googleapis.com \
  --project="$GCP_PROJECT_ID"

# Create the remote Terraform state bucket.
if ! gcloud storage buckets describe "gs://$GCP_TERRAFORM_STATE_BUCKET" >/dev/null 2>&1; then
  gcloud storage buckets create "gs://$GCP_TERRAFORM_STATE_BUCKET" \
    --project="$GCP_PROJECT_ID" \
    --location="$GCP_REGION" \
    --uniform-bucket-level-access \
    --public-access-prevention \
    --soft-delete-duration=30d
fi

gcloud storage buckets update "gs://$GCP_TERRAFORM_STATE_BUCKET" \
  --uniform-bucket-level-access \
  --public-access-prevention \
  --soft-delete-duration=30d \
  --versioning

echo
echo "Google Cloud setup complete."
echo "Terraform state bucket: $GCP_TERRAFORM_STATE_BUCKET"
