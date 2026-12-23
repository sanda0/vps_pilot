"use strict";

const { test } = require("node:test");
const assert = require("node:assert");
const { mcpUrl } = require("../server/index.js");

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
