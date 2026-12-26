# Web sign-in

## How it works

```mermaid
sequenceDiagram
    actor User
    participant Frontend
    participant API
    participant DB
    participant Email

    User->>Frontend: enters email on /login
    Frontend->>API: POST /auth/request { email }
    API->>API: generate 32-byte random token and SHA-256 digest
    API->>DB: insert magic_link_tokens (email, token_digest, expires_at = now + 15min)
    DB-->>API: pending challenge record

    alt Production
        API->>Email: send link to user@email.com
    else Local dev
        API->>API: log link to stdout
    end

    API-->>Frontend: { message: "magic link sent" }
    Frontend-->>User: renders "check your inbox"

    User->>Frontend: clicks link (GET /auth-verify?token=<raw-token>)
    Frontend->>API: GET /auth/verify?token=<raw-token>

    API->>API: decode token and compute SHA-256 digest
    API->>DB: look up challenge by token digest
    DB-->>API: token record

    alt token not found
        API-->>Frontend: 401 invalid token
    else token already used
        API-->>Frontend: 401 token already used
    else token expired
        API-->>Frontend: 401 token expired
    else token valid
        API->>DB: atomically mark token used and create/find user by email
        DB-->>API: verified user { id, email }
        API->>API: sign JWT (sub=user_id, exp=now+30days)
        API-->>Frontend: { token: "<signed JWT>" }
    end

    Frontend-->>User: Set-Cookie: auth_token=<JWT> (HttpOnly, Secure)

    Note over Frontend,API: All subsequent requests

    User->>Frontend: GET /bubble (Cookie: auth_token=<JWT>)
    Frontend->>API: GET /api/v1/phrases (Authorization: Bearer <JWT>)
    API->>API: validate JWT signature + expiry
    API-->>Frontend: phrases for this user
    Frontend-->>User: rendered HTML page
```

## Key properties

| Property | Value |
|---|---|
| Magic link TTL | 15 minutes |
| JWT TTL | 30 days |
| Token reuse | Not allowed — marked used on first click |
| Token generation | 32 cryptographically random bytes, encoded as unpadded URL-safe base64 |
| Token storage | SHA-256 digest only, in `magic_link_tokens.token_digest`; the raw token is sent in the email link and is not persisted |
| User creation | After the email challenge is successfully consumed |
| JWT storage | Browser cookie (`auth_token`, `HttpOnly`, `Secure` in production) |
| Cookie content | JWT (not a random session ID) |
| JWT signing | HMAC-SHA256 with `JWT_SECRET` env var |

## Security trade-off

The previous session-ID approach was more secure in theory because the JWT never touched the browser.
In practice, both approaches rely on the same browser protections that we still enforce now: `HttpOnly`, `Secure` (in production), and `SameSite=Lax`.

The main capability we gave up is immediate server-side revocation. With a session store, deleting the server entry invalidates access instantly. With a signed JWT cookie, revocation is not immediate unless extra infrastructure is added (for example, a denylist or short-lived access tokens plus refresh rotation).

At the current scale (personal app, around 50 users), we are prioritizing a smoother UX that avoids forced re-logins on frontend restarts/redeploys.
As usage grows or revocation requirements become stricter, we should revisit the session-ID model (or an equivalent revocation-capable design).

## Reviewer sign-in

When enabled, `/reviewer-login` signs the fixed username `reviewer` into one
pre-provisioned demo account with a reserved `.invalid` email address. The
frontend submits the credentials to `POST /internal/auth/reviewer` over its
private, IAM-protected API connection in production. The API verifies the
password against the configured bcrypt hash and checks the account.
Successful sign-in sets the existing `auth_token` cookie with a 30-minute
browser session. If sign-in began with an OAuth request, it resumes at
`/authorize` for normal consent and token issuance. Direct sign-in opens
`/bubble`. The frontend checks the request origin. Each API instance allows
up to two concurrent bcrypt verifications and returns HTTP 429 while both
slots are in use.

See the [publication runbook](plugin-publication.md#provision-and-verify-reviewer-access)
for account provisioning, end-to-end verification, and retirement.

## Email delivery configuration

When Resend is not configured and `BASE_URL` is explicitly set to `localhost`, `127.0.0.1`, or `::1`, the magic link is logged to API stdout for local development. Docker Compose sets this explicitly. Run `docker compose logs api` after submitting your email and click the link directly from the terminal.

If `BASE_URL` is omitted or uses a non-loopback origin, missing `RESEND_API_KEY` or `EMAIL_FROM` disables delivery and does not log the token-bearing link. Production deployments must configure all three values.
