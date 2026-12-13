# Authentication Security Hardening

This document records the current protections and recommended improvements for Living Vocabulary's passwordless magic-link authentication flow. It focuses on risks users can realistically encounter: automated submissions, email flooding, junk account creation, token theft, and long-lived stolen sessions.

The recommendations are ordered by practical value for Living Vocabulary's current size. They are not a requirement to build every possible security control.

## Threat model

`POST /login` on the public frontend and `POST /auth/request` on the API do not require authentication. They cannot require a JWT because their purpose is to begin authentication.

An attacker does not need to use the visible login form. A script can construct an HTTP request directly, bypassing HTML and JavaScript validation. In August 2026, automated probes submitted MySQL-shaped SQL-injection payloads as email addresses. Those strings were stored as user records because both Go handlers only rejected empty values.

The probes did not execute as SQL. Database calls use pgx parameters such as `$1`, so PostgreSQL treated each payload as text. The incident demonstrated an input-validation and abuse-control gap rather than a successful database compromise.

## Current protections

| Control | Behavior |
|---|---|
| Client validation | The login page provides immediate, styled feedback for malformed addresses without displaying the submitted value. |
| Frontend validation | The Go frontend rejects malformed addresses before calling the private API. |
| API validation | The backend independently rejects malformed addresses before creating a user, token, or email. |
| Parameterized SQL | User input is passed as pgx parameters and is never interpolated into SQL. |
| Request limits | Login request bodies are limited to 1 KB; the frontend also applies a global 8 KB limit. |
| Rejection logging | Frontend and backend validation failures produce structured warning events without recording the submitted email or payload. |
| Source metadata | Frontend rejection events include `remote_addr`, `forwarded_for`, `cf_connecting_ip`, and `cf_ray` for investigation. Forwarded headers are evidence, not authenticated identity. |
| Generic errors | Internal failures are not exposed to the caller. Invalid email responses do not echo the address. |
| Magic-link lifetime | Links expire after 15 minutes. |
| Single use | A valid token is atomically marked used and cannot be claimed twice. |
| Token hashing | Magic-link secrets are generated with cryptographic randomness and only their SHA-256 digests are persisted. |
| Token shape | Malformed token values are rejected before querying PostgreSQL. |
| Session cookie | The JWT cookie is `HttpOnly`, `SameSite=Lax`, and `Secure` in production. |
| Security headers | The frontend sets CSP, frame denial, MIME sniffing prevention, a referrer policy, and a restrictive permissions policy. |

Client-side validation is a usability feature, not a security boundary. Ordinary typos stay in the browser and do not need to become security events. Requests made by scanners, curl, or modified clients bypass JavaScript, reach a Go validation boundary, and are logged there.

## Recommended improvements

### 1. Rate-limit magic-link requests

This is the highest-value next step because it limits both database pollution and outbound email abuse.

Apply independent limits to:

- Source IP, to constrain one scanner targeting many addresses.
- Normalized email, to prevent distributed requests from flooding one person's inbox.

Do not use only a combined `IP + email` key; an attacker could generate a fresh bucket by changing either value. Prefer a token-bucket or sliding-window limiter. When a limit is exceeded, return a generic `429 Too Many Requests`, avoid revealing which limit fired, and emit a structured event.

Cloudflare edge rate limiting can absorb obvious bursts before requests reach
Cloud Run. A small application-level per-email limiter is still useful because
the edge does not naturally understand normalized account identity. Avoid
locking an address completely, since attackers could use that to deny login to
a legitimate user.

Suggested events:

```text
auth_magic_link_rate_limited
auth_magic_link_requested
auth_magic_link_rejected
```

Logs should include a request or Cloudflare trace identifier and the limiting dimension, but not raw email addresses, tokens, authorization headers, or submitted payloads.

### 2. Create users only after email ownership is verified (implemented)

The request flow stores the email on a pending magic-link challenge without creating a user. The user is created or found only after the recipient presents a valid, unexpired challenge.

A stronger flow is:

```text
request link -> store pending email challenge -> verify link -> create/find user -> issue JWT
```

`magic_link_tokens.email` represents the pre-verification identity. Challenge consumption and user creation happen in one database transaction, so a failed user write does not consume the link. This prevents unverified addresses from becoming accounts while retaining single-use semantics under concurrent verification attempts.

### 3. Canonicalize email identity

Normalize addresses consistently before lookup, rate limiting, and persistence:

- Trim surrounding whitespace.
- Lowercase the address for Living Vocabulary's account identity rules.
- Enforce a reasonable maximum length, such as 254 characters.
- Add a case-insensitive database uniqueness guarantee, for example a unique index on `lower(email)`.

Do not apply provider-specific rewriting such as removing Gmail dots or `+tags`; those rules are not portable across mail providers.

A migration must first identify and resolve any existing case-only duplicates.

### 4. Limit outstanding magic links

When issuing a new link, invalidate older unused links for the same identity or cap how many can remain active. This reduces token accumulation and makes the newest email the authoritative login attempt.

Expired and used records should also be deleted periodically so the token table does not grow without bound.

### 5. Hash magic-link tokens at rest (implemented)

Magic-link tokens are generated as 32 cryptographically random bytes. The raw URL-safe token is sent only to the recipient, while PostgreSQL stores only its SHA-256 digest. Anyone who obtains read access to the database cannot use a stored digest to authenticate.

On verification, the presented token is decoded, hashed, and looked up by digest. The migration intentionally invalidates all existing plaintext tokens instead of retaining transitional compatibility.

Token values and magic-link URLs must never be written to production logs.

### 6. Improve session revocation

Frontend sessions are self-contained JWTs with a 30-day lifetime. A stolen JWT remains valid until expiry because there is no immediate server-side revocation.

Reasonable future options are:

- Shorter-lived JWT access tokens with rotating refresh tokens.
- Random, server-stored session identifiers that can be revoked immediately.
- A JWT session/version value checked against the user record.

At the current scale, a shorter JWT lifetime is the smallest change. A server-side session model is preferable if account deletion, suspected compromise, or “sign out everywhere” must invalidate access immediately.

### 7. Add adaptive bot protection only if needed

Cloudflare Turnstile or another challenge can be introduced after suspicious volume or repeated rate-limit violations. It should be adaptive rather than shown on every login, because CAPTCHA-style controls add friction and are a defense-in-depth measure rather than a complete solution.

## Response and enumeration policy

For syntactically valid addresses, the user-facing result should remain generic regardless of whether an account already exists. Response status, body, and timing should not reveal account membership.

The frontend may say:

> If the address can receive mail, a sign-in link will arrive shortly.

Malformed input may receive a validation error because it does not disclose account existence. Mail-provider failures and database details should be logged internally and represented to callers by a generic response.

## Logging policy

Record security-relevant outcomes, not secrets or attacker-controlled bodies.

Useful fields include:

- Event name and rejection reason.
- Timestamp and deployment environment.
- Request or trace identifier (`CF-Ray` when available).
- Direct peer address and proxy-provided source fields.
- Route and response status.
- Whether a rate limit or adaptive challenge fired.

Do not record:

- Raw email addresses in rejection logs.
- Submitted injection strings.
- Magic-link tokens or complete magic-link URLs.
- JWTs, cookies, or authorization headers.

Forwarding headers can be spoofed when an origin is reachable without passing
through its trusted proxy. Cloud Run ingress is internal-only and public traffic
uses Cloudflare Tunnel, but forwarded addresses should still be used for
correlation rather than authorization decisions.

Monitoring should alert on bursts or sustained changes rather than individual invalid submissions. A single malformed address is commonly a typo; hundreds of related events in seconds indicate automated probing.

## Proposed implementation order

1. Deploy the current validation, generic UI, masking, and rejection logging changes.
2. Add independent IP and normalized-email rate limits.
3. Normalize stored identity and add case-insensitive uniqueness.
4. Defer user creation until link verification. (Implemented.)
5. Invalidate superseded links and clean up expired token records.
6. Hash magic-link tokens at rest. (Implemented.)
7. Revisit revocable sessions when the product needs immediate account-wide invalidation.
8. Add adaptive Turnstile only if rate limiting does not adequately control abuse.

## References

- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [OWASP Forgot Password Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)
- [OWASP Email Validation and Verification Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Email_Validation_and_Verification_Cheat_Sheet.html)
- [OWASP Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)
- [Existing Living Vocabulary magic-link architecture](auth-magic-link.md)
