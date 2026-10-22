"""Verify public release evidence without credentials or production writes."""
import argparse
import json
import re
import sys
import time
import urllib.error
import urllib.parse
import urllib.request


class NoRedirects(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def fetch(url, path):
    request = urllib.request.Request(url + path, headers={"Cache-Control": "no-cache", "User-Agent": "ReachAid-release-check"})
    opener = urllib.request.build_opener(NoRedirects)
    try:
        response = opener.open(request, timeout=15)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        content = response.read(4 * 1024 * 1024)
        return response.status, response.headers, content


def check_release(url, sha, request=fetch):
    def get(path, expected=200):
        code, headers, content = request(url, path)
        if code != expected:
            raise ValueError(f"{path} returned HTTP {code}; expected {expected}")
        return headers, content

    for path, status in [("/health/live", "ok"), ("/health/ready", "ready")]:
        _, content = get(path)
        if json.loads(content).get("status") != status:
            raise ValueError(f"{path} did not report {status}")
    _, content = get("/api/v1/version")
    backend = json.loads(content)
    _, content = get("/release.json")
    frontend = json.loads(content)
    release_id = f"reachaid-{sha}"
    if backend.get("release") != "production" or any(
        item.get("git_sha") != sha or item.get("release_id") != release_id
        for item in (backend, frontend)
    ):
        raise ValueError("Hosted frontend/backend do not match the intended production revision")
    headers, content = get("/login/")
    if headers.get("X-Content-Type-Options") != "nosniff" or not headers.get("Strict-Transport-Security"):
        raise ValueError("Hosted login is missing expected HTTPS security headers")
    scripts = re.findall(r'<script[^>]+src="(/_next/static/[^"<>]+)"', content.decode())
    if not scripts:
        raise ValueError("Hosted login has no application scripts")
    for path in scripts:
        headers, _ = get(path)
        if "javascript" not in headers.get("Content-Type", ""):
            raise ValueError("Hosted login script is missing or has an invalid content type")
    get("/api/v1/auth/security", 401)
    get("/api/v1/admin/overview", 401)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--url", required=True)
    parser.add_argument("--sha", required=True)
    parser.add_argument("--timeout", type=int, default=900)
    args = parser.parse_args()
    origin = urllib.parse.urlsplit(args.url)
    if origin.scheme != "https" or not origin.hostname or origin.username or origin.password or origin.query or origin.fragment or origin.path not in ("", "/"):
        parser.error("Use a credential-free HTTPS origin")
    if not re.fullmatch(r"[0-9a-f]{40}", args.sha) or args.timeout < 0:
        parser.error("Provide a full Git SHA and a nonnegative timeout")
    deadline = time.monotonic() + args.timeout
    while True:
        try:
            check_release(args.url.rstrip("/"), args.sha)
            print(f"Verified production release {args.sha}: matching frontend/backend, health and anonymous authorization.")
            return 0
        except (OSError, ValueError) as error:
            print(f"Waiting for verified release: {error}", flush=True)
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                print("Deployment verification failed; do not report this revision live.", file=sys.stderr)
                return 1
            time.sleep(min(15, remaining))


if __name__ == "__main__":
    sys.exit(main())
