// The Claude Desktop extension: passes MCP messages between the app (one JSON
// message per line on stdin and stdout) and the hub's /mcp endpoint. The hub
// is stateless and answers in plain JSON, so each message is one POST. Plain
// Node.js without dependencies. stdout carries only MCP; notes go to stderr.
"use strict";

const readline = require("node:readline");

const TIMEOUT_MS = 120_000; // run_command alone may wait 20 s

// The hub's MCP address, from what the user typed: the address of the dashboard
// or any of its pages, with or without https://. The hub is always at the root.
function mcpUrl(input) {
  let text = (input || "").trim();
  if (!/^https?:\/\//i.test(text)) text = `https://${text}`;
  const url = new URL(text);
  if (url.username || url.password) throw new Error("the address must not contain a password");
  return new URL("/mcp", url);
}

// What to tell the user when the hub didn't answer with MCP.
function refusal(res, url) {
  if (res.status === 401) {
    return "The hub refused the API token: it is wrong, expired or revoked. Create a new one in the dashboard under Settings → API tokens.";
  }
  if (res.status >= 300 && res.status < 400) {
    // Not followed: the token must only go to the address the user gave.
    return `${url.origin} redirects to ${res.headers.get("location")}. Set that address in the extension's settings.`;
  }
  return `${url} answered ${res.status} without MCP. Check the address, and that the hub is v0.9.0 or later.`;
}

// Sends one message. Returns the hub's answer, or null if there is none.
async function send(message, { url, token, version }) {
  const headers = {
    "Content-Type": "application/json",
    Accept: "application/json, text/event-stream",
    Authorization: `Bearer ${token}`,
  };
  if (version) headers["MCP-Protocol-Version"] = version;
  let res;
  try {
    res = await fetch(url, {
      method: "POST",
      headers,
      body: JSON.stringify(message),
      redirect: "manual",
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
  } catch (err) {
    throw new Error(`Can't reach the hub at ${url.origin}: ${err.cause?.code || err.cause?.message || err.message}`);
  }
  const body = await res.text();
  if (res.status === 202) return null;
  try {
    const answer = JSON.parse(body);
    if (answer?.jsonrpc === "2.0") return answer;
  } catch {
    // Not JSON: explained below.
  }
  throw new Error(refusal(res, url));
}

function main() {
  const write = (message) => process.stdout.write(`${JSON.stringify(message)}\n`);
  const token = (process.env.VPS_PILOT_TOKEN || "").trim();
  let url;
  try {
    url = mcpUrl(process.env.VPS_PILOT_URL);
  } catch (err) {
    console.error(`The hub address isn't valid: ${err.message}`);
    process.exit(1);
  }
  let version; // agreed on in initialize, then sent with every message

  readline.createInterface({ input: process.stdin }).on("line", async (line) => {
    if (!line.trim()) return;
    let message;
    try {
      message = JSON.parse(line);
    } catch {
      write({ jsonrpc: "2.0", id: null, error: { code: -32700, message: "Parse error" } });
      return;
    }
    try {
      const answer = await send(message, { url, token, version });
      if (message.method === "initialize") version = answer?.result?.protocolVersion;
      if (answer) write(answer);
    } catch (err) {
      console.error(err.message);
      // Notifications have no id and get no answer.
      if (message.id !== undefined) {
        write({ jsonrpc: "2.0", id: message.id, error: { code: -32000, message: err.message } });
      }
    }
  });
}

if (require.main === module) main();

module.exports = { mcpUrl };
