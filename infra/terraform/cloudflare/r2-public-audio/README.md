# Public R2 audio

Public `phrasely-public-audio` bucket for landing-page phrase audio, served on
`assets.getphrasely.com` through the Cloudflare cache. It holds editorial
content only, never user data. The full design is in
[`docs/landing-page-audio.md`](../../../../docs/landing-page-audio.md).

```sh
make plan TF_TARGET=cloudflare/r2-public-audio
```

## Resources

- `cloudflare_r2_bucket.landing_audio` (Standard storage, APAC location hint)
- `cloudflare_r2_custom_domain.landing_audio`: the public hostname
- `cloudflare_r2_managed_domain.landing_audio`: `r2.dev` **disabled**, so the
  custom domain is the only public route
- `cloudflare_ruleset.landing_audio_cache`: long edge TTL, scoped to the public
  hostname only (never a site-wide Cache Everything rule)

No CORS: plain `<audio>` playback does not need it.

## Configuration

Add `TF_VAR_cloudflare_zone_id` to `.env`. Bucket name, hostname and edge TTL
have defaults (see `variables.tf`, or copy `terraform.tfvars.example`).

Terraform token: `Workers R2 Storage > Edit` on the account and
`Cache Settings > Edit` on the `getphrasely.com` zone.

## Not managed here

The MP3s are uploaded by `scripts/publish-landing-audio.sh` with its own R2 token
scoped to this bucket. That script sets the browser cache headers on each object:

```text
Content-Type: audio/mpeg
Cache-Control: public, max-age=31536000, immutable
```

## Outputs

| Output | Used by |
| --- | --- |
| `r2_bucket_name` | Publisher script |
| `r2_s3_endpoint` | Publisher script |
| `public_audio_base_url` | Frontend `AUDIO_PUBLIC_BASE_URL` |
