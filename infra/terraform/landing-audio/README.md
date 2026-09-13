# Public landing-audio Terraform

This independent Terraform root provisions the public R2 delivery
infrastructure used by landing-page phrase audio. It deliberately has separate
state from the existing private `../cloudflare/` root.

The end-to-end product, publishing, manifest, and playback design lives in
[`docs/landing-page-audio.md`](../../../docs/landing-page-audio.md).

## Usage

Run commands from `infra/terraform/` so the shared Docker workflow and `.env`
file are used:

```sh
make init TF_TARGET=landing-audio
make check TF_TARGET=landing-audio
make plan TF_TARGET=landing-audio
make apply TF_TARGET=landing-audio
make output TF_TARGET=landing-audio
```

Add `TF_VAR_cloudflare_zone_id` to `.env`. The account ID and API token are
shared with the private root; bucket name, hostname, and edge TTL have safe
defaults. Alternatively, copy `terraform.tfvars.example` to an ignored
`terraform.tfvars` inside this directory and replace its placeholders.

`make plan` saves `landing-audio/landing-audio.tfplan`. Review that saved plan
and confirm it contains only the four resources documented below before the
normal infrastructure approval and apply. Never apply an unreviewed plan.

## Scope

Terraform should manage:

- A dedicated `cloudflare_r2_bucket`, named by default
  `phrasely-public-audio`, using Standard storage and the APAC location hint.
- A `cloudflare_r2_custom_domain` for
  `assets.getphrasely.com`.
- A disabled `cloudflare_r2_managed_domain`, ensuring that the `r2.dev`
  development endpoint is not an alternative public route.
- A zone-level `cloudflare_ruleset` in the
  `http_request_cache_settings` phase, scoped to
  `http.host eq "assets.getphrasely.com"`.
- Variables for the Cloudflare account, API token, zone, bucket name, public
  hostname, and cache settings.
- Outputs for the bucket name, R2 S3 endpoint, and public asset base URL.

Terraform must not manage:

- MP3 objects or their object metadata.
- ElevenLabs generation.
- The publishing script or frontend phrase manifest.
- R2 S3 Access Key IDs or Secret Access Keys.
- Frontend Listen-button behavior.

## Cache configuration

Cloudflare edge caching can be managed by Terraform. The custom domain routes
public requests through Cloudflare, and the Cache Rule should make responses on
the public-assets hostname cache eligible with a long edge TTL. The rule must
be limited to `assets.getphrasely.com`; it must not create a general Cache
Everything policy for `getphrasely.com`.

Browser cache headers are object metadata rather than Terraform configuration.
The separate publisher must upload immutable objects with:

```text
Content-Type: audio/mpeg
Cache-Control: public, max-age=31536000, immutable
```

Relevant provider resources:

- [R2 bucket](https://developers.cloudflare.com/api/terraform/resources/r2/subresources/buckets/)
- [R2 custom domain](https://developers.cloudflare.com/api/terraform/resources/r2/subresources/buckets/subresources/domains/subresources/custom/)
- [Terraform Cache Rules](https://developers.cloudflare.com/cache/how-to/cache-rules/terraform-example/)

CORS is deliberately absent from V1. Normal `<audio>` playback does not require
JavaScript to read the cross-origin response. Add a narrow
`cloudflare_r2_bucket_cors` resource only when a concrete browser requirement
needs it.

## Provider and permissions

Like the existing Cloudflare root, this one constrains
`cloudflare/cloudflare` to `~> 5.24`. The committed provider lock file records
the exact version selected by `terraform init`.

The Terraform API token needs `Workers R2 Storage > Edit` on the account and
`Cache Settings > Edit` on the `getphrasely.com` zone (`Cache Rules > Edit` in
Cloudflare's API documentation). This token is distinct from the R2 S3
credential used by the publisher. Do not place the publisher credential in
Terraform variables, state, or outputs.

## Outputs

| Output | Purpose |
| --- | --- |
| Public bucket name | Configures the external publishing script |
| R2 S3 endpoint | Configures the external publishing script |
| Public asset base URL | Configures the frontend environment |

Secrets must never be emitted as outputs.

## Apply verification

After a reviewed apply, verify that:

- The existing private `phrasely-audio` bucket is unchanged.
- The new public bucket exists with the intended storage settings.
- `assets.getphrasely.com` is active and serves only the new bucket.
- The `r2.dev` managed domain is disabled.
- The Cache Rule matches only the public-assets hostname.
- A test object receives an edge cache hit on a repeat request.
