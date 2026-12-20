# Public landing-page phrase audio

This document describes the production architecture for the landing-page
**Listen** button and phrases sourced from
`frontend/home_shuffle_phrases.json`.

The public bucket's Terraform lives in
[`infra/terraform/cloudflare/r2-public-audio/`](../infra/terraform/cloudflare/r2-public-audio/README.md).
The private `phrasely-audio` bucket in
[`infra/terraform/cloudflare/r2-private-audio/`](../infra/terraform/cloudflare/r2-private-audio/README.md)
must remain private.

## Decision

Use a second R2 bucket dedicated to public, editorial landing-page audio.

| Concern | Private phrase audio | Public landing audio |
| --- | --- | --- |
| Proposed bucket | Existing `phrasely-audio` | New `phrasely-public-audio` |
| Audience | Authenticated application users | Anyone visiting the landing page |
| Delivery | Application-controlled | `assets.livingvocabulary.com` |
| Contents | Generated application phrase audio | Fixed phrases from `home_shuffle_phrases.json` |
| Access | Private S3 API only | Public reads through the custom domain |

Keeping the buckets separate prevents a future configuration change for public
marketing assets from exposing authenticated or user-created content.

## System overview

```text
home_shuffle_phrases.json
          |
          v
offline audio publisher -----> ElevenLabs
          |
          v
phrasely-public-audio (R2)
          |
          v
assets.livingvocabulary.com (Cloudflare cache)
          |
          v
landing-page Listen button
```

Audio generation is an offline publishing operation. A request for the landing
page must never call ElevenLabs or upload an R2 object.

## Delivery plan

Implement this work as three small PRs. Each PR should be reviewed and merged
before starting the dependent PR. Do not combine the infrastructure, publisher,
and browser interaction into one change.

### PR 1 — Public R2 delivery infrastructure

Scope: provision the empty public delivery path without generating audio or
changing the landing page.

- [ ] Implement the dedicated `infra/terraform/cloudflare/r2-public-audio/` Terraform root,
  keeping the existing private-bucket root and its state unchanged.
- [ ] Create the `phrasely-public-audio` R2 bucket.
- [ ] Connect `assets.livingvocabulary.com` as its public custom domain.
- [ ] Explicitly disable the bucket's managed `r2.dev` domain.
- [ ] Add a hostname-scoped Cloudflare Cache Rule with a long edge TTL.
- [ ] Add the required variables and nonsensitive outputs.
- [ ] Validate the selected Cloudflare provider schemas after `terraform init`.
- [ ] Run Terraform formatting and validation.
- [ ] Review the saved Terraform plan and confirm that it contains only the new
  public delivery resources.
- [ ] Apply the reviewed plan only after the PR is approved and the normal
  infrastructure approval is given.
- [ ] Verify the custom domain, public access path, disabled `r2.dev` endpoint,
  and edge-cache behavior with a temporary test object.

PR 1 must not contain ElevenLabs integration, MP3 files, manifest changes, or
frontend controls.

### PR 2 — Manual landing-audio publisher

Scope: add the repeatable content-publishing workflow and populate the manifest,
without exposing a Listen control yet.

- [ ] Add `scripts/publish-landing-audio.sh`.
- [ ] Read and validate every entry in
  `frontend/home_shuffle_phrases.json`.
- [ ] Derive `landing/<content-hash>.mp3` from the phrase and complete synthesis
  identity.
- [ ] Skip an object that already exists in R2.
- [ ] Generate only missing MP3s through ElevenLabs.
- [ ] Upload each new object with `Content-Type: audio/mpeg` and
  `Cache-Control: public, max-age=31536000, immutable`.
- [ ] Write or update each phrase's `audio_path` only after its upload succeeds.
- [ ] Finish with a simple check that every manifest entry references a
  reachable, nonempty audio object of the expected content type.
- [ ] Document the manual invocation and required environment variables without
  committing credentials.
- [ ] Run the publisher manually against the infrastructure from PR 1 and
  inspect the resulting manifest diff before approving the PR.

PR 2 must not add CI orchestration, garbage collection, Terraform changes, or
landing-page playback behavior. Generated MP3 files remain in R2 and are not
committed to Git.

### PR 3 — Landing-page LISTEN / STOP control

Scope: consume the published manifest paths and add the user-facing interaction.

- [ ] Add `AUDIO_PUBLIC_BASE_URL`, with production configured as
  `https://assets.livingvocabulary.com`.
- [ ] Combine the configured base URL with each phrase's `audio_path` without
  placing environment-specific full URLs in the manifest.
- [ ] Add the landing-page **LISTEN** control using the Shuffle page's existing
  visual and interaction conventions.
- [ ] Use one shared audio controller across all landing-page phrase cards.
- [ ] Change the active control to **STOP** while loading or playing.
- [ ] Make **STOP** end playback and reset it to the beginning.
- [ ] Stop the current phrase before another phrase starts.
- [ ] Use `preload="none"` and start playback only after a user action.
- [ ] Handle loading, playing, stopped, ended, and failed states without making
  the phrase card unusable.
- [ ] Verify keyboard focus, accessible naming/state, and mobile behavior.
- [ ] Add focused frontend tests for manifest parsing and playback state changes.
- [ ] Confirm that an unavailable MP3 fails gracefully and does not affect the
  rest of the landing page.

PR 3 must not generate audio, write to R2, or modify the private authenticated
Shuffle audio path.

### Completion

- [ ] All three PRs are reviewed and merged in order.
- [ ] Production Terraform has been applied from the reviewed plan.
- [ ] All landing phrases have verified public audio objects.
- [ ] Production serves audio through `assets.livingvocabulary.com` with an edge
  cache hit on repeat requests.
- [ ] The landing page exposes the same **LISTEN** / **STOP** interaction model
  as Shuffle.

## Terraform ownership

The public audio infrastructure can be managed with Terraform. The proposed
Terraform root should manage:

- A dedicated `cloudflare_r2_bucket` using Standard storage and the APAC
  location hint.
- A `cloudflare_r2_custom_domain` for `assets.livingvocabulary.com`.
- A disabled `cloudflare_r2_managed_domain`, ensuring that the `r2.dev`
  development endpoint is not an alternative public route.
- A zone-level `cloudflare_ruleset` in the
  `http_request_cache_settings` phase, scoped to
  `http.host eq "assets.livingvocabulary.com"`, which makes the audio cacheable and
  defines the edge TTL.
- Outputs for the bucket name, S3 endpoint, and public audio base URL. Secrets
  must not be Terraform outputs.

The existing Cloudflare provider constraint is `~> 5.24`. Before implementation,
run `terraform init` and validate the exact schemas against the selected provider
version. Current Cloudflare references document the relevant resources:

- [R2 custom domain](https://developers.cloudflare.com/api/terraform/resources/r2/subresources/buckets/subresources/domains/subresources/custom/)
- [R2 managed domain](https://developers.cloudflare.com/api/terraform/resources/r2/subresources/buckets/)
- [Cache Rules with `cloudflare_ruleset`](https://developers.cloudflare.com/cache/how-to/cache-rules/terraform-example/)

### What Terraform cannot own by itself

There are two caching layers with different owners:

1. **Cloudflare edge caching** is Terraform configuration. The custom domain and
   Cache Rule determine whether and how long Cloudflare caches an object.
2. **Browser caching** is object metadata. The uploader must attach
   `Cache-Control: public, max-age=31536000, immutable` and
   `Content-Type: audio/mpeg` to each MP3.

Terraform should not manage MP3 objects. Doing so would couple content releases
to infrastructure state and create noisy plans. A publishing job should upload
objects through R2's S3-compatible API using a bucket-scoped credential.

The Cloudflare API token used by Terraform will need permissions for R2 and for
editing zone rules. The R2 S3 upload credential is a separate secret and should
be scoped to Object Read & Write on `phrasely-public-audio` only.

## Object identity and caching

Audio object names should be immutable and content-addressed. The identity hash
should include:

- Spoken phrase text.
- ElevenLabs voice ID.
- ElevenLabs model ID.
- Voice and normalization settings that affect output.
- Output format.

An illustrative key is:

```text
landing/<content-hash>.mp3
```

Do not overwrite an object when its phrase or synthesis configuration changes.
Generate a new hash and therefore a new URL. This permits a one-year immutable
browser TTL without cache purges and makes repeated publication idempotent.

The Cache Rule should apply only to the audio hostname. Because URLs are
immutable, the intended policy is:

- Cache eligible responses at the edge.
- Use a long edge TTL, ideally one year.
- Respect normal byte-range requests needed by media playback.
- Do not include cookies or authorization in the cache key.
- Do not create a general Cache Everything rule for `<frontend-hostname>`.

A custom domain is required to serve R2 objects through Cloudflare Cache. The
managed `r2.dev` endpoint is intended for development and should remain disabled
in production. See [Public buckets](https://developers.cloudflare.com/r2/buckets/public-buckets/)
and [R2 cache configuration](https://developers.cloudflare.com/cache/interaction-cloudflare-products/r2/).

## Phrase manifest

`frontend/home_shuffle_phrases.json` should remain the source connecting landing
copy with its audio asset. Each phrase should gain an `audio_path` containing a
path rather than an environment-specific full URL, for example:

```text
/landing/<content-hash>.mp3
```

The frontend combines it with an `AUDIO_PUBLIC_BASE_URL` value. Production uses
`https://assets.livingvocabulary.com`; local development can use the production assets
or another explicitly configured origin.

An optional `audio_duration_ms` field may be useful for UI or analytics, but it
is not required for playback.

## Publishing workflow

Implement the publisher as `scripts/publish-landing-audio.sh`. It should be a
repository-owned, one-shot script rather than part of any long-running service.
Run it manually for V1.

The script should be safe to rerun: existing content-addressed objects are
skipped, and ElevenLabs is called only for missing objects. It should exit
nonzero on an incomplete generation, upload, or verification so a frontend
deployment cannot silently publish broken audio references.

The script uses this sequence:

1. Read and validate every entry in `home_shuffle_phrases.json`.
2. Calculate the deterministic audio identity for each phrase.
3. Check whether that object already exists in R2.
4. Call ElevenLabs only for missing objects.
5. Upload the MP3 with its content type and immutable cache metadata.
6. Write or update that phrase's `audio_path` in the manifest.
7. Perform one final check that every manifest entry has a reachable audio
   object with a nonzero body and the expected content type.

The script publishes content only. It must not run `terraform apply`, create the
bucket, or alter Cloudflare caching; those remain separate, reviewed
infrastructure operations under `infra/terraform/`.

CI orchestration and garbage collection are explicitly out of scope for V1.
Publishing remains a deliberate manual operation.

### Manual invocation

The PR 1 Terraform outputs configure the publisher's nonsensitive defaults:

```text
R2_S3_ENDPOINT=https://<cloudflare-account-id>.r2.cloudflarestorage.com
R2_BUCKET_NAME=phrasely-public-audio
PUBLIC_AUDIO_BASE_URL="https://assets.livingvocabulary.com"
```

Create an R2 credential scoped to Object Read & Write on
`phrasely-public-audio` only, then copy the dedicated, committed example to its
ignored runtime path:

```sh
cp .env.landing-audio.example .env.landing-audio
```

Replace the placeholders in `.env.landing-audio`, then run:

```sh
task publish-landing-audio
git diff -- frontend/home_shuffle_phrases.json
```

To load a differently named file for a one-off environment:

```sh
LANDING_AUDIO_ENV_FILE=/path/to/publisher.env task publish-landing-audio
```

The Task command builds a disposable Alpine-based publisher container with the
AWS CLI, Bash, curl, coreutils, and jq. Compose mounts the repository at
`/workspace`, so the verified manifest update is written back to the working
tree. Compose loads the selected env file at runtime and passes only the
explicitly listed publisher variables into the container; the env file itself
is not included in the image or mounted into the container. The `PUBLIC_`
credential names deliberately keep this token separate from the private
application-audio bucket credential. No dependencies need to be installed on
the host. The service has no dependency on the application or database
containers and exits after one run.

The synthesis defaults match the authenticated phrase-audio service:
`mp3_44100_128`, stability `0.5`, similarity boost `0.75`, style `0`, and
speaker boost enabled. They can be overridden with
`ELEVENLABS_OUTPUT_FORMAT`, `ELEVENLABS_STABILITY`,
`ELEVENLABS_SIMILARITY_BOOST`, `ELEVENLABS_STYLE`, and
`ELEVENLABS_USE_SPEAKER_BOOST`. Speech speed is controlled with
`ELEVENLABS_SPEED`: `1.0` is normal, values down to `0.7` are slower, and values
up to `1.2` are faster. Start with `0.85` for slower learning audio. Any
override becomes part of the content hash.
The three nonsensitive R2/public values above can likewise be overridden using
the displayed variable names.

The script validates the whole manifest before doing remote work. For each
entry it derives an immutable key from the phrase and complete synthesis
identity, validates and skips an existing R2 object, or generates and uploads a
missing object with the required metadata. It stages manifest changes in a
temporary file and replaces the checked-in manifest only after every public URL
has returned a nonempty `audio/mpeg` response. A failed run exits nonzero and
leaves the checked-in manifest unchanged; successfully uploaded immutable
objects are safely reused by the next run.

Secrets for this workflow are:

- `ELEVENLABS_API_KEY`
- The selected ElevenLabs voice and model configuration
- An R2 Access Key ID and Secret Access Key scoped to the public audio bucket

No ElevenLabs or R2 write credential may be sent to the browser.

## Landing-page playback

The landing page should use one shared audio controller for all phrase cards.
Each button supplies its phrase's public URL to that controller.

Expected behavior:

- The initial label is **LISTEN**, matching the Shuffle page.
- The active button changes to **STOP** while loading or playing, matching the
  Shuffle page; stopping returns playback to the beginning rather than pausing
  it for later resumption.
- Starting another phrase stops the previous phrase.
- The controller exposes loading, playing, stopped, ended, and failed states.
- A failed audio request leaves the phrase card usable and offers a retry.
- Playback starts only in response to a user action, avoiding autoplay rules.
- Audio uses `preload="none"`; loading every landing MP3 on page load is not
  acceptable.
- Buttons have visible keyboard focus and an accessible state/name.

Do not configure CORS for V1. A normal cross-origin `<audio>` element supports
the required `play()`, `pause()`, and `currentTime` behavior without exposing
the response body to JavaScript. Add a narrow R2 CORS policy later only if a
real requirement such as Web Audio processing or cross-origin response access
appears.

## Verification and operations

The implementation is ready to release when:

- Terraform proves the private bucket is unchanged and plans the new public
  bucket, custom domain, disabled managed domain, and cache rule.
- Every manifest entry has a deterministic audio path.
- Every referenced public object passes an automated availability check.
- Responses have the expected `Content-Type` and `Cache-Control` headers.
- A second request demonstrates an edge cache hit after the first request has
  populated the cache.
- Desktop and mobile browsers play, stop, switch phrases, and recover from an
  unavailable object correctly.
- Keyboard and screen-reader behavior of the Listen button is verified.

Analytics, if desired, should distinguish a Listen click, successful playback
start, completion, and failure. These events are useful for understanding the
feature but are not prerequisites for the first release.
