// Starts a hub and an agent from given binaries, for compat.mjs. Everything
// they write stays in a temporary directory.
import assert from "node:assert/strict";
import { spawn, spawnSync } from "node:child_process";
import { appendFileSync, mkdirSync, mkdtempSync, openSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

export const tmp = mkdtempSync(join(tmpdir(), "vps-pilot-compat-"));
export const running = new Set();
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// until calls check every half second until it returns something truthy.
export async function until(what, check, seconds = 20) {
  const end = Date.now() + seconds * 1000;
  let last;
  while (Date.now() < end) {
    try {
      const value = await check();
      if (value) return value;
    } catch (err) {
      last = err;
    }
    await sleep(500);
  }
  throw new Error(`timed out waiting for ${what}${last ? `: ${last.message}` : ""}`);
}

function start(bin, args, env, log) {
  const out = openSync(log, "a");
  const child = spawn(bin, args, { env: { PATH: process.env.PATH, ...env }, cwd: tmp, stdio: ["ignore", out, out] });
  running.add(child);
  child.exited = new Promise((resolve) => child.on("exit", (code) => (running.delete(child), resolve(code))));
  child.on("error", (err) => appendFileSync(log, `${err}\n`));
  return child;
}

// Agents before v0.10.0 can miss SIGTERM if their connection ends at the same
// moment, so don't wait forever.
export async function stop(child) {
  child.kill();
  const timer = setTimeout(() => {
    console.log(`note  ${child.spawnfile} ignored SIGTERM, killing it`);
    child.kill("SIGKILL");
  }, 5000);
  await child.exited;
  clearTimeout(timer);
}

// World is one hub's data directory and one server with a project.
export class World {
  constructor(name, port) {
    this.name = name;
    this.dir = join(tmp, name.replace(/\W+/g, "-"));
    this.app = join(this.dir, "projects/app");
    this.url = `127.0.0.1:${port}`;
    this.agentPort = port + 1;
    this.hubEnv = { DB_PATH: join(this.dir, "data"), TOKEN_SECRET: "compatibility-test-only" };
    mkdirSync(join(this.app, "logs"), { recursive: true });
    writeFileSync(join(this.app, "logs/app.log"), "first line\nlast line\n");
    this.addProject("app", {
      commands: [
        { name: "hello", command: "echo hello from the agent" },
        { name: "wait", command: "sleep 60" },
      ],
      cron: [{ command: "hello", schedule: "* * * * *" }],
      logs: ["logs"],
      backups: { dir: ["logs"], local_dir: "../../backups" },
    });
  }

  addProject(name, config = {}) {
    const dir = join(this.dir, "projects", name);
    mkdirSync(dir, { recursive: true });
    writeFileSync(join(dir, "config.vpspilot.json"), JSON.stringify({ name, ...config }), { mode: 0o644 });
  }

  async startHub(bin) {
    const args = ["-host", "127.0.0.1", "-port", this.url.split(":")[1], "-agent-port", `${this.agentPort}`];
    this.hub = start(bin, args, this.hubEnv, join(this.dir, "hub.log"));
    await until("the hub", async () => (await fetch(`http://${this.url}/api/v1/profile`)).status === 401);
  }

  async login(bin) {
    const login = { email: "ops@example.com", password: "longenough" };
    const input = `${login.email}\n${login.password}\n`;
    const made = spawnSync(bin, ["-create-superuser"], { env: this.hubEnv, cwd: tmp, input, encoding: "utf8" });
    assert.match(made.stdout, /User created/, made.stdout + made.stderr);
    const res = await fetch(`http://${this.url}/api/v1/auth/login`, { method: "POST", body: JSON.stringify(login) });
    assert.equal(res.status, 200, "login");
    this.cookie = res.headers.get("set-cookie").split(";")[0];
  }

  async api(method, path, body) {
    const init = { method, headers: { Cookie: this.cookie }, body: body && JSON.stringify(body) };
    const res = await fetch(`http://${this.url}/api/v1${path}`, init);
    const text = await res.text();
    assert(res.ok, `${method} ${path}: ${res.status} ${text}`);
    return JSON.parse(text);
  }

  async get(path) {
    return (await this.api("GET", path)).data;
  }

  // Starts the agent, with a new join token unless it has enrolled before.
  async startAgent(bin, { enroll }) {
    const env = { VPS_PILOT_STATE: join(this.dir, "state.json") };
    if (enroll) {
      rmSync(env.VPS_PILOT_STATE, { force: true });
      env.VPS_PILOT_TOKEN = (await this.api("POST", "/nodes/join-tokens", {})).data.token;
    }
    const args = ["--hub", `127.0.0.1:${this.agentPort}`, "--projects-dir", join(this.dir, "projects")];
    this.agent = start(bin, [...args, "--interval", "1", "--backoff", "1"], env, join(this.dir, "agent.log"));
    this.node = await until("the node to be online", async () => {
      const nodes = (await this.get("/nodes")).sort((a, b) => b.id - a.id);
      return nodes[0]?.online && nodes[0];
    });
  }

  project(name) {
    return until(`project ${name}`, async () =>
      (await this.get(`/nodes/${this.node.id}/projects`)).find((p) => p.name === name));
  }

  async readLog(project, file) {
    const url = `ws://${this.url}/api/v1/projects/${project}/logs/ws?file=${encodeURIComponent(file)}`;
    const socket = new WebSocket(url, { headers: { Cookie: this.cookie } });
    const events = [];
    await new Promise((resolve, reject) => {
      socket.onmessage = (msg) => events.push(JSON.parse(msg.data));
      socket.onclose = resolve;
      socket.onerror = () => reject(new Error(`couldn't open the log at ${url}`));
      setTimeout(() => reject(new Error("the log didn't end")), 20_000).unref();
    });
    return JSON.stringify(events);
  }
}
