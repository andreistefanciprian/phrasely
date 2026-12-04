TF_TARGETS := cloudflare/r2-private-audio cloudflare/r2-public-audio cloudflare/tunnel cloudflare/public-routing google/foundation google/artifact-registry google/secrets google/cloud-run-deployment google/cloud-run-frontend google/cloud-run-api google/cloud-run-mcp google/cloud-run-phrase-digest google/cloudflared-connector google/private-networking google/private-service-routing google/cloud-sql
TF_PLAN_FILE ?= $(notdir $(TF_TARGET)).tfplan
TF := TF_TARGET=$(TF_TARGET) docker compose run --rm terraform
TF_INIT_ARGS :=

ifneq ($(filter $(TF_TARGET),cloudflare/tunnel cloudflare/public-routing google/foundation google/artifact-registry google/secrets google/cloud-run-deployment google/cloud-run-frontend google/cloud-run-api google/cloud-run-mcp google/cloud-run-phrase-digest google/cloudflared-connector google/private-networking google/private-service-routing google/cloud-sql),)
TF_INIT_ARGS := -backend-config=backend.hcl
endif

ifeq ($(filter $(TF_TARGET),$(TF_TARGETS)),)
$(error Set TF_TARGET to one of: $(TF_TARGETS))
endif

.PHONY: init fmt validate check plan apply auto-apply output

init:
	$(TF) init $(TF_INIT_ARGS)

fmt:
	$(TF) fmt -check

validate:
	$(TF) validate

check: fmt validate

plan: init
	$(TF) plan -out=$(TF_PLAN_FILE)

apply:
	$(TF) apply $(TF_PLAN_FILE)

auto-apply: plan
	$(TF) apply $(TF_PLAN_FILE)

output:
	$(TF) output
