# Private R2 audio

Private `phrasely-audio` bucket: the cache of generated Shuffle Listen audio.
Only the API reads and writes it, through the R2 S3 API.

```sh
make plan TF_TARGET=cloudflare/r2-private-audio
```

## Resources

- `cloudflare_r2_bucket.phrase_audio` (Standard storage, APAC location hint)

No public `r2.dev` URL, custom domain, CORS or lifecycle policy. **Never enable
public access**, in Terraform or the Cloudflare dashboard.

## Permissions

Terraform token: `Workers R2 Storage > Edit` on the account.

## Runtime credentials

After applying, create a separate R2 API token with Object Read & Write scoped
to this bucket only, and set these on the Railway API service:

| Railway variable | Value |
| --- | --- |
| `R2_ENDPOINT` | `r2_s3_endpoint` output |
| `R2_BUCKET` | `r2_bucket_name` output |
| `R2_ACCESS_KEY_ID` | From the R2 API token |
| `R2_SECRET_ACCESS_KEY` | From the R2 API token |

Never put the runtime keys in Terraform variables, state, outputs or committed
files.
