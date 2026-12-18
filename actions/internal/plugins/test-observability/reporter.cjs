"use strict";

const crypto = require("node:crypto");
const fs = require("node:fs");
const path = require("node:path");
const zlib = require("node:zlib");

const BATCH_SIZE = 500;
const DEFAULT_MAX_RECORDS = 5000;
const DEFAULT_TIMEOUT_MS = 10000;
const MAX_ERROR_LENGTH = 1000;
const MIN_REDACTED_VALUE_LENGTH = 8;
const REDACTED = "[redacted]";
const ANSI_PATTERN = /\u001b\[[0-9;]*[A-Za-z]/g;

const STATUS = {
  passed: "pass",
  failed: "fail",
  timedOut: "fail",
  skipped: "skip",
  interrupted: "interrupted",
};
const SEVERITY = { pass: "INFO", skip: "WARN", interrupted: "WARN", fail: "ERROR" };

class HttpError extends Error {
  constructor(status) {
    super(`HTTP ${status}`);
    this.name = "HttpError";
    this.status = status;
  }
}

function positiveInt(value, fallback) {
  const n = Number.parseInt(value, 10);
  return Number.isFinite(n) && n > 0 ? n : fallback;
}

function readFirst(files) {
  for (const file of files) {
    try {
      return fs.readFileSync(file, "utf8");
    } catch {
      // try the next location
    }
  }
  return "";
}

function findRepoRoot(start) {
  if (process.env.GITHUB_WORKSPACE) {
    return path.resolve(process.env.GITHUB_WORKSPACE);
  }
  let dir = start;
  for (;;) {
    if (fs.existsSync(path.join(dir, ".git"))) {
      return dir;
    }
    const parent = path.dirname(dir);
    if (parent === dir) {
      return start;
    }
    dir = parent;
  }
}

function patternToRegExp(pattern) {
  let p = pattern.endsWith("/") ? pattern.slice(0, -1) : pattern;
  const anchored = p.startsWith("/") || p.includes("/");
  p = p.replace(/^\//, "");
  let source = "";
  for (let i = 0; i < p.length; i++) {
    const c = p[i];
    if (c === "*") {
      if (p[i + 1] === "*") {
        if (p[i + 2] === "/") {
          source += "(?:.*/)?";
          i += 2;
        } else {
          source += ".*";
          i += 1;
        }
      } else {
        source += "[^/]*";
      }
    } else if (c === "?") {
      source += "[^/]";
    } else {
      source += c.replace(/[.+^${}()|[\]\\]/g, "\\$&");
    }
  }
  return new RegExp(`${anchored ? "^" : "^(?:.*/)?"}${source}(?:/.*)?$`);
}

function parseCodeowners(text) {
  const rules = [];
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.replace(/(^|\s)#.*$/, "").trim();
    if (!line) {
      continue;
    }
    const [pattern, ...owners] = line.split(/\s+/);
    rules.push({ regExp: patternToRegExp(pattern), owners });
  }
  return rules;
}

function ownersFor(rules, filePath) {
  let owners = [];
  for (const rule of rules) {
    if (rule.regExp.test(filePath)) {
      owners = rule.owners;
    }
  }
  return owners;
}

function parseEnvValues(text) {
  const values = [];
  for (const raw of text.split(/\r?\n/)) {
    const match = raw.trim().match(/^(?:export\s+)?[A-Za-z_][\w.-]*\s*=\s*(.*)$/);
    if (!match) {
      continue;
    }
    let value = match[1].trim();
    if (value.length >= 2 && /^(["']).*\1$/.test(value)) {
      value = value.slice(1, -1);
    }
    if (value.length >= MIN_REDACTED_VALUE_LENGTH) {
      values.push(value);
    }
  }
  return values;
}

function toAttributes(entries) {
  const attributes = [];
  for (const [key, value] of entries) {
    if (value === undefined || value === null || value === "") {
      continue;
    }
    attributes.push({
      key,
      value: Number.isInteger(value) ? { intValue: String(value) } : { stringValue: String(value) },
    });
  }
  return attributes;
}

class TestObservabilityReporter {
  constructor() {
    this._token = process.env.TESTOBS_TOKEN || "";
    delete process.env.TESTOBS_TOKEN;

    this._endpoint = (process.env.TESTOBS_OTLP_ENDPOINT || "").replace(/\/+$/, "");
    this._instanceId = process.env.TESTOBS_INSTANCE_ID || "";
    this._grafanaImage = process.env.TESTOBS_GRAFANA_IMAGE || "";
    this._grafanaVersion = process.env.TESTOBS_GRAFANA_VERSION || "";
    this._maxRecords = positiveInt(process.env.TESTOBS_MAX_RECORDS, DEFAULT_MAX_RECORDS);
    this._timeoutMs = positiveInt(process.env.TESTOBS_TIMEOUT_MS, DEFAULT_TIMEOUT_MS);

    this._records = [];
    this._dropped = 0;
    this._rules = [];
    this._secrets = this._token ? [this._token] : [];
    this._repoRoot = process.cwd();
    this._playwrightVersion = "";
  }

  printsToStdio() {
    return false;
  }

  onBegin(config) {
    if (!this._token) {
      return;
    }
    try {
      const pluginDir = process.cwd();
      this._repoRoot = findRepoRoot(pluginDir);
      this._playwrightVersion = (config && config.version) || "";
      const root = this._repoRoot;
      this._rules = parseCodeowners(
        readFirst([
          path.join(root, ".github", "CODEOWNERS"),
          path.join(root, "CODEOWNERS"),
          path.join(root, "docs", "CODEOWNERS"),
        ]),
      );
      this._secrets.push(...parseEnvValues(readFirst([path.join(pluginDir, ".env")])));
      this._secrets.sort((a, b) => b.length - a.length);
    } catch {
      this._rules = [];
    }
  }

  onTestEnd(test, result) {
    if (!this._token) {
      return;
    }
    try {
      if (this._records.length >= this._maxRecords) {
        this._dropped++;
        return;
      }
      this._records.push(this._buildRecord(test, result));
    } catch {
      // a record that can't be built is skipped, the run is never affected
    }
  }

  async onEnd() {
    if (!this._token) {
      process.stdout.write("test-observability: no token, skipping\n");
      return;
    }
    const startedAt = Date.now();
    try {
      if (!this._endpoint || !this._instanceId) {
        throw Object.assign(new Error("missing configuration"), { name: "ConfigError" });
      }
      const signal = AbortSignal.timeout(this._timeoutMs);
      for (let i = 0; i < this._records.length; i += BATCH_SIZE) {
        await this._post(this._records.slice(i, i + BATCH_SIZE), signal);
      }
      const seconds = ((Date.now() - startedAt) / 1000).toFixed(1);
      const dropped = this._dropped > 0 ? `, dropped ${this._dropped}` : "";
      process.stdout.write(`test-observability: sent ${this._records.length} records in ${seconds}s${dropped}\n`);
    } catch (error) {
      const reason = error instanceof HttpError ? `HTTP ${error.status}` : (error && error.name) || "Error";
      process.stdout.write(`test-observability: send failed (${reason})\n`);
    }
  }

  _redact(text) {
    let out = text;
    for (const secret of this._secrets) {
      out = out.split(secret).join(REDACTED);
    }
    return out;
  }

  _buildRecord(test, result) {
    const titlePath = test.titlePath();
    const caseName = this._redact(titlePath.slice(3).join(" > "));
    const absoluteFile = test.location.file;
    const relativeFile = path.relative(this._repoRoot, absoluteFile).split(path.sep).join("/");
    const project =
      (typeof test.parent?.project === "function" && test.parent.project()?.name) || titlePath[1] || "";
    const status = STATUS[result.status] || String(result.status);
    const attempt = result.retry + 1;
    const owners = ownersFor(this._rules, relativeFile).join(",");
    const testId = crypto
      .createHash("sha256")
      .update([this._repo(), relativeFile, titlePath.slice(3).join(" > "), project].join("\0"))
      .digest("hex")
      .slice(0, 8);

    let errorMessage = "";
    if (status === "fail") {
      const first = result.error || (result.errors && result.errors[0]);
      const message = (first && (first.message || first.value)) || "";
      errorMessage = this._redact(String(message).replace(ANSI_PATTERN, "")).slice(0, MAX_ERROR_LENGTH);
    }

    return {
      timeUnixNano: (BigInt(new Date(result.startTime).getTime()) * 1000000n).toString(),
      severityText: SEVERITY[status] || "INFO",
      body: { stringValue: this._redact(`${test.title}: ${result.status} (attempt ${attempt})`) },
      attributes: toAttributes([
        ["test.suite.name", path.basename(absoluteFile)],
        ["test.case.name", caseName],
        ["test.case.result.status", status],
        ["code.file.path", relativeFile],
        ["code.line.number", test.location.line],
        ["testobs.project", project],
        ["testobs.expected_status", test.expectedStatus],
        ["testobs.test.id", testId],
        ["testobs.attempt", attempt],
        ["testobs.duration_ms", Math.round(result.duration)],
        ["testobs.owners", owners],
        ["testobs.error.message", errorMessage],
      ]),
    };
  }

  _repo() {
    return process.env.GITHUB_REPOSITORY || path.basename(this._repoRoot);
  }

  _resourceAttributes() {
    const env = process.env;
    const repository = env.GITHUB_REPOSITORY || "";
    const serviceName = repository ? repository.split("/").pop() : path.basename(this._repoRoot);
    const runUrl =
      env.GITHUB_SERVER_URL && repository && env.GITHUB_RUN_ID
        ? `${env.GITHUB_SERVER_URL}/${repository}/actions/runs/${env.GITHUB_RUN_ID}`
        : "";
    const configuration =
      this._grafanaImage || this._grafanaVersion
        ? `grafanaImage=${this._grafanaImage},grafanaVersion=${this._grafanaVersion}`
        : "";
    return toAttributes([
      ["service.name", serviceName],
      ["vcs.repository.name", repository],
      ["vcs.ref.head.name", env.GITHUB_HEAD_REF || env.GITHUB_REF_NAME],
      ["vcs.ref.head.revision", env.GITHUB_SHA],
      ["cicd.pipeline.run.id", env.GITHUB_RUN_ID],
      ["testobs.run.attempt", env.GITHUB_RUN_ATTEMPT],
      ["cicd.pipeline.run.url.full", runUrl],
      ["testobs.event", env.GITHUB_EVENT_NAME],
      ["testobs.actor", env.GITHUB_ACTOR],
      ["testobs.job", env.GITHUB_JOB],
      ["testobs.framework", "playwright"],
      ["testobs.framework.version", this._playwrightVersion],
      ["testobs.configuration", configuration],
      ["testobs.source", "plugin-ci-workflows"],
    ]);
  }

  async _post(records, signal) {
    signal.throwIfAborted();
    const payload = {
      resourceLogs: [
        {
          resource: { attributes: this._resourceAttributes() },
          scopeLogs: [{ scope: { name: "plugin-ci-workflows/test-observability" }, logRecords: records }],
        },
      ],
    };
    const response = await fetch(`${this._endpoint}/v1/logs`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Content-Encoding": "gzip",
        Authorization: `Basic ${Buffer.from(`${this._instanceId}:${this._token}`).toString("base64")}`,
      },
      body: zlib.gzipSync(JSON.stringify(payload)),
      signal,
    });
    await response.body?.cancel().catch(() => {});
    if (!response.ok) {
      throw new HttpError(response.status);
    }
  }
}

module.exports = TestObservabilityReporter;
