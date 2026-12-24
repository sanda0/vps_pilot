// Runs a released hub and agent against the ones built from this checkout, in
// both directions, and uses every feature that goes over the agent protocol.
// Usage: node compat.mjs OLD_HUB OLD_AGENT NEW_HUB NEW_AGENT (see run.sh)
import assert from "node:assert/strict";
import { readFileSync, rmSync } from "node:fs";
import { join } from "node:path";
import { World, running, stop, tmp, until } from "./world.mjs";

const [oldHub, oldAgent, newHub, newAgent] = process.argv.slice(2);
assert(newAgent, "usage: compat.mjs OLD_HUB OLD_AGENT NEW_HUB NEW_AGENT");

// Each check gets the world and its "app" project.
const checks = {
  async metrics(w) {
    const now = Date.now() / 1000;
    await until("new metrics", async () => (await w.get("/nodes")).some((n) => n.id === w.node.id && n.last_seen >= now));
  },

  async "project config"(w, app) {
    assert.deepEqual(app.commands.map((c) => c.name), ["hello", "wait"]);
    assert.equal(app.cron[0].schedule, "* * * * *");
    assert.equal(app.backups.local_dir, "../../backups");
  },

  async "scan settings and rescan"(w) {
    const scan = `/nodes/${w.node.id}/project-settings`;
    await w.api("PUT", scan, { auto_scan: false, scan_interval: 3600 });
    assert.equal((await w.get(scan)).auto_scan, false);
    w.addProject("added-later");
    await w.api("POST", `/nodes/${w.node.id}/rescan-projects`);
    await w.project("added-later");
  },

  async "run a command"(w, app) {
    const { id } = (await w.api("POST", `/projects/${app.id}/runs`, { command: "hello" })).data;
    const { run, output } = await finished(w, id);
    assert.equal(run.status, "exited", run.error);
    assert.equal(run.exit_code, 0);
    assert.match(JSON.stringify(output), /hello from the agent/);
  },

  async "cancel a command"(w, app) {
    const { id } = (await w.api("POST", `/projects/${app.id}/runs`, { command: "wait" })).data;
    await w.api("POST", `/runs/${id}/cancel`);
    assert.equal((await finished(w, id)).run.status, "cancelled");
  },

  async "read a log"(w, app) {
    const { files } = await w.get(`/projects/${app.id}/logs`);
    assert.deepEqual(files.map((f) => f.path), ["logs/app.log"]);
    const log = await w.readLog(app.id, files[0].path);
    assert.match(log, /first line\\nlast line/);
    assert.match(log, /"reason":"done"/);
  },

  async "back up"(w, app) {
    const { id } = (await w.api("POST", `/projects/${app.id}/backups`)).data;
    const run = await until("the backup", async () =>
      (await w.get(`/projects/${app.id}/backups`)).find((r) => r.id === id && r.status !== "running"));
    assert.equal(run.status, "ok", run.error);
    assert(run.size > 0);
  },

  async "cron job"(w, app) {
    const now = Date.now() / 1000;
    const run = await until("a cron run", async () =>
      (await w.get(`/projects/${app.id}/cron/runs?command=hello`)).find((r) => r.scheduled_at >= now), 80);
    assert.equal(run.status, "exited", run.error);
    assert.match(run.output, /hello from the agent/);
  },

  async services(w) {
    const list = await until("services", async () => {
      const list = await w.api("GET", `/nodes/${w.node.id}/services`);
      return (list.supported === false || list.data.length > 0) && list;
    });
    if (!list.supported) return "skipped: no systemd here";
  },
};

function finished(w, id) {
  return until(`run ${id}`, async () => {
    const got = await w.get(`/runs/${id}`);
    return got.run.status !== "running" && got;
  });
}

async function checkAll(w) {
  const app = await w.project("app");
  const failed = [];
  await Promise.all(Object.entries(checks).map(async ([name, check]) => {
    try {
      const note = await check(w, app);
      console.log(`ok    ${w.name}: ${name}${note ? ` (${note})` : ""}`);
    } catch (err) {
      failed.push(name);
      console.log(`FAIL  ${w.name}: ${name}: ${err.message}`);
    }
  }));
  if (failed.length) throw new Error(`failed: ${failed.join(", ")}`);
}

// A revoked agent must stop instead of retrying: exit code 3.
async function revoke(w) {
  await w.api("DELETE", `/nodes/${w.node.id}/key`);
  const code = await Promise.race([w.agent.exited, until("the revoked agent to stop", () => false)]);
  assert.equal(code, 3, "exit code of a revoked agent");
  console.log(`ok    ${w.name}: revoke`);
}

const scenarios = {
  // How people upgrade: the hub first, on its existing data, with the old
  // agent still running, and the agent some time later.
  async "upgraded hub"(w) {
    await w.startHub(oldHub);
    await w.login(oldHub);
    await w.startAgent(oldAgent, { enroll: true });
    const { id } = w.node;
    await stop(w.hub);
    await w.startHub(newHub);
    await until("the old agent to reconnect", async () => (await w.get("/nodes")).some((n) => n.id === id && n.online));
    await checkAll(w);

    await stop(w.agent);
    await w.startAgent(newAgent, { enroll: false });
    assert.equal(w.node.id, id, "the upgraded agent is still the same node");
    console.log(`ok    ${w.name}: upgraded agent keeps its enrollment`);
  },

  async "new hub, old agent"(w) {
    await w.startHub(newHub);
    await w.login(newHub);
    await w.startAgent(oldAgent, { enroll: true });
    await checkAll(w);
    await revoke(w);
  },

  async "old hub, new agent"(w) {
    await w.startHub(oldHub);
    await w.login(oldHub);
    await w.startAgent(newAgent, { enroll: true });
    await checkAll(w);
    await revoke(w);
  },
};

let port = Number(process.env.COMPAT_PORT ?? 18200);
const results = await Promise.all(Object.entries(scenarios).map(async ([name, scenario]) => {
  const w = new World(name, port);
  port += 2;
  try {
    await scenario(w);
    return true;
  } catch (err) {
    console.log(`FAIL  ${name}: ${err.message}`);
    for (const log of ["hub.log", "agent.log"]) {
      let text = "";
      try { text = readFileSync(join(w.dir, log), "utf8"); } catch {}
      console.log(`--- ${name}: end of ${log}\n${text.split("\n").slice(-25).join("\n")}`);
    }
    return false;
  }
}));
await Promise.all([...running].map(stop));
rmSync(tmp, { recursive: true, force: true });
process.exit(results.every(Boolean) ? 0 : 1);
