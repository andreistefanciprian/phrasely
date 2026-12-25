#!/bin/sh
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
package_dir="$repo_root/plugins/vocabulary-buddy"
output_dir=${PLUGIN_OUTPUT_DIR:-"$repo_root/dist/plugins"}
manifest="$package_dir/plugin.json"
mcp_manifest="$package_dir/mcp.json"

for command_name in jq zip unzip; do
  if ! command -v "$command_name" >/dev/null 2>&1; then
    echo "required command not found: $command_name" >&2
    exit 1
  fi
done

for required_file in \
  "$manifest" \
  "$mcp_manifest" \
  "$package_dir/assets/vocabulary-buddy-logo.png" \
  "$package_dir/skills/vocabulary-buddy/SKILL.md"; do
  if [ ! -f "$required_file" ]; then
    echo "required package file not found: $required_file" >&2
    exit 1
  fi
done

if find "$package_dir" -type l | grep -q .; then
  echo "plugin package must not contain symbolic links" >&2
  exit 1
fi

if find "$package_dir" \( -name '.app.json' -o -name '.codex-plugin' -o -path '*/.codex-plugin/*' \) | grep -q .; then
  echo "public plugin package contains a private app binding or compatibility overlay" >&2
  exit 1
fi

jq -e '
  .name == "vocabulary-buddy" and
  (.version | test("^[0-9]+\\.[0-9]+\\.[0-9]+$")) and
  (.extensions["com.openai"].interface.displayName | length > 0 and length <= 30) and
  (.extensions["com.openai"].interface.shortDescription | length > 0 and length <= 30) and
  (.extensions["com.openai"].interface.category == "Education & Research") and
  (.extensions["com.openai"].interface.websiteURL | startswith("https://")) and
  (.extensions["com.openai"].interface.supportURL | startswith("https://")) and
  (.extensions["com.openai"].interface.privacyPolicyURL | startswith("https://")) and
  (.extensions["com.openai"].interface.termsOfServiceURL | startswith("https://")) and
  (.extensions["com.openai"].review.test_cases.positive | length == 5) and
  (.extensions["com.openai"].review.test_cases.negative | length == 3) and
  (has("apps") | not) and
  (.extensions["com.openai"] | has("apps") | not)
' "$manifest" >/dev/null

jq -e '
  .mcpServers["vocabulary-buddy"].type == "streamable-http" and
  .mcpServers["vocabulary-buddy"].url == "https://mcp.livingvocabulary.com/mcp" and
  .mcpServers["vocabulary-buddy"].extensions["com.openai"].auth.type == "mixed" and
  .mcpServers["vocabulary-buddy"].extensions["com.openai"].auth.client.mode == "dcr" and
  (.mcpServers["vocabulary-buddy"].extensions["com.openai"].auth.authorizationUrl | startswith("https://")) and
  (.mcpServers["vocabulary-buddy"].extensions["com.openai"].auth.tokenUrl | startswith("https://")) and
  (.mcpServers["vocabulary-buddy"].extensions["com.openai"].auth.registrationUrl | startswith("https://"))
' "$mcp_manifest" >/dev/null

version=$(jq -r '.version' "$manifest")
mkdir -p "$output_dir"
archive="$output_dir/vocabulary-buddy-$version.zip"
rm -f "$archive"

(
  cd "$package_dir"
  zip -q -r "$archive" . -x '*.DS_Store'
)

if unzip -Z1 "$archive" | grep -E '(^|/)\.app\.json$|(^|/)\.codex-plugin/' >/dev/null; then
  echo "built archive contains a forbidden private binding" >&2
  exit 1
fi

echo "$archive"
