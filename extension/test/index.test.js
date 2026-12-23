"use strict";

const { test } = require("node:test");
const assert = require("node:assert");
const http = require("node:http");
const path = require("node:path");
const { spawn } = require("node:child_process");
const { mcpUrl } = require("../server/index.js");

const SCRIPT = path.join(__dirname, "../server/index.js");

test("the address is accepted the way people write it", () => {
  for (const [input, want] of [
    ["https://hub.example.com", "https://hub.example.com/mcp"],
    [" https://hub.example.com/ ", "https://hub.example.com/mcp"],
    ["https://hub.example.com/mcp/", "https://hub.example.com/mcp"],
    ["hub.example.com", "https://hub.example.com/mcp"],
    ["http://localhost:8080/api-tokens?x=1#y", "http://localhost:8080/mcp"],
    ["http://localhost:8080", "http://localhost:8080/mcp"],
  ]) {
    assert.strictEqual(mcpUrl(input).href, want, input);
  }
  for (const bad of ["", "https://", "https://user:pw@hub.example.com"]) assert.throws(() => mcpUrl(bad), bad);
});

// Runs the extension against a hub that answers with `handler`, sends it
// `lines`, and returns what it wrote to stdout and the requests the hub saw.
async function run(handler, lines) {
  const seen = [];
  const hub = http.createServer((req, res) => {
    let body = "";
    req.on("data", (d) => (body += d));
    req.on("end", () => {
      seen.push({ method: req.method, url: req.url, headers: req.headers, body: JSON.parse(body) });
      handler(JSON.parse(body), res);
    });
  });
  await new Promise((done) => hub.listen(0, "127.0.0.1", done));
  const url = `http://127.0.0.1:${hub.address().port}`;
  const child = spawn(process.execPath, [SCRIPT], { env: { VPS_PILOT_URL: url, VPS_PILOT_TOKEN: " vpspat_x " } });
  let out = "";
  child.stdout.on("data", (d) => (out += d));
  for (const line of lines) {
    child.stdin.write(`${typeof line === "string" ? line : JSON.stringify(line)}\n`);
    await new Promise((done) => setTimeout(done, 150)); // keep the order
  }
  child.stdin.end();
  await new Promise((done) => child.on("close", done));
  hub.close();
  return { seen, out: out.split("\n").filter(Boolean).map((l) => JSON.parse(l)) };
}

const json = (res, status, body, headers = {}) => {
  res.writeHead(status, { "Content-Type": "application/json", ...headers });
  res.end(body === undefined ? "" : JSON.stringify(body));
};

test("messages go to the hub and its answers come back", async () => {
  const { seen, out } = await run(
    (msg, res) => {
      if (msg.id === undefined) return json(res, 202);
      const result = msg.method === "initialize" ? { protocolVersion: "2025-06-18" } : { text: "a\nb → ü" };
      json(res, 200, { jsonrpc: "2.0", id: msg.id, result });
    },
    [
      { jsonrpc: "2.0", id: 0, method: "initialize", params: {} },
      { jsonrpc: "2.0", method: "notifications/initialized" },
      { jsonrpc: "2.0", id: "x", method: "tools/list" },
      "not json",
    ],
  );
  assert.deepStrictEqual(out, [
    { jsonrpc: "2.0", id: 0, result: { protocolVersion: "2025-06-18" } },
    { jsonrpc: "2.0", id: "x", result: { text: "a\nb → ü" } },
    { jsonrpc: "2.0", id: null, error: { code: -32700, message: "Parse error" } },
  ]);
  assert.strictEqual(seen.length, 3);
  for (const r of seen) {
    assert.strictEqual(`${r.method} ${r.url} ${r.headers.authorization}`, "POST /mcp Bearer vpspat_x");
  }
  assert.strictEqual(seen[0].headers["mcp-protocol-version"], undefined);
  assert.strictEqual(seen[2].headers["mcp-protocol-version"], "2025-06-18");
});

test("problems are explained", async () => {
  for (const [name, handler, want] of [
    ["bad token", (_, res) => json(res, 401), /refused the API token/],
    ["redirect", (_, res) => json(res, 301, undefined, { Location: "https://new.example/mcp" }), /redirects to https:\/\/new\.example/],
    ["old hub", (_, res) => json(res, 404, { error: "API endpoint not found" }), /answered 404.*v0\.9\.0/],
    ["not a hub", (_, res) => res.end("<html>"), /answered 200 without MCP/],
    ["no answer", (_, res) => res.destroy(), /Can't reach the hub/],
  ]) {
    const { seen, out } = await run(handler, [
      { jsonrpc: "2.0", id: 1, method: "tools/list" },
      { jsonrpc: "2.0", method: "notifications/initialized" },
    ]);
    assert.strictEqual(out.length, 1, name); // nothing for the notification
    assert.strictEqual(out[0].id, 1, name);
    assert.match(out[0].error.message, want, name);
    assert.strictEqual(seen.length, 2, `${name}: a redirect must not be followed`);
  }
});
