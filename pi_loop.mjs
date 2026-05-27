#!/usr/bin/env node
"use strict";

import fs from "fs";
import path from "path";
import { spawn, execSync } from "child_process";
import { fileURLToPath } from "url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// ── defaults ──────────────────────────────────────────────────────────────
const PROJECT_ROOT = process.cwd();
let tasksFile = "./spec/tasks.jsonl";
let reqsFile = "./spec/requirements.jsonl";
let graphFile = "./spec/graph.jsonl";
let stateFile = "./spec/task_state.jsonl";
let model = "deepseek/deepseek-v4-flash";
let logFile = "/tmp/pi_loop.log";

// ── parse args ────────────────────────────────────────────────────────────
const args = process.argv.slice(2);
for (let i = 0; i < args.length; i++) {
  switch (args[i]) {
    case "--tasks-file":
      tasksFile = args[++i];
      break;
    case "--requirements-file":
      reqsFile = args[++i];
      break;
    case "--graph-file":
      graphFile = args[++i];
      break;
    case "--model":
      model = args[++i];
      break;
    case "--log-file":
      logFile = args[++i];
      break;
    case "-h":
    case "--help":
      console.log(`Usage: ${path.basename(process.argv[1])} [OPTIONS]

Options:
  --tasks-file FILE        Task definitions (default: tasks.jsonl)
  --requirements-file FILE  Requirements (default: requirements.jsonl)
  --graph-file FILE         DAG graph (default: graph.jsonl)
  --model MODEL             Model for pi agent (default: deepseek/deepseek-v4-flash)
  --log-file FILE           Log output (default: /tmp/pi_loop.log)

Executes tasks sequentially following DAG dependency order.
Each task starts a fresh 'pi --model MODEL -p --no-session' session.
On success: appends task_state.jsonl, continues.
On failure: exits. Human reviews, fixes, marks verified in task_state.jsonl, re-runs.`);
      process.exit(0);
    default:
      die(`unknown flag: ${args[i]}`);
  }
}

// ── helpers ───────────────────────────────────────────────────────────────
function die(msg) {
  process.stderr.write(`ERROR: ${msg}\n`);
  process.exit(1);
}
function warn(msg) {
  process.stderr.write(`WARN:  ${msg}\n`);
}
function info(msg) {
  process.stdout.write(`${msg}\n`);
}

const logStream = fs.createWriteStream(logFile, { flags: "a" });
function log(msg) {
  const ts = new Date().toISOString();
  logStream.write(`[${ts}] ${msg}\n`);
}

// ── JSONL helpers ─────────────────────────────────────────────────────────
function readJSONL(filePath) {
  const raw = fs.readFileSync(filePath, "utf8");
  return raw
    .split("\n")
    .map((l) => l.trim())
    .filter((l) => l.length > 0)
    .map((l) => {
      try {
        return JSON.parse(l);
      } catch (e) {
        die(`invalid JSON in ${filePath}: ${l.slice(0, 80)}...`);
      }
    });
}

function appendJSONL(filePath, obj) {
  fs.appendFileSync(filePath, JSON.stringify(obj) + "\n");
}

// ── pre-flight ────────────────────────────────────────────────────────────
log(
  `pi_loop starting: tasks=${tasksFile} reqs=${reqsFile} graph=${graphFile} model=${model}`,
);

// check tools
try {
  execSync("command -v pi", { stdio: "ignore" });
} catch {
  die("pi is required but not installed");
}

// check files exist
for (const f of [tasksFile, reqsFile, graphFile]) {
  if (!fs.existsSync(f)) die(`file not found: ${f}`);
}

// go.mod
if (!fs.existsSync("go.mod")) {
  warn(
    "go.mod not found — first task should create it (expected if TASK-001 creates project skeleton)",
  );
}

// git hygiene
try {
  const trackedDiff = execSync("git diff --stat", { encoding: "utf8" }).trim();
  if (trackedDiff)
    die(
      "git working tree has uncommitted tracked changes — commit or stash before running",
    );
  const stagedDiff = execSync("git diff --cached --stat", {
    encoding: "utf8",
  }).trim();
  if (stagedDiff)
    die("git index has staged changes — commit or unstage before running");
} catch (e) {
  if (e.status !== 0 && e.stderr) die(`git check failed: ${e.stderr.trim()}`);
}

// warn untracked
try {
  const untracked = execSync("git ls-files --others --exclude-standard", {
    encoding: "utf8",
  }).trim();
  if (untracked) {
    warn("untracked files present — task agents may reject dirty state:");
    untracked.split("\n").forEach((f) => process.stderr.write(`  ${f}\n`));
  }
} catch {
  /* ok */
}

// ── load data ─────────────────────────────────────────────────────────────
const tasks = readJSONL(tasksFile);
const requirements = readJSONL(reqsFile);
const graph = readJSONL(graphFile);

log(
  `loaded ${requirements.length} requirements, ${tasks.length} tasks, ${graph.length} graph records`,
);

// build requirement lookup
const reqMap = new Map();
for (const r of requirements) {
  reqMap.set(r.requirement_id, r.requirement_text);
}

// ── DAG validation ────────────────────────────────────────────────────────
// separate nodes and edges
const nodes = graph.filter((r) => r.record_type === "node");
const edges = graph.filter((r) => r.record_type === "edge");

// build node set for edge validation
const nodeSet = new Set(nodes.map((n) => n.node_id));

// validate edge references
for (const e of edges) {
  if (!nodeSet.has(e.from))
    die(`graph edge ${e.from} -> ${e.to} references unknown node: ${e.from}`);
  if (!nodeSet.has(e.to))
    die(`graph edge ${e.from} -> ${e.to} references unknown node: ${e.to}`);
}

// cycle detection: Kahn's algorithm on "unblocks" edges
const unblocksEdges = edges.filter((e) => e.edge_type === "unblocks");
const inDegree = new Map();
const adj = new Map();

for (const n of nodes.map((n) => n.node_id)) {
  inDegree.set(n, 0);
  adj.set(n, []);
}
for (const e of unblocksEdges) {
  adj.get(e.from).push(e.to);
  inDegree.set(e.to, (inDegree.get(e.to) || 0) + 1);
  if (!inDegree.has(e.from)) inDegree.set(e.from, 0);
}

// Kahn's
const queue = [];
for (const [n, deg] of inDegree) {
  if (deg === 0) queue.push(n);
}

let processed = 0;
while (queue.length > 0) {
  const n = queue.shift();
  processed++;
  for (const neighbor of adj.get(n) || []) {
    inDegree.set(neighbor, inDegree.get(neighbor) - 1);
    if (inDegree.get(neighbor) === 0) queue.push(neighbor);
  }
}

const totalDAGNodes = inDegree.size;
if (totalDAGNodes > 0 && processed !== totalDAGNodes) {
  const remaining = totalDAGNodes - processed;
  die(
    `graph.jsonl has ${remaining} node(s) in a dependency cycle (processed ${processed}/${totalDAGNodes})`,
  );
}
log(`DAG validation passed: ${totalDAGNodes} nodes, no cycles`);

// ── load task state ───────────────────────────────────────────────────────
const verified = new Set();
const failed = new Set();

if (fs.existsSync(stateFile)) {
  const stateEntries = readJSONL(stateFile);
  for (const s of stateEntries) {
    if (s.status === "verified") verified.add(s.task_id);
    if (s.status === "failed") failed.add(s.task_id);
  }
  log(`resumed state: ${verified.size} verified, ${failed.size} failed`);
}

// ── log helpers for candidate ─────────────────────────────────────────────
function taskReqs(candidate) {
  const ids = [
    ...(candidate.requirements?.functional_requirements || []),
    ...(candidate.requirements?.architecture_requirements || []),
    ...(candidate.requirements?.quality_requirements || []),
    ...(candidate.requirements?.performance_requirements || []),
    ...(candidate.requirements?.test_requirements || []),
  ];
  return [...new Set(ids)]
    .map((rid) => `  ${rid}: ${reqMap.get(rid) || "(unknown)"}`)
    .join("\n");
}

// ── main loop ─────────────────────────────────────────────────────────────
info("══════════════════════════════════════════════════════════════");
info(
  `  pi_loop: ${tasks.length} tasks  |  model: ${model}  |  log: ${logFile}`,
);
info("══════════════════════════════════════════════════════════════");

const MAX_RETRIES = 3;
const retries = new Map();
let completed = 0;
let givenUp = 0;

function isReady(task) {
  const deps = task.depends_on || [];
  return deps.every((d) => verified.has(d) || retries.get(d) >= MAX_RETRIES);
}

function isRetryable(task) {
  return !verified.has(task.id) && (retries.get(task.id) || 0) < MAX_RETRIES;
}

function getRemaining() {
  return tasks.filter((t) => isRetryable(t)).length;
}

while (true) {
  // find first ready task (topological order by JSONL position)
  const candidate = tasks.find(
    (t) => isRetryable(t) && isReady(t),
  );

  if (!candidate) {
    const pending = tasks.filter((t) => isRetryable(t));
    if (pending.length === 0) {
      info(
        `\n✓ All tasks complete (${completed} verified, ${givenUp} given up)`,
      );
      log(`loop complete: ${completed} verified, ${givenUp} given up`);
      break;
    }
    const blocked = pending.filter((t) => !isReady(t));
    if (blocked.length === pending.length) {
      die(
        `all ${pending.length} pending tasks are blocked — check failed deps or circular dependencies`,
      );
    }
    die(
      `no ready task found but ${pending.length} pending (should not happen)`,
    );
  }

  const tid = candidate.id;
  const title = candidate.title;
  const freshPrompt = candidate.fresh_session_prompt;
  const expectedFiles = [
    ...(candidate.expected_files?.create || []),
    ...(candidate.expected_files?.modify || []),
  ];
  const remaining = getRemaining();
  const reqText = taskReqs(candidate);

  info("");
  info("──────────────────────────────────────────────────────────");
  info(`  TASK:  ${tid} — ${title}`);
  info(`  FILES: ${expectedFiles.join(", ") || "(none)"}`);
  info(`  STATUS: ${remaining} remaining, ${completed} done, ${givenUp} given up`);
  info("──────────────────────────────────────────────────────────");

  log(`=== ${tid}: ${title} ===`);
  log(`expected files: ${expectedFiles.join(", ") || "(none)"}`);
  if (reqText) log(`requirements:\n${reqText}`);

  // ── construct prompt ──────────────────────────────────────────────────
  const prompt = `You are executing a single task from a DAG of implementation tasks.

RULES:
- Read AGENTS.md for project conventions.
- Do NOT read dag-review.md, requirements.jsonl, graph.jsonl, tasks.jsonl, validation.json, or any *.md spec files. All necessary context is in this prompt.
- Implement the task below using ONLY the context provided here.
- All shell commands must complete within 3 minutes. If a command exceeds this timeout, report the failing command, inspect the code for the root cause, fix it, and retry.
- If files from a prior attempt already exist on disk, read them, identify what is correct, fix only what is broken, run tests, and commit. Do not rewrite from scratch.

${freshPrompt}`;

  // ── invoke pi ─────────────────────────────────────────────────────────
  const attempt = (retries.get(tid) || 0) + 1;
  const exitCode = await runPi(prompt, tid, attempt);

  if (exitCode !== 0) {
    info(`  ✗ FAILED (pi exit code: ${exitCode})`);
    log(`${tid}: pi exited with code ${exitCode}`);

    // Auto-commit any partial work so the next retry starts from a clean repo.
    try {
      const dirty = execSync("git status --porcelain", {
        encoding: "utf8",
      }).trim();
      if (dirty) {
        log(`${tid}: auto-committing partial work`);
        execSync("git add -A", { stdio: "ignore" });
        execSync(`git commit -m "WIP: partial ${tid} — timeout or failure"`, {
          stdio: "ignore",
        });
        info("  (partial work auto-committed as WIP — squash later)");
      }
    } catch (e) {
      log(`${tid}: WIP commit failed: ${e.stderr || e.message}`);
    }

    retries.set(tid, attempt);
    if (attempt >= MAX_RETRIES) {
      givenUp++;
      failed.add(tid);
      log(`${tid}: given up after ${MAX_RETRIES} retries`);
    } else {
      log(`${tid}: retry ${attempt}/${MAX_RETRIES}`);
    }
    appendJSONL(stateFile, {
      task_id: tid,
      status: "failed",
      attempt,
      timestamp: new Date().toISOString(),
    });
    if (attempt >= MAX_RETRIES) {
      info("");
      info(`  ✗ GIVEN UP after ${MAX_RETRIES} retries`);
      info(`  Mark as verified manually in ${stateFile} when fixed:`);
      info(`     echo '{"task_id":"${tid}","status":"verified","commit_hash":"<hash>","timestamp":"${new Date().toISOString()}"}' >> ${stateFile}`);
    } else {
      info(`  (auto-retrying, attempt ${attempt}/${MAX_RETRIES})`);
      // Loop continues — task will be picked up again as first ready candidate.
    }
  }

  // ── post-task git check ───────────────────────────────────────────────
  let gitDirty = false;
  try {
    const tdiff = execSync("git diff --stat", { encoding: "utf8" }).trim();
    const sdiff = execSync("git diff --cached --stat", {
      encoding: "utf8",
    }).trim();
    gitDirty = !!(tdiff || sdiff);
  } catch {
    gitDirty = true;
  }

  if (gitDirty) {
    info("  ✗ FAILED (git dirty after pi exit 0)");
    log(`${tid}: git dirty after pi claimed success`);
    try {
      log(execSync("git status --short", { encoding: "utf8" }).trim());
    } catch {}

    // Auto-commit dirty files so next retry starts clean.
    try {
      log(`${tid}: auto-committing dirty state`);
      execSync("git add -A", { stdio: "ignore" });
      execSync(`git commit -m "WIP: dirty fixup ${tid}"`, { stdio: "ignore" });
    } catch (e) {
      log(`${tid}: dirty commit failed: ${e.stderr || e.message}`);
    }

    retries.set(tid, attempt);
    if (attempt >= MAX_RETRIES) {
      givenUp++;
      failed.add(tid);
      log(`${tid}: given up after ${MAX_RETRIES} retries (dirty)`);
      info("");
      info(`  ✗ GIVEN UP after ${MAX_RETRIES} retries`);
      info(`  Mark as verified manually in ${stateFile} when fixed:`);
      info(`     echo '{"task_id":"${tid}","status":"verified","commit_hash":"<hash>","timestamp":"${new Date().toISOString()}"}' >> ${stateFile}`);
    } else {
      log(`${tid}: retry ${attempt}/${MAX_RETRIES} (dirty)`);
      info(`  (auto-retrying, attempt ${attempt}/${MAX_RETRIES})`);
      // Loop continues.
    }
    appendJSONL(stateFile, {
      task_id: tid,
      status: "failed",
      attempt,
      timestamp: new Date().toISOString(),
    });
  }

  // skip success path if dirty (handled above)
  if (!gitDirty) {

  // ── success ───────────────────────────────────────────────────────────
  let commitHash = "unknown";
  try {
    commitHash = execSync("git rev-parse --short HEAD", {
      encoding: "utf8",
    }).trim();
  } catch {}

  completed++;
  verified.add(tid);
  appendJSONL(stateFile, {
    task_id: tid,
    status: "verified",
    commit_hash: commitHash,
    timestamp: new Date().toISOString(),
  });

  info(`  ✓ VERIFIED  (${commitHash})  [${completed}/${tasks.length}]`);
  log(`${tid}: verified, commit=${commitHash}`);
  }
}

// ── run pi as child process ───────────────────────────────────────────────
function runPi(prompt, tid, attempt) {
  const tag = `${tid}/${attempt}`;
  return new Promise((resolve) => {
    const child = spawn("pi", ["--model", model, "--mode", "json", "--no-session"], {
      cwd: PROJECT_ROOT,
      stdio: ["pipe", "pipe", "pipe"],
    });

    child.stdin.write(prompt);
    child.stdin.end();

    let outLen = 0;
    let lineBuf = "";
    let textAcc = ""; // accumulate text_delta chunks

    function flushText() {
      if (textAcc.trim()) {
        logStream.write(`[${tag}] ${textAcc.trim()}\n`);
        textAcc = "";
      }
    }

    function fmtResult(content) {
      if (!content) return "(empty)";
      if (Array.isArray(content)) {
        const texts = content
          .filter((c) => c.type === "text")
          .map((c) => c.text);
        return texts.join("\n").slice(0, 500);
      }
      return String(content).slice(0, 500);
    }

    function handleJSONLine(line) {
      let ev;
      try { ev = JSON.parse(line); } catch { return; }

      switch (ev.type) {
        case "session":
          logStream.write(`[${tag}] [session] id=${ev.id} cwd=${ev.cwd}\n`);
          break;

        case "tool_execution_start":
          flushText();
          logStream.write(`[${tag}] [tool:${ev.toolName}] ${JSON.stringify(ev.args)}\n`);
          break;

        case "tool_execution_end":
          flushText();
          logStream.write(
            `[${tag}] [tool:${ev.toolName}] => ${ev.isError ? "ERROR" : "OK"}: ${fmtResult(ev.result?.content).slice(0, 300)}\n`,
          );
          break;

        case "tool_execution_update":
          // skip streaming partial results (final result is in tool_execution_end)
          break;

        case "message_update": {
          const delta = ev.assistantMessageEvent;
          if (!delta) break;
          if (delta.type === "text_delta") {
            textAcc += delta.delta;
            // flush on newlines to keep log live
            if (textAcc.includes("\n")) {
              const lines = textAcc.split("\n");
              for (let i = 0; i < lines.length - 1; i++) {
                if (lines[i].trim()) logStream.write(`[${tag}] ${lines[i].trim()}\n`);
              }
              textAcc = lines[lines.length - 1];
            }
          } else if (delta.type === "toolcall_start") {
            flushText();
            logStream.write(`[${tag}] [toolcall:${delta.toolName}] ${JSON.stringify(delta.args)}\n`);
          } else if (delta.type === "toolcall_delta" || delta.type === "thinking_delta") {
            // skip verbose streaming deltas
          }
          break;
        }

        case "turn_start":
          flushText();
          logStream.write(`[${tag}] [turn_start]\n`);
          break;

        case "turn_end":
          flushText();
          logStream.write(`[${tag}] [turn_end]\n`);
          break;

        case "agent_start":
          logStream.write(`[${tag}] [agent_start]\n`);
          break;

        case "agent_end":
          flushText();
          logStream.write(`[${tag}] [agent_end]\n`);
          break;

        case "auto_retry_start":
          logStream.write(`[${tag}] [auto_retry] attempt=${ev.attempt}/${ev.maxAttempts} delay=${ev.delayMs}ms: ${ev.errorMessage}\n`);
          break;

        case "auto_retry_end":
          logStream.write(`[${tag}] [auto_retry] ${ev.success ? "recovered" : "FAILED"} attempt=${ev.attempt}${ev.finalError ? ": " + ev.finalError : ""}\n`);
          break;

        case "compaction_start":
          logStream.write(`[${tag}] [compaction] reason=${ev.reason}\n`);
          break;

        case "compaction_end":
          logStream.write(`[${tag}] [compaction] ${ev.aborted ? "aborted" : "done"} willRetry=${ev.willRetry}\n`);
          break;

        case "queue_update":
          // skip queue updates (noisy)
          break;

        default:
          // catch-all for unexpected events
          if (ev.type !== "message_start" && ev.type !== "message_end") {
            logStream.write(`[${tag}] [${ev.type}]\n`);
          }
      }
    }

    child.stdout.on("data", (d) => {
      const text = d.toString();
      outLen += Buffer.byteLength(text);
      lineBuf += text;
      // Process complete JSONL lines
      while (true) {
        const nl = lineBuf.indexOf("\n");
        if (nl === -1) break;
        const line = lineBuf.slice(0, nl);
        lineBuf = lineBuf.slice(nl + 1);
        if (line.trim()) handleJSONLine(line);
      }
    });

    child.stderr.on("data", (d) => {
      const text = d.toString();
      outLen += Buffer.byteLength(text);
      text.split("\n").filter((l) => l.trim()).forEach((line) => {
        logStream.write(`[${tag}] [stderr] ${line}\n`);
      });
    });

    child.on("close", (code) => {
      flushText();
      // Process any remaining buffer
      if (lineBuf.trim()) handleJSONLine(lineBuf);
      log(`pi exited code=${code} output_len=${outLen}`);
      resolve(code);
    });

    child.on("error", (err) => {
      log(`pi spawn error: ${err.message}`);
      resolve(-1);
    });

    // safety timeout: 10 minutes per task
    setTimeout(() => {
      log("pi task timeout (10min) — killing");
      child.kill("SIGTERM");
      resolve(-1);
    }, 600_000);
  });
}
