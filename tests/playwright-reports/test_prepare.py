import hashlib
import io
import json
import os
from pathlib import Path
import stat
import tempfile
import unittest
from unittest.mock import patch
import zipfile
import sys

sys.path.insert(
    0, str(Path(__file__).resolve().parents[2] / "actions/internal/playwright-reports")
)
import prepare


def archive_bytes(entries):
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as archive:
        for name, content in entries:
            archive.writestr(name, content)
    return buf.getvalue()


class PrepareTest(unittest.TestCase):
    def test_artifacts_to_publish(self):
        names = [
            "playwright-report-grafana-v13.0.0-42",
            "playwright-report-grafana-vnightly-42",
            "playwright-report-grafana-v12-41",
            "dist-artifacts",
            "playwright-report-[link]-42",
        ]
        artifacts = [{"name": n, "expired": False, "size_in_bytes": 1} for n in names]
        artifacts.append(dict(artifacts[0], expired=True))
        self.assertEqual(
            ["grafana-v13.0.0", "grafana-vnightly"],
            [label for _, label in prepare.select_reports(artifacts, 42)],
        )
        with (
            patch.object(prepare, "MAX_ARCHIVE_BYTES", 1),
            self.assertRaises(ValueError),
        ):
            prepare.select_reports(artifacts, 42)

    def test_archive_contract(self):
        link = zipfile.ZipInfo("shortcut")
        link.external_attr = (stat.S_IFLNK | 0o777) << 16
        for name, entries, size, count in [
            ("missing index", [("report.txt", "log")], 100, 5),
            ("empty index", [("index.html", "")], 100, 5),
            ("link", [("index.html", "page"), (link, "index.html")], 100, 5),
            ("parent component", [("../discard", "content")], 100, 5),
            ("unexpanded limit", [("index.html", "page")], 1, 5),
            ("entry limit", [("index.html", "page")], 100, 0),
        ]:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as root:
                with (
                    zipfile.ZipFile(io.BytesIO(archive_bytes(entries))) as archive,
                    self.assertRaises(ValueError),
                ):
                    prepare.extract_report(archive, Path(root) / "stage", size, count)

    def test_run_with_partial_matrix_and_retry(self):
        # The producer's test outcome is independent of whether it produced a report.
        for attempt in (1, 2):
            with self.subTest(attempt=attempt), tempfile.TemporaryDirectory() as root:
                path = Path(root)
                data = archive_bytes(
                    [
                        ("index.html", "report"),
                        ("data/screenshot.png", b"png"),
                        ("data/trace.zip", b"trace"),
                    ]
                )
                artifact = {
                    "name": "playwright-report-grafana-vnightly-42",
                    "expired": False,
                    "size_in_bytes": len(data),
                    "id": 789,
                    "digest": "sha256:" + hashlib.sha256(data).hexdigest(),
                }
                env = {
                    "RUNNER_TEMP": root,
                    "GITHUB_RUN_ID": "42",
                    "GITHUB_RUN_ATTEMPT": str(attempt),
                    "GITHUB_REPOSITORY": "grafana/example",
                    "GITHUB_OUTPUT": str(path / "outputs"),
                }
                with (
                    patch.dict(os.environ, env),
                    patch.object(
                        prepare.subprocess,
                        "check_output",
                        return_value=json.dumps(artifact),
                    ),
                    patch.object(
                        prepare.subprocess,
                        "run",
                        side_effect=lambda *a, stdout, **kw: stdout.write(data),
                    ),
                ):
                    prepare.prepare()
                outputs = dict(
                    line.split("=", 1)
                    for line in (path / "outputs").read_text().splitlines()
                )
                report = Path(outputs["directory"]) / "789"
                self.assertEqual(b"trace", (report / "data/trace.zip").read_bytes())
                self.assertEqual(b"png", (report / "data/screenshot.png").read_bytes())
                self.assertIn(
                    f"/grafana/example/42/{attempt}/789/index.html",
                    Path(outputs["links"]).read_text(),
                )

    def test_missing_artifacts(self):
        with tempfile.TemporaryDirectory() as root:
            env = {
                "GITHUB_RUN_ID": "42",
                "GITHUB_REPOSITORY": "grafana/example",
                "GITHUB_RUN_ATTEMPT": "1",
                "GITHUB_STEP_SUMMARY": f"{root}/summary",
                "GITHUB_OUTPUT": f"{root}/outputs",
            }
            with (
                patch.dict(os.environ, env),
                patch.object(prepare.subprocess, "check_output", return_value=""),
            ):
                prepare.prepare()
            self.assertFalse(Path(env["GITHUB_OUTPUT"]).exists())
            self.assertIn("No matching", Path(env["GITHUB_STEP_SUMMARY"]).read_text())
