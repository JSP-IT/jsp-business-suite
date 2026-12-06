#!/usr/bin/env python3
"""End-to-end check of a running suite: sign in to the dashboard through Keycloak like a browser does.

Usage: e2e_signin.py PORTAL_URL EMAIL PASSWORD [NEW_PASSWORD] [--app ID ...]

Signs in with EMAIL and PASSWORD (Keycloak asks a new password at the first sign-in; NEW_PASSWORD is then set),
checks the dashboard and each tile's numbers, and with --app signs in to that app with the same Keycloak session.
Host names under localhost resolve to this computer, as in browsers. Standard library only.
"""
import argparse
import html
import http.cookiejar
import re
import socket
import sys
import urllib.error
import urllib.parse
import urllib.request

_getaddrinfo = socket.getaddrinfo


def _local_getaddrinfo(host, *args, **kwargs):
    if isinstance(host, str) and (host == "localhost" or host.endswith(".localhost")):
        host = "127.0.0.1"
    return _getaddrinfo(host, *args, **kwargs)


socket.getaddrinfo = _local_getaddrinfo


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


class Browser:
    def __init__(self, language):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), _NoRedirect)
        self.language = language

    def request(self, url, data=None):
        # Keycloak marks its cookies Secure; browsers send them to http://localhost too, so do the same.
        for c in self.jar:
            c.secure = False
        body = urllib.parse.urlencode(data).encode() if data else None
        req = urllib.request.Request(url, data=body, headers={"Accept-Language": self.language})
        try:
            with self.opener.open(req, timeout=30) as r:
                return r.status, r.headers, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.headers, e.read().decode()

    def follow(self, url, data=None):
        status, headers, body = self.request(url, data)
        for _ in range(20):
            if status not in (301, 302, 303, 307):
                break
            url = urllib.parse.urljoin(url, headers["Location"])
            status, headers, body = self.request(url)
        return url, status, body


def text(body):
    return re.sub(r"\s+", " ", re.sub(r"<[^>]+>", " ", body)).strip()


def fail(message, body=""):
    print("FAIL:", message, file=sys.stderr)
    if body:
        print(text(body)[:600], file=sys.stderr)
    sys.exit(1)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("portal")
    p.add_argument("email")
    p.add_argument("password")
    p.add_argument("new_password", nargs="?")
    p.add_argument("--app", action="append", default=[])
    p.add_argument("--language", default="en")
    a = p.parse_args()
    portal = a.portal.rstrip("/")
    auth_prefix = portal.replace("://", "://auth.", 1)
    b = Browser(a.language)

    url, status, body = b.follow(portal + "/auth/login")
    for _ in range(3):
        if not url.startswith(auth_prefix):
            break
        m = re.search(r'action="([^"]+)"', body)
        if not m:
            fail("no form on the sign-in page " + url, body)
        action = html.unescape(m.group(1))
        if 'name="password-new"' in body:
            if not a.new_password:
                fail("Keycloak asks for a new password; give NEW_PASSWORD")
            url, status, body = b.follow(action, {"password-new": a.new_password, "password-confirm": a.new_password})
        else:
            url, status, body = b.follow(action, {"username": a.email, "password": a.password})
    if status != 200 or not url.startswith(portal + "/") or "/auth/logout" not in body:
        fail(f"did not reach the signed-in dashboard (status {status}, {url})", body)
    dashboard = body
    tiles = re.findall(r'data-summary="([^"]+)"', body)
    print(f"signed in; dashboard has {len(tiles)} app tiles")
    for path in tiles:
        _, status, fragment = b.follow(portal + path)
        if status != 200:
            fail(f"{path}: status {status}", fragment)
        print(f"  {path}: {text(fragment)[:120]}")
    # A sign-in page that was left open (its state is no longer known) starts again and, with the Keycloak session,
    # ends signed in instead of on an error page.
    url, status, body = b.follow(portal + "/auth/oidc/callback?state=stale&code=stale")
    if status != 200 or not url.startswith(portal + "/") or "/auth/logout" not in body:
        fail(f"a stale sign-in did not start again (status {status}, {url})", body)
    print("  a stale sign-in starts again")
    for app in a.app:
        base = portal.replace("://", f"://{app}.", 1)
        # Open the app the way a person does: the tile's link on the dashboard.
        link = re.search(r'href="(' + re.escape(base) + r'/auth/oidc/login\?next=[^"]*)"', dashboard)
        if not link:
            fail(f"the dashboard has no single sign-on link to {app}", dashboard)
        url, status, body = b.follow(html.unescape(link.group(1)))
        # Some apps finish on a page of their own that moves on with a meta refresh (a same-site navigation).
        m = re.search(r'<meta http-equiv="refresh" content="\d+;\s*url=([^"]+)"', body, re.I)
        if status == 200 and m:
            url, status, body = b.follow(urllib.parse.urljoin(url, html.unescape(m.group(1))))
        if status != 200 or not url.startswith(base + "/"):
            fail(f"single sign-on to {app} ended at {url} (status {status})", body)
        # Signed in: the app's start page opens without sending the browser to a sign-in page.
        url, status, body = b.follow(base + "/")
        if status != 200 or "/login" in url or "/auth/" in url:
            fail(f"{app} did not keep the session: {url} (status {status})", body)
        print(f"  signed in to {app}: {url}")
    print("OK")


if __name__ == "__main__":
    main()
