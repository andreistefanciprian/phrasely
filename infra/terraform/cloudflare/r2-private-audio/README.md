# Private R2 audio

Creates the private `phrasely-audio` bucket. When a signed-in user presses
Listen on the Shuffle page, the API generates the phrase audio once (ElevenLabs)
and caches it here. Only the API can read or write it.

```sh
make plan TF_TARGET=cloudflare/r2-private-audio
```

## What it creates

- `cloudflare_r2_bucket.phrase_audio`: Standard storage, APAC location hint

Nothing else: no public URL, custom domain, CORS or lifecycle rules. **Never
make this bucket public**, in Terraform or the Cloudflare dashboard.

## Permissions

The Terraform API token needs `Workers R2 Storage > Edit` on the account.

## Connecting the API

After applying, create a separate R2 API token with Object Read & Write on this
bucket only, and configure these API environment variables through the Cloud
Run API Terraform root:

| API variable | Value |
| --- | --- |
| `R2_ENDPOINT` | `r2_s3_endpoint` output |
| `R2_BUCKET` | `r2_bucket_name` output |
| `R2_ACCESS_KEY_ID` | From the R2 API token |
| `R2_SECRET_ACCESS_KEY` | From the R2 API token |

Never put these keys in Terraform variables, state, outputs or committed files.
