# Security policy

## Reporting a vulnerability

Please **do not open a public issue** for security problems. Report them privately through GitHub's
[private vulnerability reporting](https://github.com/JSP-IT/jsp-business-suite/security/advisories/new) for this
repository. Include the affected version, a description and, if possible, steps to reproduce. Do not include real
people's information.

Problems in one app of the suite belong to that app's repository; if you are not sure, report them here.

We aim to acknowledge reports within 5 business days and will agree on a fix and disclosure timeline with you.

## Supported versions

| Version | Supported |
| --- | --- |
| 0.4.x | Yes |
| < 0.4 | No |

## Scope

Of particular interest: signing in without valid credentials, reaching an app or seeing its numbers without a role in
it, token or session theft or fixation, open redirects in the sign-in and sign-out flows, cross-site request
forgery, cross-site scripting in the dashboard (including through the numbers an app returns), server-side request
forgery through the dashboard, weak defaults in the Keycloak realm or the Compose setup, and secrets in logs, images
or the installation bundle.

## How the suite protects its users

- **Sign-in:** OpenID Connect authorization code flow with PKCE (S256), `state` and `nonce`, in the dashboard and in
  every app. The dashboard checks the ID token's signature, issuer, audience, expiry and nonce, and the access
  token's signature, issuer and expiry. Client secrets are 256-bit random values written by `init`.
- **Keycloak realm:** self-registration off, brute-force protection, passwords of at least 12 characters, a temporary
  password for the first administrator, exact redirect URIs per client, and client roles that reach each app only
  in its own tokens.
- **Dashboard sessions:** 256-bit random identifiers in an `HttpOnly`, `SameSite=Lax` cookie (`Secure` and `__Host-`
  prefixed over HTTPS), kept in memory and ended after `SESSION_IDLE_HOURS` without activity and after
  `SESSION_MAX_HOURS` in any case. Tokens never reach the browser. Signing out ends the session at Keycloak too and
  needs a CSRF token.
- **Numbers on the dashboard:** fetched from each app with the person's own access token, whose audience must
  include that app; each app counts only what the person may see. The dashboard accepts at most four items of
  limited length from an app, allows links only within that app's own address, and escapes everything it shows.
- **Browser protections:** a strict Content Security Policy (`default-src 'self'`, no inline scripts or styles, no
  framing), `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`, `Cross-Origin-Opener-Policy:
  same-origin`, and HSTS over HTTPS.
- **Container:** the dashboard runs from a distroless image without a shell, as a non-root user.

## Operating it securely

- Keep `.env` private and backed up: it holds every secret. Do not commit it.
- For a public installation use `init --https` and a real domain, so that everything runs over HTTPS.
- Change the first administrator's password at the first sign-in (Keycloak asks for it), and give administrator
  rights only to the people who need them.
- Keycloak's own `master` realm is for maintenance only. Keep `KEYCLOAK_ADMIN_PASSWORD` strong, or restrict
  `auth.<domain>/admin/master` at the proxy.
- Set up email in Keycloak before you turn on password reset.
- Keep the images up to date; Dependabot proposes updates to the Go modules, the images and the workflows.
