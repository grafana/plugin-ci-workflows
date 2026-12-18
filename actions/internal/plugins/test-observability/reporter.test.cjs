"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const http = require("node:http");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");
const zlib = require("node:zlib");

const Reporter = require("./reporter.cjs");

const TOKEN = "tok-write-token-1";
const ENV_KEYS = [
  "TESTOBS_TOKEN",
  "TESTOBS_OTLP_ENDPOINT",
  "TESTOBS_INSTANCE_ID",
  "TESTOBS_GRAFANA_IMAGE",
  "TESTOBS_GRAFANA_VERSION",
  "TESTOBS_MAX_RECORDS",
  "TESTOBS_TIMEOUT_MS",
  "GITHUB_WORKSPACE",
  "GITHUB_REPOSITORY",
  "GITHUB_HEAD_REF",
  "GITHUB_REF_NAME",
  "GITHUB_SHA",
  "GITHUB_RUN_ID",
  "GITHUB_RUN_ATTEMPT",
  "GITHUB_SERVER_URL",
  "GITHUB_EVENT_NAME",
  "GITHUB_ACTOR",
  "GITHUB_JOB",
];

function useEnv(t, vars) {
  const saved = Object.fromEntries(ENV_KEYS.map((key) => [key, process.env[key]]));
  for (const key of ENV_KEYS) {
    delete process.env[key];
  }
  for (const [key, value] of Object.entries(vars)) {
    if (value !== undefined) {
      process.env[key] = value;
    }
  }
  t.after(() => {
    for (const key of ENV_KEYS) {
      if (saved[key] === undefined) {
        delete process.env[key];
      } else {
        process.env[key] = saved[key];
      }
    }
  });
}

function useCwd(t, dir) {
  const previous = process.cwd();
  process.chdir(dir);
  t.after(() => process.chdir(previous));
}

function makeRepo(t, { codeowners, codeownersPath = ".github/CODEOWNERS", pluginSubdir = "", env } = {}) {
  const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), "testobs-")));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  fs.mkdirSync(path.join(root, ".git"));
  if (codeowners !== undefined) {
    const file = path.join(root, codeownersPath);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, codeowners);
  }
  const pluginDir = path.join(root, pluginSubdir);
  fs.mkdirSync(pluginDir, { recursive: true });
  if (env !== undefined) {
    fs.writeFileSync(path.join(pluginDir, ".env"), env);
  }
  return { root, pluginDir };
}

async function startServer(t, handler = (_req, res) => res.writeHead(200).end("{}")) {
  const requests = [];
  const server = http.createServer((req, res) => {
    const chunks = [];
    req.on("data", (chunk) => chunks.push(chunk));
    req.on("end", () => {
      let body = null;
      try {
        body = JSON.parse(zlib.gunzipSync(Buffer.concat(chunks)).toString());
      } catch {
        // leave null, tests assert on it
      }
      requests.push({ method: req.method, url: req.url, headers: req.headers, body });
      handler(req, res);
    });
  });
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  t.after(() => {
    server.closeAllConnections();
    server.close();
  });
  return { url: `http://127.0.0.1:${server.address().port}`, requests };
}

function fakeTest({ file, line = 1, project = "chromium", describe = [], title = "works", expectedStatus = "passed" }) {
  return {
    title,
    expectedStatus,
    location: { file, line, column: 1 },
    parent: { project: () => ({ name: project }) },
    titlePath: () => ["", project, path.basename(file), ...describe, title],
  };
}

function fakeResult({ status = "passed", retry = 0, startTime = new Date(1700000000123), duration = 10, error } = {}) {
  return { status, retry, startTime, duration, error, errors: error ? [error] : [] };
}

async function captureOutput(fn) {
  const original = process.stdout.write;
  const lines = [];
  process.stdout.write = function (chunk, ...rest) {
    if (typeof chunk === "string" && chunk.startsWith("test-observability:")) {
      lines.push(chunk.trimEnd());
      return true;
    }
    return original.call(process.stdout, chunk, ...rest);
  };
  try {
    return { value: await fn(), lines };
  } finally {
    process.stdout.write = original;
  }
}

const attrs = (list) => Object.fromEntries(list.map(({ key, value }) => [key, value.stringValue ?? value.intValue]));

// runs the reporter the way Playwright does and returns what the server saw
async function run(t, { repo, server, env = {}, runs, config = { version: "1.59.0" }, cwd = repo?.pluginDir }) {
  useEnv(t, {
    TESTOBS_TOKEN: TOKEN,
    TESTOBS_OTLP_ENDPOINT: server ? `${server.url}/otlp` : undefined,
    TESTOBS_INSTANCE_ID: "71159",
    ...env,
  });
  if (cwd) {
    useCwd(t, cwd);
  }
  const reporter = new Reporter();
  const startedAt = Date.now();
  const { value, lines } = await captureOutput(async () => {
    reporter.onBegin(config);
    for (const [testCase, result] of runs) {
      reporter.onTestEnd(testCase, result);
    }
    return reporter.onEnd({ status: "passed" });
  });
  const requests = server ? server.requests : [];
  const records = requests.flatMap((r) => r.body?.resourceLogs[0].scopeLogs[0].logRecords ?? []);
  return { reporter, returned: value, output: lines, requests, records, elapsedMs: Date.now() - startedAt };
}

async function ownersOf(t, codeowners, relativeFile, options = {}) {
  const repo = makeRepo(t, { codeowners, ...options });
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file: path.join(repo.root, relativeFile) }), fakeResult()]],
  });
  assert.equal(records.length, 1);
  return attrs(records[0].attributes)["testobs.owners"] ?? "";
}

test("a passing test becomes one record with all fields", async (t) => {
  const repo = makeRepo(t, { codeowners: "* @grafana/default\n/e2e/ @grafana/team-a @grafana/team-b\n" });
  const server = await startServer(t);
  const file = path.join(repo.root, "e2e", "login.spec.ts");
  const { records, output, returned } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file, line: 12, describe: ["Login"], title: "shows form" }), fakeResult({ duration: 1234 })]],
  });

  assert.equal(records.length, 1);
  const [record] = records;
  assert.equal(record.timeUnixNano, "1700000000123000000");
  assert.equal(record.severityText, "INFO");
  assert.equal(record.body.stringValue, "shows form: passed (attempt 1)");
  const a = attrs(record.attributes);
  assert.equal(a["test.suite.name"], "login.spec.ts");
  assert.equal(a["test.case.name"], "Login > shows form");
  assert.equal(a["test.case.result.status"], "pass");
  assert.equal(a["code.file.path"], "e2e/login.spec.ts");
  assert.equal(a["code.line.number"], "12");
  assert.equal(a["testobs.project"], "chromium");
  assert.equal(a["testobs.expected_status"], "passed");
  assert.match(a["testobs.test.id"], /^[0-9a-f]{8}$/);
  assert.equal(a["testobs.attempt"], "1");
  assert.equal(a["testobs.duration_ms"], "1234");
  assert.equal(a["testobs.owners"], "@grafana/team-a,@grafana/team-b");
  assert.equal(a["testobs.error.message"], undefined);
  assert.equal(returned, undefined);
  assert.match(output[0], /^test-observability: sent 1 records in \d+\.\ds$/);
});

test("a fail then pass gives two records with attempts 1 and 2", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "a.spec.ts");
  const testCase = fakeTest({ file });
  const { records } = await run(t, {
    repo,
    server,
    runs: [
      [testCase, fakeResult({ status: "failed", retry: 0, error: { message: "\u001b[31mboom\u001b[39m" } })],
      [testCase, fakeResult({ status: "passed", retry: 1 })],
    ],
  });

  assert.equal(records.length, 2);
  const [first, second] = records.map((r) => attrs(r.attributes));
  assert.equal(records[0].severityText, "ERROR");
  assert.equal(first["test.case.result.status"], "fail");
  assert.equal(first["testobs.attempt"], "1");
  assert.equal(first["testobs.error.message"], "boom");
  assert.equal(second["test.case.result.status"], "pass");
  assert.equal(second["testobs.attempt"], "2");
  assert.equal(second["testobs.error.message"], undefined);
  assert.equal(first["testobs.test.id"], second["testobs.test.id"]);
});

test("a skipped test is a warning record", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult({ status: "skipped" })]],
  });
  assert.equal(records[0].severityText, "WARN");
  assert.equal(attrs(records[0].attributes)["test.case.result.status"], "skip");
});

test("statuses map to pass, fail, skip and interrupted", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "a.spec.ts");
  const statuses = ["passed", "failed", "timedOut", "skipped", "interrupted"];
  const { records } = await run(t, {
    repo,
    server,
    runs: statuses.map((status) => [fakeTest({ file }), fakeResult({ status })]),
  });
  assert.deepEqual(
    records.map((r) => attrs(r.attributes)["test.case.result.status"]),
    ["pass", "fail", "fail", "skip", "interrupted"],
  );
});

test("the test id depends on the project and is stable otherwise", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "a.spec.ts");
  const { records } = await run(t, {
    repo,
    server,
    runs: [
      [fakeTest({ file, project: "chromium" }), fakeResult()],
      [fakeTest({ file, project: "chromium" }), fakeResult()],
      [fakeTest({ file, project: "firefox" }), fakeResult()],
    ],
  });
  const ids = records.map((r) => attrs(r.attributes)["testobs.test.id"]);
  assert.equal(ids[0], ids[1]);
  assert.notEqual(ids[0], ids[2]);
});

test("setup project files under node_modules are kept", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "node_modules", "@grafana", "plugin-e2e", "dist", "auth.js");
  const { records } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file, project: "auth", title: "authenticate" }), fakeResult()]],
  });
  const a = attrs(records[0].attributes);
  assert.equal(a["code.file.path"], "node_modules/@grafana/plugin-e2e/dist/auth.js");
  assert.equal(a["testobs.project"], "auth");
});

test("long errors are cut to 1000 characters", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    runs: [
      [
        fakeTest({ file: path.join(repo.root, "a.spec.ts") }),
        fakeResult({ status: "failed", error: { message: "x".repeat(5000) } }),
      ],
    ],
  });
  assert.equal(attrs(records[0].attributes)["testobs.error.message"].length, 1000);
});

test("the token and .env values are redacted, short values are not", async (t) => {
  const repo = makeRepo(t, { env: 'API_KEY=supersecretvalue123\nQUOTED="another-secret-value"\nSHORT=abc\n' });
  const server = await startServer(t);
  const message = `bad: supersecretvalue123 another-secret-value abc ${TOKEN}`;
  const { records } = await run(t, {
    repo,
    server,
    // the config file lives elsewhere, .env is read from the plugin folder
    config: { version: "1.59.0", configFile: "/somewhere/else/playwright.config.ts" },
    runs: [
      [
        fakeTest({ file: path.join(repo.root, "a.spec.ts"), title: `uses ${TOKEN}` }),
        fakeResult({ status: "failed", error: { message } }),
      ],
    ],
  });

  const a = attrs(records[0].attributes);
  assert.equal(a["testobs.error.message"], "bad: [redacted] [redacted] abc [redacted]");
  assert.equal(records[0].body.stringValue, "uses [redacted]: failed (attempt 1)");
  assert.equal(a["test.case.name"], "uses [redacted]");
  const sent = JSON.stringify(records);
  for (const secret of [TOKEN, "supersecretvalue123", "another-secret-value"]) {
    assert.ok(!sent.includes(secret), `${secret} must not be sent`);
  }
});

test("CODEOWNERS patterns", async (t) => {
  const cases = [
    { codeowners: "* @a\n", file: "src/x.ts", expected: "@a" },
    { codeowners: "*.ts @ts\n", file: "deep/dir/x.ts", expected: "@ts" },
    { codeowners: "*.ts @ts\n", file: "deep/dir/x.js", expected: "" },
    { codeowners: "docs/ @docs\n", file: "docs/a/b.md", expected: "@docs" },
    { codeowners: "docs/ @docs\n", file: "other/docs/a.md", expected: "@docs" },
    { codeowners: "/docs/ @docs\n", file: "docs/a.md", expected: "@docs" },
    { codeowners: "/docs/ @docs\n", file: "other/docs/a.md", expected: "" },
    { codeowners: "src/** @src\n", file: "src/a/b.ts", expected: "@src" },
    { codeowners: "src/** @src\n", file: "lib/a.ts", expected: "" },
    { codeowners: "**/name.ts @n\n", file: "a/b/name.ts", expected: "@n" },
    { codeowners: "**/name.ts @n\n", file: "name.ts", expected: "@n" },
    { codeowners: "# comment\n\n* @a # trailing\n", file: "x.ts", expected: "@a" },
    { codeowners: "* @a\n/e2e/ @b @c\n", file: "e2e/x.ts", expected: "@b,@c" },
    { codeowners: "/e2e/ @b @c\n* @a\n", file: "e2e/x.ts", expected: "@a" },
    { codeowners: "* @a\n/e2e/\n", file: "e2e/x.ts", expected: "" },
    { codeowners: "[[[ ((( @@@\n", file: "x.ts", expected: "" },
  ];
  for (const tc of cases) {
    await t.test(`${JSON.stringify(tc.codeowners)} matches ${tc.file}`, async (st) => {
      assert.equal(await ownersOf(st, tc.codeowners, tc.file), tc.expected);
    });
  }
});

test("CODEOWNERS is read from .github, the root or docs, in that order", async (t) => {
  await t.test("docs", async (st) => {
    assert.equal(await ownersOf(st, "* @docs\n", "x.ts", { codeownersPath: "docs/CODEOWNERS" }), "@docs");
  });
  await t.test("root", async (st) => {
    assert.equal(await ownersOf(st, "* @root\n", "x.ts", { codeownersPath: "CODEOWNERS" }), "@root");
  });
  await t.test("github wins over root", async (st) => {
    const repo = makeRepo(st, { codeowners: "* @github\n" });
    fs.writeFileSync(path.join(repo.root, "CODEOWNERS"), "* @root\n");
    const server = await startServer(st);
    const { records } = await run(st, {
      repo,
      server,
      runs: [[fakeTest({ file: path.join(repo.root, "x.ts") }), fakeResult()]],
    });
    assert.equal(attrs(records[0].attributes)["testobs.owners"], "@github");
  });
});

test("a plugin in a subfolder matches CODEOWNERS from the repo root, found by walking up to .git", async (t) => {
  const repo = makeRepo(t, {
    codeowners: "* @repo\n/plugins/app/ @grafana/app-team\n",
    pluginSubdir: "plugins/app",
  });
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file: path.join(repo.pluginDir, "tests", "a.spec.ts") }), fakeResult()]],
  });
  const a = attrs(records[0].attributes);
  assert.equal(a["code.file.path"], "plugins/app/tests/a.spec.ts");
  assert.equal(a["testobs.owners"], "@grafana/app-team");
});

test("GITHUB_WORKSPACE decides the repo root when set", async (t) => {
  const repo = makeRepo(t, { codeowners: "/plugins/app/ @grafana/app-team\n", pluginSubdir: "plugins/app" });
  fs.rmSync(path.join(repo.root, ".git"), { recursive: true });
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    env: { GITHUB_WORKSPACE: repo.root },
    runs: [[fakeTest({ file: path.join(repo.pluginDir, "a.spec.ts") }), fakeResult()]],
  });
  assert.equal(attrs(records[0].attributes)["testobs.owners"], "@grafana/app-team");
});

test("the OTLP request is gzipped JSON with Basic auth and resource attributes", async (t) => {
  const repo = makeRepo(t, { pluginSubdir: "plugins/app" });
  const server = await startServer(t);
  const { requests } = await run(t, {
    repo,
    server,
    env: {
      GITHUB_WORKSPACE: repo.root,
      GITHUB_REPOSITORY: "grafana/my-plugin",
      GITHUB_REF_NAME: "main",
      GITHUB_SHA: "abc123",
      GITHUB_RUN_ID: "42",
      GITHUB_RUN_ATTEMPT: "2",
      GITHUB_SERVER_URL: "https://github.com",
      GITHUB_EVENT_NAME: "pull_request",
      GITHUB_ACTOR: "renovate-sh-app[bot]",
      GITHUB_JOB: "playwright-tests",
      TESTOBS_GRAFANA_IMAGE: "grafana",
      TESTOBS_GRAFANA_VERSION: "12.1.0",
    },
    runs: [[fakeTest({ file: path.join(repo.pluginDir, "a.spec.ts") }), fakeResult()]],
  });

  assert.equal(requests.length, 1);
  const [request] = requests;
  assert.equal(request.method, "POST");
  assert.equal(request.url, "/otlp/v1/logs");
  assert.equal(request.headers["content-type"], "application/json");
  assert.equal(request.headers["content-encoding"], "gzip");
  assert.equal(
    request.headers.authorization,
    `Basic ${Buffer.from(`71159:${TOKEN}`).toString("base64")}`,
  );
  const resource = attrs(request.body.resourceLogs[0].resource.attributes);
  assert.deepEqual(resource, {
    "service.name": "my-plugin",
    "vcs.repository.name": "grafana/my-plugin",
    "vcs.ref.head.name": "main",
    "vcs.ref.head.revision": "abc123",
    "cicd.pipeline.run.id": "42",
    "testobs.run.attempt": "2",
    "cicd.pipeline.run.url.full": "https://github.com/grafana/my-plugin/actions/runs/42",
    "testobs.event": "pull_request",
    "testobs.actor": "renovate-sh-app[bot]",
    "testobs.job": "playwright-tests",
    "testobs.framework": "playwright",
    "testobs.framework.version": "1.59.0",
    "testobs.configuration": "grafanaImage=grafana,grafanaVersion=12.1.0",
    "testobs.source": "plugin-ci-workflows",
  });
});

test("the head ref wins over the ref name and a local run names the service after the repo folder", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const { requests } = await run(t, {
    repo,
    server,
    env: { GITHUB_HEAD_REF: "feature", GITHUB_REF_NAME: "123/merge" },
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  const resource = attrs(requests[0].body.resourceLogs[0].resource.attributes);
  assert.equal(resource["vcs.ref.head.name"], "feature");
  assert.equal(resource["service.name"], path.basename(repo.root));
});

test("records are sent in batches of 500", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "a.spec.ts");
  const runs = Array.from({ length: 1203 }, (_, i) => [fakeTest({ file, title: `t${i}` }), fakeResult()]);
  const { requests, records, output } = await run(t, { repo, server, runs });

  assert.deepEqual(
    requests.map((r) => r.body.resourceLogs[0].scopeLogs[0].logRecords.length),
    [500, 500, 203],
  );
  assert.equal(attrs(records[0].attributes)["test.case.name"], "t0");
  assert.equal(attrs(records[1202].attributes)["test.case.name"], "t1202");
  assert.match(output[0], /sent 1203 records/);
});

test("records over the cap are dropped and counted", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const file = path.join(repo.root, "a.spec.ts");
  const { records, output } = await run(t, {
    repo,
    server,
    env: { TESTOBS_MAX_RECORDS: "3" },
    runs: Array.from({ length: 5 }, () => [fakeTest({ file }), fakeResult()]),
  });
  assert.equal(records.length, 3);
  assert.match(output[0], /^test-observability: sent 3 records in \d+\.\ds, dropped 2$/);
});

test("one deadline covers all batches", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t, (_req, res) => {
    setTimeout(() => res.writeHead(200).end("{}"), 300);
  });
  const file = path.join(repo.root, "a.spec.ts");
  const { requests, output, elapsedMs } = await run(t, {
    repo,
    server,
    env: { TESTOBS_TIMEOUT_MS: "500", TESTOBS_MAX_RECORDS: "100000" },
    // 6 batches at 300ms each would take 1.8s without a shared deadline
    runs: Array.from({ length: 3000 }, () => [fakeTest({ file }), fakeResult()]),
  });
  assert.ok(requests.length < 6, `expected the deadline to stop sending, got ${requests.length} requests`);
  assert.ok(elapsedMs < 1500, `expected to stop near 500ms, took ${elapsedMs}ms`);
  assert.deepEqual(output, ["test-observability: send failed (TimeoutError)"]);
});

test("without a token nothing is sent and the variable is gone", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const { requests, output, reporter } = await run(t, {
    repo,
    server,
    env: { TESTOBS_TOKEN: undefined },
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.equal(requests.length, 0);
  assert.equal(process.env.TESTOBS_TOKEN, undefined);
  assert.deepEqual(output, ["test-observability: no token, skipping"]);
  assert.equal(reporter.printsToStdio(), false);
});

test("the token is removed from the environment when the reporter is created", async (t) => {
  useEnv(t, { TESTOBS_TOKEN: TOKEN });
  new Reporter();
  assert.equal(process.env.TESTOBS_TOKEN, undefined);
});

test("a server error is reported and never thrown", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t, (_req, res) => res.writeHead(500).end("nope"));
  const { output, returned } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.equal(returned, undefined);
  assert.deepEqual(output, ["test-observability: send failed (HTTP 500)"]);
});

test("a server that hangs is cut off at the timeout", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t, () => {});
  const { output, elapsedMs } = await run(t, {
    repo,
    server,
    env: { TESTOBS_TIMEOUT_MS: "200" },
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.ok(elapsedMs < 2000, `took ${elapsedMs}ms`);
  assert.deepEqual(output, ["test-observability: send failed (TimeoutError)"]);
});

test("an unreachable server is reported and never thrown", async (t) => {
  const repo = makeRepo(t);
  const unusedPort = await new Promise((resolve) => {
    const probe = http.createServer().listen(0, "127.0.0.1", () => {
      const { port } = probe.address();
      probe.close(() => resolve(port));
    });
  });
  const { output } = await run(t, {
    repo,
    server: { url: `http://127.0.0.1:${unusedPort}`, requests: [] },
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.equal(output.length, 1);
  assert.match(output[0], /^test-observability: send failed \(\w+\)$/);
});

test("the token never shows up in the output", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t, (_req, res) => res.writeHead(401).end(TOKEN));
  const { output } = await run(t, {
    repo,
    server,
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.ok(output.every((line) => !line.includes(TOKEN)));
});

test("missing endpoint settings are reported and never thrown", async (t) => {
  const repo = makeRepo(t);
  const { output } = await run(t, {
    repo,
    env: { TESTOBS_OTLP_ENDPOINT: undefined },
    runs: [[fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()]],
  });
  assert.deepEqual(output, ["test-observability: send failed (ConfigError)"]);
});

test("a malformed test object is skipped and the others are still sent", async (t) => {
  const repo = makeRepo(t);
  const server = await startServer(t);
  const { records } = await run(t, {
    repo,
    server,
    runs: [
      [{}, fakeResult()],
      [fakeTest({ file: path.join(repo.root, "a.spec.ts") }), fakeResult()],
    ],
  });
  assert.equal(records.length, 1);
});
