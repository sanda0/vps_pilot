// Regression test: the dashboard must not ship the Vite template's title or icon.
import { test } from "node:test";
import assert from "node:assert/strict";
import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const clientDir = join(dirname(fileURLToPath(import.meta.url)), "..");
const html = readFileSync(join(clientDir, "index.html"), "utf8");

test("page title is VPS Pilot", () => {
  const m = html.match(/<title>([^<]*)<\/title>/);
  assert.ok(m, "index.html has no <title>");
  assert.equal(m[1], "VPS Pilot");
});

test("favicon links to public/favicon.svg", () => {
  assert.match(html, /<link rel="icon" type="image\/svg\+xml" href="\/favicon\.svg" \/>/);
  assert.ok(existsSync(join(clientDir, "public", "favicon.svg")), "public/favicon.svg is missing");
});

test("Vite template icon is removed", () => {
  assert.equal(existsSync(join(clientDir, "public", "vite.svg")), false);
});
