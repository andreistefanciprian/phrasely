# Vocabulary Buddy public publication

This runbook describes how Vocabulary Buddy is packaged, submitted, reviewed,
published, and updated in the ChatGPT Plugin Directory. The canonical package
source is [`plugins/vocabulary-buddy/`](../plugins/vocabulary-buddy/); it points
directly at the production Streamable HTTP endpoint,
`https://mcp.livingvocabulary.com/mcp`.

Publishing the plugin does not deploy the MCP server. Production MCP releases
continue through the existing Cloud Run release process, while package uploads
control the directory listing, skill, branding, and review metadata.

## Readiness

- [x] **Public package:** `plugin.json`, `mcp.json`, the skill, and the 512 px
  square PNG logo are canonical source files. The package contains no
  `.app.json`, private app ID, or `.codex-plugin` overlay.
- [x] **Production connection:** `mcp.json` declares the stable public MCP URL
  and mixed anonymous/OAuth authentication with dynamic client registration.
- [ ] **Listing:** Finish reviewing the display name, descriptions, keywords,
  category, prompts, website, GitHub Issues support page, privacy policy, terms,
  and icons. The portal must also confirm the selected verified developer
  identity.
- [ ] **Review cases:** Finalize the five positive and three negative cases in
  `plugin.json`, then run them against the exact submitted version with the
  reviewer test account.
- [x] **Release notes:** Package version `0.2.0` has release notes. Update them
  whenever the package version changes.
- [x] **Package build:** The `0.2.0` submission archive builds successfully and
  has been inspected for the expected root files and absence of private
  bindings.
- [ ] **Demo recording:** Record the submitted version exercising its main
  workflows and provide a reviewer-accessible HTTPS playback URL in the review
  metadata.
- [ ] **Reviewer access:** Provision the dedicated demo account and verify the
  public [reviewer sign-in flow](#provision-and-verify-reviewer-access) from
  the connected draft. Enter credentials only in the portal's secure reviewer fields.
- [ ] **Country availability:** Confirm whether Vocabulary Buddy supports all
  available countries or an explicit subset, then record and verify that
  targeting in the package or portal.
- [ ] **Commerce:** Confirm whether the plugin offers payments, purchases, or
  directs users to buy anything, then record the truthful declaration and any
  required description.
- [ ] **Domain verification:** Create the portal draft and obtain its exact
  challenge token. Serve only that token as plain text at the challenge URL it
  supplies, expected to use
  `https://mcp.livingvocabulary.com/.well-known/openai-apps-challenge`, and
  verify it before connecting the MCP server.
- [ ] **Policy attestations:** Have the verified publisher complete the current
  legal and policy attestations immediately before submission.

Do not call the package submission-ready while any item in this checklist
remains unchecked.

## Build and inspect the upload

The build requires `jq`, `zip`, and `unzip`. From the repository root, run:

```bash
task build-plugin-submission
```

For the current manifest version, the task writes:

```text
dist/plugins/vocabulary-buddy-0.2.0.zip
```

The versioned path is derived from `plugins/vocabulary-buddy/plugin.json`.
`dist/` is ignored by Git. The build validates the package identity, listing
lengths and URLs, exact review-case counts, production MCP URL, OAuth metadata,
required files, and absence of private bindings, legacy overlays, and symlinks.

Inspect the final archive rather than relying only on the working directory:

```bash
unzip -Z1 dist/plugins/vocabulary-buddy-0.2.0.zip
```

The ZIP root must contain `plugin.json`, `mcp.json`, `skills/`, and `assets/` as
top-level entries. It must not contain `.app.json`, `.codex-plugin/`, secrets,
credentials, access tokens, reviewer passwords, or unrelated repository files.

## Complete the review materials

Before opening the submission portal:

- [ ] Decide country availability and the commerce declaration.
- [ ] Provision and verify the dedicated reviewer account below.
- [ ] Run all five positive and three negative cases from `plugin.json` against
   the exact package and production MCP version intended for submission. Confirm
   the actual tools, arguments, results, refusals, and error handling match each
   case. Fix the implementation or case when they differ.
- [ ] Record a short walkthrough of the same submitted version. Show a realistic
   exploration flow, authenticated collection retrieval or practice, a save,
   and one unsupported request. Keep credentials, tokens, unrelated account
   data, and private browser content off screen.
- [ ] Host the recording at a stable HTTPS URL that reviewers can play without
   requesting access or signing into the creator's account. Verify playback,
   then add the URL to `extensions.com.openai.review.demo_recording_url` in
   `plugin.json` and rebuild the ZIP.

Reviewer credentials belong only in the portal's secure review fields. Never
commit them or include them in the ZIP.

### Provision and verify reviewer access

1. Create a new demo-only user in production through the
   [operator database access procedure](cloudflare-tunnel.md#private-database-access-through-warp).
   Use a disposable `postgres:18` container, assign a unique address under
   `.invalid`, and record the UUID returned from inserting the `users` row.
   Set that user's `digest_preferences.frequency` to `disabled`.
   The database connection is for provisioning by the operator.

   ```sql
   WITH demo AS (
       INSERT INTO users (email)
       VALUES ('vocabulary-buddy-review-demo@example.invalid')
       RETURNING id
   )
   INSERT INTO digest_preferences (user_id, frequency)
   SELECT id, 'disabled' FROM demo
   RETURNING user_id;
   ```

   Use a fresh unique address when provisioning a new account. The insert
   fails if that address already exists.
2. Generate a strong, random reviewer password of at most 72 bytes. Follow the
   [Cloud Run runbook](cloud-run.md#configure-reviewer-sign-in) to release the
   API and frontend, upload the bcrypt verifier interactively, then enable
   reviewer sign-in in the API and frontend Terraform roots in that order.
   Keep plaintext out of shell arguments, history, logs, and deployment files.
3. Sign in as the reviewer over public HTTPS. Populate the account through
   the web app with representative synthetic phrases and contextual headwords,
   including enough examples to test sampling and listing. Confirm the account
   can save phrases and has access only to its own collection.
4. From a clean browser session on a public connection, connect the draft in
   ChatGPT, choose reviewer sign-in, enter the credentials, and continue
   through the OAuth consent screen. Verify all review cases with the submitted
   package and the intended live MCP version. The reviewer needs no inbox,
   phone, MFA approval, or private-network access.
5. In the portal's secure review fields, provide the public login URL
   (`https://livingvocabulary.com/reviewer-login`) and credentials (username
   `reviewer`). In the instructions, tell reviewers to start by connecting
   the plugin in ChatGPT. On the Living Vocabulary sign-in screen, choose
   **Reviewer sign-in**, enter the credentials, and approve access on the
   consent screen to return to ChatGPT. The direct login URL opens
   `/bubble` after sign-in. Starting in ChatGPT attaches the OAuth request.
   Keep the account and sample data usable for subsequent reviews. Update the
   portal draft if credentials or navigation steps change.

To retire access when the account is no longer needed, disable reviewer
sign-in. If retaining the account, let existing reviewer browser sessions and
pending OAuth authorization codes expire, then revoke the dedicated user's
active rows in `oauth_refresh_tokens` through the same operator database connection.
Already-issued OAuth access tokens expire on their own schedule. If removing
the account, verify its UUID and demo-only ownership first. Deleting the user
also deletes its phrases, authorization codes, and refresh tokens.

## Upload, connect, review, and publish

Use the [OpenAI Plugins portal](https://platform.openai.com/plugins) with the
organization that will own Vocabulary Buddy.

- [ ] Verify the individual or business publisher identity in the OpenAI Platform
   organization and confirm the submitting user is an organization owner or has
   **Apps Management Write** permission.
- [ ] Select **Upload new or existing plugin**, choose the intended verified
   developer identity, and upload the ZIP produced by
   `task build-plugin-submission`. An upload creates a draft; it does not submit
   or publish the plugin.
- [ ] In **Metadata & Skills**, wait for package and skill checks. Compare the
   imported listing, package version, skill inventory, icon, release notes,
   country targeting, and commerce declaration with the source. Correct errors
   in the repository, rebuild the complete ZIP, and upload the replacement.
- [ ] In **MCPs**, select the declared Vocabulary Buddy server and choose
   **Connect**. Confirm the production URL and mixed OAuth configuration match
   `mcp.json`.
- [ ] Publish the portal's exact domain-verification token at the challenge URL as
   plain text, complete verification, then finish the OAuth connection. Do not
   substitute a guessed or stale token.
- [ ] Wait for the MCP tool scan. Inspect every discovered tool and resolve all
   required findings. The tool annotations must continue to reflect actual
   read, write, destructive, and open-world behavior.
- [ ] In **Review information**, verify the imported five positive cases, three
   negative cases, demo URL, release notes, and targeting. Enter the dedicated
   reviewer credentials, login URL, and exact sign-in steps in the secure
   reviewer fields.
- [ ] Run the review cases again against the connected draft and record the actual
   pass or failure evidence outside the public package. Resolve failures before
   submission.
- [ ] Have the authorized developer review and complete the current policy
   attestations, then select **Submit for review**. Only one review can be active
   for the plugin. Uploading a replacement after review starts may require
   cancelling that review.
- [ ] Track the review state in the portal and address any feedback in a new
    package version or MCP deployment, as appropriate.
- [ ] After approval, verify the approved package version and country targeting,
    then select **Publish plugin**. Approval alone does not make the plugin
    publicly available.

Official portal behavior and validation rules are documented in
[Upload and submit your plugin](https://developers.openai.com/plugins/deploy/submission)
and [Plugin submission errors](https://developers.openai.com/plugins/deploy/submission-errors).

## Post-publication updates

Use the existing published plugin for every update. Do not create a replacement
plugin merely to ship a new version.

### Package metadata, skill, or asset changes

1. Update the canonical files under `plugins/vocabulary-buddy/`.
2. Bump the semantic `version` and update `publication.release_notes` in
   `plugin.json`.
3. Run `task build-plugin-submission` and inspect the complete ZIP.
4. Upload the ZIP to the existing portal plugin with **Upload plugin to make
   changes**.
5. Resolve package checks and any required review, then explicitly publish the
   approved package version.

Each ZIP is a complete replacement. Omitted package files are not retained.

### Hosted MCP implementation or tool changes

1. Release and deploy the MCP server through the normal MCP Cloud Run workflow.
2. Keep live tool names and schemas backward-compatible until the updated tool
   definitions are approved.
3. In the existing portal plugin, open **MCPs** and request **Rescan**, or wait
   for the daily scan.
4. Inspect held updates and findings. Correct the deployed implementation or
   metadata and rescan until the intended definitions are live.

Hosted MCP changes do not normally require a plugin ZIP version. A change to
the production MCP URL is not a normal update; contact OpenAI support rather
than creating a duplicate plugin or silently changing the endpoint.

See [`plugins/vocabulary-buddy/README.md`](../plugins/vocabulary-buddy/README.md)
for the package contract and [`docs/mcp-server.md`](mcp-server.md) for the MCP
and OAuth architecture.
