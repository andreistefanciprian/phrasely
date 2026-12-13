#!/usr/bin/env bash

# Publishes the editorial phrases in home_shuffle_phrases.json as immutable,
# public MP3 objects. The script is deliberately one-shot and idempotent:
# existing content-addressed objects are reused, while missing objects are
# synthesized, uploaded, and verified before the manifest is changed.

set -euo pipefail

# Synthesis settings are explicit because every value that can change the audio
# must also change its object key. Defaults match the authenticated audio path.
readonly SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
readonly REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
readonly MANIFEST="${LANDING_AUDIO_MANIFEST:-$REPO_ROOT/frontend/home_shuffle_phrases.json}"
readonly ELEVENLABS_API_BASE_URL="${ELEVENLABS_API_BASE_URL:-https://api.elevenlabs.io}"
readonly ELEVENLABS_OUTPUT_FORMAT="${ELEVENLABS_OUTPUT_FORMAT:-mp3_44100_128}"
readonly ELEVENLABS_STABILITY="${ELEVENLABS_STABILITY:-0.5}"
readonly ELEVENLABS_SIMILARITY_BOOST="${ELEVENLABS_SIMILARITY_BOOST:-0.75}"
readonly ELEVENLABS_STYLE="${ELEVENLABS_STYLE:-0}"
readonly ELEVENLABS_USE_SPEAKER_BOOST="${ELEVENLABS_USE_SPEAKER_BOOST:-true}"
readonly ELEVENLABS_SPEED="${ELEVENLABS_SPEED:-1.0}"
readonly R2_S3_ENDPOINT="${R2_S3_ENDPOINT:-https://59ca0a9690b257b1cf11c6537737c3f8.r2.cloudflarestorage.com}"
readonly R2_BUCKET_NAME="${R2_BUCKET_NAME:-phrasely-public-audio}"
readonly PUBLIC_AUDIO_BASE_URL="${PUBLIC_AUDIO_BASE_URL:-https://assets.livingvocabulary.com}"
readonly CACHE_CONTROL="public, max-age=31536000, immutable"

# EXIT traps run after main returns, so cleanup state must live at script scope
# rather than in a function-local variable.
PUBLISH_TEMP_DIR=""

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

require_command() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

require_env() {
  [[ -n "${!1:-}" ]] || die "$1 is required"
}

cleanup() {
  if [[ -n "$PUBLISH_TEMP_DIR" ]]; then
    rm -rf -- "$PUBLISH_TEMP_DIR"
  fi
}

# Present the R2 S3-compatible API as a small AWS CLI wrapper. Disabling EC2
# metadata lookup prevents the CLI from trying unrelated credential sources.
r2() {
  AWS_ACCESS_KEY_ID="$PUBLIC_R2_ACCESS_KEY_ID" \
    AWS_SECRET_ACCESS_KEY="$PUBLIC_R2_SECRET_ACCESS_KEY" \
    AWS_EC2_METADATA_DISABLED=true \
    aws --endpoint-url "$R2_S3_ENDPOINT" --region auto s3api "$@"
}

# Reject malformed or duplicate editorial entries before any paid synthesis or
# remote writes occur. Existing audio paths must already follow our immutable
# content-addressed naming scheme.
validate_manifest() {
  jq -e '
    type == "array" and length > 0 and
    all(.[];
      type == "object" and
      (.keyword | type == "string" and length > 0) and
      (.highlight | type == "string" and length > 0) and
      (.definition | type == "string" and length > 0) and
      (.phrase | type == "string" and length > 0) and
      (.weight | type == "number" and . > 0) and
      ((has("audio_path") | not) or (.audio_path | type == "string" and test("^/landing/[0-9a-f]{64}\\.mp3$")))
    ) and
    ([.[].phrase] | length == (unique | length))
  ' "$1" >/dev/null || die "manifest must be a nonempty array of valid entries with unique phrases: $1"
}

# Voice setting values are passed to jq as JSON numbers/booleans later, so
# validate their syntax and supported range up front.
validate_settings() {
  jq -en \
    --arg stability "$ELEVENLABS_STABILITY" \
    --arg similarity "$ELEVENLABS_SIMILARITY_BOOST" \
    --arg style "$ELEVENLABS_STYLE" \
    --arg speed "$ELEVENLABS_SPEED" \
    --arg speaker_boost "$ELEVENLABS_USE_SPEAKER_BOOST" '
      [$stability, $similarity, $style] | all(.[]; test("^(0(\\.[0-9]+)?|1(\\.0+)?)$")) and
      ($speed | test("^[0-9]+(\\.[0-9]+)?$") and (tonumber >= 0.7 and tonumber <= 1.2)) and
      ($speaker_boost == "true" or $speaker_boost == "false")
    ' >/dev/null || die "voice settings must be numbers from 0 to 1, speed must be from 0.7 to 1.2, and speaker boost must be true or false"
  [[ "$ELEVENLABS_OUTPUT_FORMAT" == mp3_* ]] || die "ELEVENLABS_OUTPUT_FORMAT must be an MP3 format"
}

# Serialize the complete synthesis identity with sorted JSON keys. Increment
# `version` if the identity schema or generation semantics ever change.
identity_for() {
  local phrase="$1"
  jq -cnS \
    --arg text "$phrase" \
    --arg voice_id "$ELEVENLABS_VOICE_ID" \
    --arg model_id "$ELEVENLABS_MODEL_ID" \
    --arg output_format "$ELEVENLABS_OUTPUT_FORMAT" \
    --argjson stability "$ELEVENLABS_STABILITY" \
    --argjson similarity_boost "$ELEVENLABS_SIMILARITY_BOOST" \
    --argjson style "$ELEVENLABS_STYLE" \
    --argjson use_speaker_boost "$ELEVENLABS_USE_SPEAKER_BOOST" \
    --argjson speed "$ELEVENLABS_SPEED" \
    '{version: 1, text: $text, voice_id: $voice_id, model_id: $model_id, output_format: $output_format, settings: {stability: $stability, similarity_boost: $similarity_boost, style: $style, use_speaker_boost: $use_speaker_boost, speed: $speed}}'
}

# Hash the canonical identity rather than phrase text alone. A voice, model,
# setting, or output-format change therefore creates a new immutable URL.
hash_identity() {
  printf '%s' "$1" | sha256sum | awk '{print $1}'
}

# Return 0 when the object exists, 1 only for a genuine miss, and 2 for storage
# or authorization failures. This distinction prevents an R2 outage or bad
# credential from triggering unnecessary ElevenLabs generation.
read_object_metadata() {
  local key="$1" output_file="$2" error_file="$3"
  if r2 head-object --bucket "$R2_BUCKET_NAME" --key "$key" --output json >"$output_file" 2>"$error_file"; then
    return 0
  fi
  if grep -Eq '(Not Found|404|NoSuchKey)' "$error_file"; then
    return 1
  fi
  cat "$error_file" >&2
  return 2
}

# Reusing an object is safe only when it is nonempty and carries the metadata
# required for browser playback and one-year immutable caching.
validate_existing_object() {
  local metadata="$1"
  jq -e --arg cache_control "$CACHE_CONTROL" '
    .ContentLength > 0 and
    ((.ContentType // "" | ascii_downcase) == "audio/mpeg") and
    (.CacheControl // "") == $cache_control
  ' <<<"$metadata" >/dev/null
}

# Ask ElevenLabs for the exact identity described above and validate the body
# before it is eligible for upload. Error responses are kept in the temp area.
synthesize() {
  local phrase="$1" destination="$2" headers="$3" request_body
  request_body="$(jq -cn \
    --arg text "$phrase" \
    --arg model_id "$ELEVENLABS_MODEL_ID" \
    --argjson stability "$ELEVENLABS_STABILITY" \
    --argjson similarity_boost "$ELEVENLABS_SIMILARITY_BOOST" \
    --argjson style "$ELEVENLABS_STYLE" \
    --argjson use_speaker_boost "$ELEVENLABS_USE_SPEAKER_BOOST" \
    --argjson speed "$ELEVENLABS_SPEED" \
    '{text: $text, model_id: $model_id, voice_settings: {stability: $stability, similarity_boost: $similarity_boost, style: $style, use_speaker_boost: $use_speaker_boost, speed: $speed}}')"

  curl --fail --silent --show-error \
    --connect-timeout 10 --max-time 120 \
    --output "$destination" --dump-header "$headers" \
    --request POST \
    --header 'Accept: audio/mpeg' \
    --header 'Content-Type: application/json' \
    --header "xi-api-key: $ELEVENLABS_API_KEY" \
    --data "$request_body" \
    "$ELEVENLABS_API_BASE_URL/v1/text-to-speech/$ELEVENLABS_VOICE_ID?output_format=$ELEVENLABS_OUTPUT_FORMAT"

  [[ -s "$destination" ]] || die "ElevenLabs returned an empty response"
  awk 'BEGIN { IGNORECASE=1 } /^content-type:[[:space:]]*audio\/mpeg([;[:space:]]|\r?$)/ { found=1 } END { exit !found }' "$headers" ||
    die "ElevenLabs returned an unexpected content type"
}

# Object keys are never overwritten with a different identity because the key
# itself is derived from every synthesis input.
upload() {
  r2 put-object \
    --bucket "$R2_BUCKET_NAME" \
    --key "$1" \
    --body "$2" \
    --content-type 'audio/mpeg' \
    --cache-control "$CACHE_CONTROL" \
    --no-cli-pager >/dev/null
}

# Verify through the public custom domain, not merely through the authenticated
# S3 API. Downloading the bounded response proves the object is reachable and
# nonempty even when a HEAD response would omit a useful body length.
verify_public_object() {
  local path="$1" body="$2" headers="$3" url
  url="${PUBLIC_AUDIO_BASE_URL%/}$path"
  curl --fail --silent --show-error --location \
    --connect-timeout 10 --max-time 60 --max-filesize 10485760 \
    --output "$body" --dump-header "$headers" "$url"
  [[ -s "$body" ]] || die "public object is empty: $url"
  awk 'BEGIN { IGNORECASE=1 } /^content-type:[[:space:]]*audio\/mpeg([;[:space:]]|\r?$)/ { found=1 } END { exit !found }' "$headers" ||
    die "public object has an unexpected content type: $url"
}

main() {
  # Fail fast before inspecting R2 or making a billable ElevenLabs request.
  local command_name
  for command_name in aws awk curl grep jq mktemp sha256sum; do
    require_command "$command_name"
  done
  for env_name in ELEVENLABS_API_KEY ELEVENLABS_VOICE_ID ELEVENLABS_MODEL_ID PUBLIC_R2_ACCESS_KEY_ID PUBLIC_R2_SECRET_ACCESS_KEY; do
    require_env "$env_name"
  done
  [[ -f "$MANIFEST" ]] || die "manifest not found: $MANIFEST"
  validate_settings
  validate_manifest "$MANIFEST"

  # Work on a private copy. The checked-in manifest remains byte-for-byte
  # unchanged unless the entire publish and public verification pass succeeds.
  local working_manifest
  PUBLISH_TEMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/phrasely-landing-audio.XXXXXX")"
  trap cleanup EXIT
  working_manifest="$PUBLISH_TEMP_DIR/manifest.json"
  cp "$MANIFEST" "$working_manifest"

  local count index phrase identity hash key path metadata audio_file response_headers metadata_file metadata_error metadata_status
  count="$(jq 'length' "$working_manifest")"
  for ((index = 0; index < count; index++)); do
    # Derive the stable destination before touching either remote service.
    phrase="$(jq -r --argjson index "$index" '.[$index].phrase' "$working_manifest")"
    identity="$(identity_for "$phrase")"
    hash="$(hash_identity "$identity")"
    key="landing/$hash.mp3"
    path="/$key"

    metadata_file="$PUBLISH_TEMP_DIR/$hash.r2.json"
    metadata_error="$PUBLISH_TEMP_DIR/$hash.r2.error"
    if read_object_metadata "$key" "$metadata_file" "$metadata_error"; then
      # An idempotent rerun does not call ElevenLabs for valid existing audio.
      metadata="$(cat "$metadata_file")"
      validate_existing_object "$metadata" || die "existing object has invalid metadata: $key"
      printf '[%d/%d] exists %s\n' "$((index + 1))" "$count" "$key"
    else
      metadata_status=$?
      [[ "$metadata_status" -eq 1 ]] || die "could not inspect R2 object: $key"
      # Generate only after R2 has conclusively reported that this key is
      # absent, then read it back to confirm upload metadata.
      audio_file="$PUBLISH_TEMP_DIR/$hash.mp3"
      response_headers="$PUBLISH_TEMP_DIR/$hash.elevenlabs.headers"
      printf '[%d/%d] generating %s\n' "$((index + 1))" "$count" "$key"
      synthesize "$phrase" "$audio_file" "$response_headers"
      upload "$key" "$audio_file"
      read_object_metadata "$key" "$metadata_file" "$metadata_error" || die "uploaded object could not be read back: $key"
      metadata="$(cat "$metadata_file")"
      validate_existing_object "$metadata" || die "uploaded object has invalid metadata: $key"
    fi

    # Record the path in the staged manifest only after the corresponding R2
    # object has passed metadata validation.
    jq --argjson index "$index" --arg path "$path" '.[$index].audio_path = $path' \
      "$working_manifest" >"$PUBLISH_TEMP_DIR/manifest.next.json"
    mv "$PUBLISH_TEMP_DIR/manifest.next.json" "$working_manifest"
  done

  # Exercise every final URL through Cloudflare. Any failure leaves the source
  # manifest untouched and makes the command exit nonzero.
  validate_manifest "$working_manifest"
  printf 'Verifying %d public objects...\n' "$count"
  for ((index = 0; index < count; index++)); do
    path="$(jq -r --argjson index "$index" '.[$index].audio_path' "$working_manifest")"
    hash="${path##*/}"
    verify_public_object "$path" "$PUBLISH_TEMP_DIR/$hash.public.body" "$PUBLISH_TEMP_DIR/$hash.public.headers"
  done

  # Commit the staged manifest only after the batch is complete. Uploaded
  # content remains reusable if an earlier attempt failed before this point.
  cp "$working_manifest" "$MANIFEST"
  printf 'Published and verified %d landing audio objects.\n' "$count"
  printf 'Updated %s\n' "$MANIFEST"
}

main "$@"
