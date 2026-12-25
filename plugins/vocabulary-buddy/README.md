# Vocabulary Buddy plugin package

This directory is the canonical source for the public Vocabulary Buddy plugin
submitted to the ChatGPT Plugin Directory. It points directly at the production
Streamable HTTP MCP endpoint, `https://mcp.livingvocabulary.com/mcp`, and does
not contain a private `.app.json` binding or a ChatGPT app ID.

## Package contents

- `plugin.json` — Agent Plugins manifest, directory listing, review cases, and
  release notes
- `mcp.json` — production MCP endpoint and mixed anonymous/OAuth 2.1 connection
- `skills/vocabulary-buddy/` — conversational vocabulary workflow
- `assets/vocabulary-buddy-logo.png` — directory and composer icon

Build and validate the complete upload archive from the repository root:

```bash
task build-plugin-submission
```

The task writes `dist/plugins/vocabulary-buddy-<version>.zip`. The ZIP root is
the package root itself: `plugin.json`, `mcp.json`, `skills/`, and `assets/` are
top-level entries. Validation rejects missing required files, symlinks, private
app bindings, the legacy `.codex-plugin` overlay, invalid listing lengths,
incomplete OAuth metadata, or an incorrect review-case count. The generated
`dist/` directory is ignored by Git.

## Release lifecycle

For skill, listing, icon, or other packaged changes, bump `version` in
`plugin.json`, rebuild the complete ZIP, upload it to the existing plugin in the
OpenAI Plugins portal, resolve checks, and publish the approved package version.
Every upload is a complete replacement, so keep all intended package files in
this directory.

Hosted MCP implementation changes follow the normal MCP release and deployment
flow. After deployment, request a portal rescan or wait for the daily scan; they
do not normally require a package version bump. Keep published tool names and
schemas backward-compatible until the updated definitions are approved. A
change to the production MCP URL requires OpenAI support rather than a normal
package update.

Portal-only publication work is not stored in the ZIP: verify the developer
identity, complete the MCP connection and domain challenge, supply reviewer
credentials, confirm country and commerce settings, resolve scans, complete the
required attestations, submit for review, and publish only after approval.
