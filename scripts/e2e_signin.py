#!/usr/bin/env python3
"""End-to-end check of a running suite: sign in to the dashboard through Keycloak like a browser does.

Usage: e2e_signin.py [--app ID ...] [--language LANG] -- PORTAL_URL EMAIL PASSWORD [NEW_PASSWORD]

Signs in with EMAIL and PASSWORD (Keycloak asks a new password at the first sign-in; NEW_PASSWORD is then set),
skips the administrator's first-run step (the app set) if it is shown, checks the dashboard and each tile's numbers,
the layout editor and the app set, the notifications and the administrators' messages, and with --app signs in to
that app with the same Keycloak session,
from the dashboard's link and by opening a deep page of the app directly.
Host names under localhost resolve to this computer, as in browsers. Standard library only.
"""
import argparse
import html
import http.cookiejar
import json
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


# A deep page in each server app, opened directly as from a bookmark. The web clients of checklists and meetings
# ask /api/auth/status and go to single sign-on themselves; the other apps redirect on the server.
DEEP_PAGES = {
    "documents": ("/documents?status=expired", False),
    "checklists": ("/checklists?status=overdue", True),
    "meetings": ("/actions?mine=1", True),
    "booking": ("/bookings", False),
    "contracts": ("/deadlines?range=30", False),
    "onboarding": ("/my-tasks", False),
    "quotes": ("/quotes?status=Draft", False),
    "equipment": ("/loans?state=overdue", False),
    "handovers": ("/follow-ups", False),
    # Single-page apps with hash addresses (#/...) or none: the server only ever sees their start page.
    "calendar": ("/", True),
    "pricelists": ("/", True),
    "cashflow": ("/", True),
    "staff": ("/absences", True),
    "timesheet": ("/approvals", False),
    "customers": ("/customers", False),
    "projects": ("/deadlines", True),
    "invoices": ("/customers", False),
}


def follow_meta_refresh(b, url, status, body):
    # Some apps finish sign-in on a page of their own that moves on with a meta refresh (a same-site navigation).
    m = re.search(r'<meta http-equiv="refresh" content="\d+;\s*url=([^"]+)"', body, re.I)
    if status == 200 and m:
        return b.follow(urllib.parse.urljoin(url, html.unescape(m.group(1))))
    return url, status, body


def direct_visit(signed_in, app, base):
    """Open a deep page of the app in a browser that has the Keycloak session but no app session yet."""
    path, web_client = DEEP_PAGES[app]
    b = Browser(signed_in.language)
    for c in signed_in.jar:
        if c.domain.lstrip(".").startswith("auth."):
            b.jar.set_cookie(c)
    url, status, body = b.follow(base + path)
    if web_client:
        _, _, raw = b.request(base + "/api/auth/status")
        s = json.loads(raw)
        if s.get("user") or not s.get("ssoAuto"):
            fail(f"{app} does not send a direct visit to single sign-on: {raw[:200]}")
        url, status, body = b.follow(base + "/auth/oidc/login?next=" + urllib.parse.quote(path, safe=""))
    url, status, body = follow_meta_refresh(b, url, status, body)
    if status != 200 or url != base + path:
        fail(f"a direct visit to {app}{path} ended at {url} (status {status})", body)
    if web_client and not json.loads(b.request(base + "/api/auth/status")[2]).get("user"):
        fail(f"a direct visit to {app}{path} did not sign in")
    print(f"  a direct visit signs in to {app}: {path}")


def tiles(body):
    return re.findall(r'<li class="tile m-([a-z]+)">', body)


def check_feed_and_layout(b, portal, apps):
    """The Today feed answers, and hiding a tile and restoring the default layout work."""
    status, _, body = b.request(portal + "/feed")
    if status != 200 or "class=\"muted\"" not in body and "feed-groups" not in body:
        fail(f"the feed did not answer (status {status})", body)
    missing = re.search(r"(Not available right now|Ei juuri nyt saatavilla): ([^<]+)", body)
    if missing and apps:
        fail("the feed of some apps is not available: " + missing.group(2))
    print(f"  feed: {text(body)[:160]}")
    status, _, page = b.request(portal + "/customize")
    m = re.search(r'name="csrf" value="([^"]+)"', page)
    if status != 200 or not m:
        fail(f"the customize page did not open (status {status})", page)
    csrf = html.unescape(m.group(1))
    _, _, home = b.request(portal + "/")
    before = tiles(home)
    if not before:
        fail("the dashboard has no tiles", home)
    first = before[0]
    b.follow(portal + "/customize", {"csrf": csrf, "action": "hide", "module": first})
    _, _, home = b.request(portal + "/")
    if first in tiles(home):
        fail(f"hiding {first} did not take effect")
    b.follow(portal + "/customize", {"csrf": csrf, "action": "reset"})
    _, _, home = b.request(portal + "/")
    if tiles(home) != before:
        fail(f"restoring the default layout gave {tiles(home)}, not {before}")
    print(f"  hiding a tile ({first}) and restoring the default layout work")


def csrf_of(page):
    m = re.search(r'name="csrf" value="([^"]+)"', page)
    return html.unescape(m.group(1)) if m else None


def first_run(b, portal, page):
    """An administrator's first visit asks what the business does; Skip keeps every app and is not asked again."""
    csrf = csrf_of(page)
    if not csrf or 'type="radio" name="set"' not in page or "<legend>" not in page:
        fail("the first-run step has no choice of the app set", page)
    url, status, body = b.follow(portal + "/settings/app-set", {"csrf": csrf, "from": "setup", "action": "skip"})
    if status != 200 or url != portal + "/" or "/auth/logout" not in body:
        fail(f"skipping the first-run step ended at {url} (status {status})", body)
    print("  first-run step: skipped, every app stays on")
    return body


def check_app_set(b, portal):
    """An administrator's app set leaves the apps outside it off the dashboard, and the earlier set brings them back."""
    _, _, page = b.request(portal + "/customize")
    if 'action="/settings/app-set"' not in page:
        print("  not an administrator: the app set is not changed")
        return
    csrf = csrf_of(page)
    current = re.search(r'value="([a-z]+)" id="set-[a-z]+" aria-describedby="[^"]+" checked', page)
    if not csrf or not current:
        fail("the layout editor has no app set selector", page)
    _, _, home = b.request(portal + "/")
    before = tiles(home)
    # Retail and shops: Document Expiry Tracker is not in it.
    b.follow(portal + "/settings/app-set", {"csrf": csrf, "from": "customize", "set": "retail"})
    _, _, home = b.request(portal + "/")
    after = tiles(home)
    if not set(after) <= set(before) or ("documents" in before and "documents" in after):
        fail(f"the app set Retail and shops gave {after}, from {before}")
    b.follow(portal + "/settings/app-set", {"csrf": csrf, "from": "customize", "set": current.group(1)})
    _, _, home = b.request(portal + "/")
    if tiles(home) != before:
        fail(f"restoring the app set {current.group(1)} gave {tiles(home)}, not {before}")
    print(f"  app set Retail and shops shows {len(after)} of {len(before)} tiles; {current.group(1)} restored")


def check_notifications_and_messages(b, portal):
    """The bell's count and the notification panel answer, the suite bar endpoint asks for a token, and an
    administrator's message is shown under the top bar until it is dismissed."""
    status, headers, raw = b.request(portal + "/notifications/count")
    if status != 200 or "unread" not in json.loads(raw):
        fail(f"the bell's count did not answer (status {status})", raw)
    status, _, page = b.request(portal + "/notifications")
    if status != 200 or 'data-bell-count="/notifications/count"' not in page:
        fail(f"the notification panel did not open (status {status})", page)
    print(f"  notifications: {json.loads(raw)['unread']} unread")
    status, headers, raw = b.request(portal + "/api/suite-bar")
    if status != 401 or not (headers.get("WWW-Authenticate") or "").startswith("Bearer"):
        fail(f"the suite bar endpoint answered without a token (status {status})", raw)
    status, _, page = b.request(portal + "/messages")
    if status == 403:
        print("  not an administrator: no message is written")
        return
    csrf = csrf_of(page)
    starts = re.search(r'name="starts" value="([^"]+)"', page)
    ends = re.search(r'name="ends" value="([^"]+)"', page)
    if status != 200 or not csrf or not starts or not ends:
        fail(f"the messages page did not open (status {status})", page)
    marker = "E2E check message"
    b.follow(portal + "/messages", {"csrf": csrf, "action": "save", "severity": "info", "text_en": marker, "text_fi": marker,
                                    "starts": starts.group(1), "ends": ends.group(1)})
    _, _, home = b.request(portal + "/")
    dismiss = re.search(r'action="/messages/(\d+)/dismiss"', home)
    if marker not in home or not dismiss:
        fail("a new message is not shown under the top bar", home)
    b.follow(portal + f"/messages/{dismiss.group(1)}/dismiss", {"csrf": csrf, "next": "/"})
    _, _, home = b.request(portal + "/")
    if marker in home:
        fail("a dismissed message is still shown", home)
    b.follow(portal + "/messages", {"csrf": csrf, "action": "delete", "id": dismiss.group(1)})
    print("  a message is shown under the top bar, dismissed and deleted")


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
    if url == portal + "/setup":
        body = first_run(b, portal, body)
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
    check_feed_and_layout(b, portal, a.app)
    check_app_set(b, portal)
    check_notifications_and_messages(b, portal)
    for app in a.app:
        base = portal.replace("://", f"://{app}.", 1)
        # Open the app the way a person does: the tile's link on the dashboard.
        link = re.search(r'href="(' + re.escape(base) + r'/auth/oidc/login\?next=[^"]*)"', dashboard)
        if not link:
            fail(f"the dashboard has no single sign-on link to {app}", dashboard)
        url, status, body = b.follow(html.unescape(link.group(1)))
        url, status, body = follow_meta_refresh(b, url, status, body)
        if status != 200 or not url.startswith(base + "/"):
            fail(f"single sign-on to {app} ended at {url} (status {status})", body)
        # Signed in: the app's start page opens without sending the browser to a sign-in page.
        url, status, body = b.follow(base + "/")
        if status != 200 or "/login" in url or "/auth/" in url:
            fail(f"{app} did not keep the session: {url} (status {status})", body)
        if DEEP_PAGES.get(app, ("", False))[1]:
            _, _, raw = b.request(base + "/api/auth/status")
            if not json.loads(raw).get("user"):
                fail(f"{app} has no signed-in user after single sign-on: {raw[:200]}")
        print(f"  signed in to {app}: {url}")
        if app in DEEP_PAGES:
            direct_visit(b, app, base)
    print("OK")


if __name__ == "__main__":
    main()
