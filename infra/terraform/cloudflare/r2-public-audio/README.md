# Public R2 audio

Creates the public `phrasely-public-audio` bucket, served on
`assets.getphrasely.com` through the Cloudflare cache. It holds audio for the
fixed example phrases on the landing page, never user data. The full design is
in [`docs/landing-page-audio.md`](../../../../docs/landing-page-audio.md).

```sh
make plan TF_TARGET=cloudflare/r2-public-audio
```

## What it creates

- `cloudflare_r2_bucket.landing_audio`: Standard storage, APAC location hint
- `cloudflare_r2_custom_domain.landing_audio`: serves the bucket on
  `assets.getphrasely.com`
- `cloudflare_r2_managed_domain.landing_audio`: keeps the default `r2.dev` URL
  **disabled**, so the custom domain is the only public way in
- `cloudflare_ruleset.landing_audio_cache`: caches files at the edge for a long
  time on `assets.getphrasely.com` and explicitly bypasses cache for
  `mcp.getphrasely.com` and the frontend `/authorize` endpoint

No CORS: a plain `<audio>` element does not need it.

## Configuration

Needs `TF_VAR_cloudflare_zone_id` (the `getphrasely.com` zone) in `.env`.
Bucket name, hostname and cache time have defaults in `variables.tf`.

The Terraform API token needs `Workers R2 Storage > Edit` on the account and
`Cache Settings > Edit` on the `getphrasely.com` zone.

## Not managed here

The MP3 files are uploaded by `scripts/publish-landing-audio.sh`, using its own
R2 token for this bucket only. That script also sets each file's headers:

```text
Content-Type: audio/mpeg
Cache-Control: public, max-age=31536000, immutable
```

## Outputs

| Output | Used by |
| --- | --- |
| `r2_bucket_name` | Upload script |
| `r2_s3_endpoint` | Upload script |
| `public_audio_base_url` | Frontend `AUDIO_PUBLIC_BASE_URL` |
