"""Stage regular files from this run's Playwright HTML artifacts on a fresh runner."""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import tempfile
import zipfile


# Shared across the entire matrix. Runs recording videos can approach 1 GiB.
MAX_REPORTS = 64
MAX_ARCHIVE_BYTES = 2 * 1024**3
MAX_REPORT_BYTES = 4 * 1024**3
MAX_ENTRIES = 40_000
SAFE_COMPONENT = re.compile(r"[a-zA-Z0-9_@+-][a-zA-Z0-9_@.+ -]{0,199}")


def select_reports(artifacts, run_id):
    pattern = re.compile(
        rf"playwright-report-([A-Za-z0-9][A-Za-z0-9._+-]{{0,123}})-{run_id}"
    )
    reports = []
    for artifact in artifacts:
        match = pattern.fullmatch(artifact["name"])
        if match and not artifact["expired"]:
            reports.append((artifact, match[1]))
    if (
        len(reports) > MAX_REPORTS
        or sum(a["size_in_bytes"] for a, _ in reports) > MAX_ARCHIVE_BYTES
    ):
        raise ValueError("Report artifacts exceed the run's download limit")
    return reports


def extract_report(archive, directory, remaining_bytes, remaining_entries):
    entries = archive.infolist()
    total = sum(entry.file_size for entry in entries)
    if len(entries) > remaining_entries or total > remaining_bytes:
        raise ValueError("Report contents exceed the run's extraction limit")

    for entry in entries:
        name = entry.orig_filename
        parts = name.removesuffix("/").split("/")
        if (
            len(name) > 1024
            or len(parts) > 32
            or not all(SAFE_COMPONENT.fullmatch(p) for p in parts)
        ):
            raise ValueError("Invalid path in report artifact")
        kind = stat.S_IFMT(entry.external_attr >> 16)
        expected = stat.S_IFDIR if entry.is_dir() else stat.S_IFREG
        if (
            kind not in (0, expected)
            or entry.flag_bits & 1
            or entry.compress_type not in (zipfile.ZIP_STORED, zipfile.ZIP_DEFLATED)
        ):
            raise ValueError("Unsupported file type in report artifact")
        target = directory.joinpath(*parts)
        if entry.is_dir():
            target.mkdir(parents=True, exist_ok=True)
        else:
            target.parent.mkdir(parents=True, exist_ok=True)
            with archive.open(entry) as source, target.open("xb") as dest:
                shutil.copyfileobj(source, dest, length=1024 * 1024)
    index = directory / "index.html"
    if not index.is_file() or not index.stat().st_size:
        raise ValueError("Report artifact is missing index.html")
    return total, len(entries)


def prepare():
    repo = os.environ["GITHUB_REPOSITORY"]
    run_id = int(os.environ["GITHUB_RUN_ID"])
    attempt = int(os.environ["GITHUB_RUN_ATTEMPT"])
    # GitHub supplies the repository and immutable artifact IDs. No caller path,
    # artifact manifest, or report-provided URL is used for publishing or links.
    api = f"repos/{repo}/actions"
    listing = subprocess.check_output(
        [
            "gh",
            "api",
            "--paginate",
            f"{api}/runs/{run_id}/artifacts?per_page=100",
            "--jq",
            ".artifacts[] | @json",
        ],
        text=True,
    )
    reports = select_reports(
        (json.loads(line) for line in listing.splitlines()), run_id
    )
    if not reports:
        with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
            print(
                "No matching Playwright reports were available for this run.",
                file=summary,
            )
        return

    root = Path(tempfile.mkdtemp(dir=os.environ["RUNNER_TEMP"]))
    staging = root / "reports"
    lines = ["### Playwright reports", ""]
    base = f"https://storage.cloud.google.com/grafana-e2e-test-artifacts/{repo}/{run_id}/{attempt}"
    remaining_bytes, remaining_entries = MAX_REPORT_BYTES, MAX_ENTRIES
    for artifact, label in sorted(reports, key=lambda report: report[1]):
        artifact_id = int(artifact["id"])
        with tempfile.TemporaryFile(dir=root) as download:
            subprocess.run(
                ["gh", "api", f"{api}/artifacts/{artifact_id}/zip"],
                stdout=download,
                check=True,
            )
            if download.tell() != artifact["size_in_bytes"]:
                raise ValueError(f"Incomplete download of artifact {artifact_id}")
            if artifact.get("digest"):
                download.seek(0)
                digest = hashlib.file_digest(download, "sha256")
                if f"sha256:{digest.hexdigest()}" != artifact["digest"]:
                    raise ValueError(f"Digest mismatch for artifact {artifact_id}")
            with zipfile.ZipFile(download) as archive:
                size, count = extract_report(
                    archive,
                    staging / str(artifact_id),
                    remaining_bytes,
                    remaining_entries,
                )
                remaining_bytes -= size
                remaining_entries -= count
        lines.append(f"- [`{label}`]({base}/{artifact_id}/index.html)")

    lines.extend(
        ["", "Grafana Google Workspace sign-in required. Reports expire after 30 days."]
    )
    links = root / "links.md"
    links.write_text("\n".join(lines) + "\n", encoding="utf-8")
    with open(os.environ["GITHUB_OUTPUT"], "a") as output:
        print(f"directory={staging}", f"links={links}", sep="\n", file=output)


if __name__ == "__main__":
    prepare()
