import importlib.util
import json
from pathlib import Path
import unittest


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).resolve().parents[1] / filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


deployment = load("deployment", "verify-deployment.py")
target = load("target", "verify-railway-target.py")
SHA = "a" * 40


class DeploymentVerification(unittest.TestCase):
    def responses(self, changes=None):
        release = {"git_sha": SHA, "release_id": "reachaid-" + SHA}
        responses = {
            "/health/live": (200, {}, b'{"status":"ok"}'),
            "/health/ready": (200, {}, b'{"status":"ready"}'),
            "/api/v1/version": (200, {}, json.dumps({**release, "release": "production"}).encode()),
            "/release.json": (200, {}, json.dumps(release).encode()),
            "/login/": (200, {"X-Content-Type-Options": "nosniff", "Strict-Transport-Security": "max-age=31536000"}, b'<script src="/_next/static/login.js"></script>'),
            "/_next/static/login.js": (200, {"Content-Type": "text/javascript"}, b"application"),
            "/api/v1/auth/security": (401, {}, b""),
            "/api/v1/admin/overview": (401, {}, b""),
        }
        responses.update(changes or {})
        return lambda url, path: responses[path]

    def test_matching_release_is_accepted(self):
        deployment.check_release("https://example.test", SHA, self.responses())

    def test_stale_frontend_unready_database_and_unprotected_admin_are_rejected(self):
        for path, response in [
            ("/release.json", (200, {}, b'{"git_sha":"outdated"}')),
            ("/api/v1/version", (200, {}, b'{"release":"production","version":"0.2.0"}')),
            ("/health/ready", (503, {}, b'{}')),
            ("/api/v1/admin/overview", (200, {}, b'{}')),
            ("/_next/static/login.js", (404, {}, b'')),
            ("/api/v1/auth/security", (302, {}, b'')),
        ]:
            with self.subTest(path=path), self.assertRaises(ValueError):
                deployment.check_release("https://example.test", SHA, self.responses({path: response}))

    def test_wrong_service_or_environment_is_rejected_before_upload(self):
        project = {"id": "project", "environments": {"edges": [{"node": {"id": "env", "name": "production"}}]},
                   "services": {"edges": [{"node": {"id": "app", "name": "reachaid"}}, {"node": {"id": "db", "name": "Postgres"}}]}}
        target.verify_target(project, "project", "env", "app")
        for ids in [("other", "env", "app"), ("project", "staging", "app"), ("project", "env", "db")]:
            with self.subTest(ids=ids), self.assertRaises(ValueError):
                target.verify_target(project, *ids)


if __name__ == "__main__":
    unittest.main()
