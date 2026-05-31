#!/usr/bin/env node
"use strict";

import fs from "fs";
import path from "path";
import { spawn, execSync } from "child_process";
import { tmpdir } from "os";
import { fileURLToPath } from "url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// ── defaults ──────────────────────────────────────────────────────────────
const PROJECT_ROOT = process.cwd();
let tasksFile = "./spec/current/tasks.jsonl";
let reqsFile = "./spec/current/requirements.jsonl";
let graphFile = "./spec/current/graph.jsonl";
let stateFile = "./spec/current/task_state.jsonl";
let model = "deepseek/deepseek-v4-flash";
let logFile = "/tmp/pi_loop.log";
let taskTimeoutMs = 0; // 0 disables outer pi task timeout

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
    case "--task-timeout-ms":
      taskTimeoutMs = Number(args[++i]);
      if (!Number.isFinite(taskTimeoutMs) || taskTimeoutMs < 0) {
        die("--task-timeout-ms must be a non-negative number");
      }
      break;
    case "--task-timeout-minutes":
      {
        const minutes = Number(args[++i]);
        if (!Number.isFinite(minutes) || minutes < 0) {
          die("--task-timeout-minutes must be a non-negative number");
        }
        taskTimeoutMs = Math.round(minutes * 60_000);
      }
      break;
    case "-h":
    case "--help":
      console.log(`Usage: ${path.basename(process.argv[1])} [OPTIONS]

Options:
  --tasks-file FILE        Task definitions (default: ./spec/current/tasks.jsonl)
  --requirements-file FILE  Requirements (default: ./spec/current/requirements.jsonl)
  --graph-file FILE         DAG graph (default: ./spec/current/graph.jsonl)
  --model MODEL             Model for pi agent (default: deepseek/deepseek-v4-flash)
  --log-file FILE           Log output (default: /tmp/pi_loop.log)
  --task-timeout-ms N       Outer pi task timeout in ms (default: 0 = disabled)
  --task-timeout-minutes N  Outer pi task timeout in minutes (default: 0 = disabled)

Executes tasks sequentially following DAG dependency order.
Each task starts a fresh 'pi --model MODEL --mode json --no-session' session.
Success requires: pi exit 0, agent_end event, clean git status, HEAD changed, committed file scope valid, and a new implementation-log.jsonl record for the task.
On success: appends local spec/current/task_state.jsonl checkpoint, then continues.
On failure: auto-commits dirty partial work as an explicit WIP checkpoint when possible, retries up to 3 attempts, then gives up.`);
      process.exit(0);
    default:
      die(`unknown flag: ${args[i]}`);
  }
}

// ── helpers ───────────────────────────────────────────────────────────────
const logStream = fs.createWriteStream(logFile, { flags: "a" });

function log(msg) {
  const ts = new Date().toISOString();
  logStream.write(`[${ts}] ${msg}\n`);
}

function die(msg, exitCode = 1) {
  const reason = `FATAL: ${msg}`;
  log(reason);
  process.stderr.write(`${reason}\n`);
  log("loop terminated: " + msg.split("\n")[0]);
  process.exit(exitCode);
}

function warn(msg) {
  log(`WARN: ${msg}`);
  process.stderr.write(`WARN:  ${msg}\n`);
}

function info(msg) {
  process.stdout.write(`${msg}\n`);
}

// ── retry logic ─────────────────────────────────────────────────────────
const stateGitPath = toGitPath(stateFile);
const MAX_RETRIES = 3;
const FALLBACK_MODEL = "deepseek/deepseek-v4-pro";
const retries = new Map();
const lastFailReason = new Map();
class RetrySignal {}

function autoCommitWIP(tid, label) {
  try {
    const dirty = gitStatusShort();
    if (!dirty) return;
    log(`${tid}: auto-committing partial work (${label})`);
    execSync(`git add -A && git reset -q -- ${JSON.stringify(stateGitPath)}`, {
      stdio: "ignore",
    });
    execSync(`git commit -m ${JSON.stringify(`WIP: ${tid} — ${label}`)}`, {
      stdio: "ignore",
    });
    info(`  (partial work auto-committed as WIP — ${label})`);
  } catch (e) {
    log(`${tid}: WIP commit failed: ${e.stderr || e.message}`);
  }
}

function failTask(taskID, taskNum, total, reason) {
  const attempt = (retries.get(taskID) || 0) + 1;
  retries.set(taskID, attempt);
  lastFailReason.set(taskID, reason);

  const isFallback = attempt > MAX_RETRIES;
  const fallbackLabel = isFallback ? ` [fallback]` : "";
  const summary = `Task ${String(taskNum).padStart(2, "0")}/${total} (${taskID}) attempt ${attempt}/${MAX_RETRIES}${fallbackLabel}: ${reason}`;
  info(`  ✗ ${summary}`);
  log(`retry ${attempt}/${MAX_RETRIES}${fallbackLabel} ${taskID}: ${reason}`);

  autoCommitWIP(taskID, reason);

  if (attempt > MAX_RETRIES) {
    info(`  ✗ GIVEN UP after ${MAX_RETRIES} flash + 1 fallback attempts`);
    log(
      `loop broken at ${taskID}: exhausted ${MAX_RETRIES} flash + 1 fallback retries — ${reason}`,
    );
    process.exit(3);
  }

  const nextAttempt = attempt + 1;
  const nextIsFallback = nextAttempt > MAX_RETRIES;
  const nextLabel = nextIsFallback ? ` [fallback: ${FALLBACK_MODEL}]` : "";
  info(`  (retrying, attempt ${nextAttempt}/${MAX_RETRIES}${nextLabel})`);
  throw new RetrySignal();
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

function toGitPath(filePath) {
  return path.normalize(filePath).replace(/\\/g, "/").replace(/^\.\//, "");
}

// ── pre-flight ────────────────────────────────────────────────────────────
log(
  `pi_loop starting: tasks=${tasksFile} reqs=${reqsFile} graph=${graphFile} model=${model} taskTimeoutMs=${taskTimeoutMs}`,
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

// git hygiene: task agents require a clean start, including no untracked files.
// spec/current/task_state.jsonl is excluded (untracked checkpoint managed by pi_loop).
try {
  const status = gitStatusShort();
  if (status) {
    die(
      `git working tree is not clean — commit, remove, or stash before running:\n${status}`,
    );
  }
} catch (e) {
  if (e.status !== 0 && e.stderr) die(`git check failed: ${e.stderr.trim()}`);
  throw e;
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

// ── input validation ─────────────────────────────────────────────────────
const validationErrors = [];

for (const t of tasks) {
  if (!t.id) validationErrors.push(`tasks.jsonl: entry missing "id"`);
  if (!t.title) validationErrors.push(`${t.id || "?"}: missing "title"`);
  if (!t.fresh_session_prompt)
    validationErrors.push(`${t.id || "?"}: missing "fresh_session_prompt"`);
  if (
    t.context?.reference_files !== undefined &&
    !Array.isArray(t.context.reference_files)
  ) {
    validationErrors.push(
      `${t.id || "?"}: context.reference_files is not an array`,
    );
  }
  if (!t.expected_files) {
    validationErrors.push(`${t.id || "?"}: missing "expected_files"`);
  } else {
    if (!Array.isArray(t.expected_files.create))
      validationErrors.push(
        `${t.id || "?"}: expected_files.create is not an array`,
      );
    if (!Array.isArray(t.expected_files.modify))
      validationErrors.push(
        `${t.id || "?"}: expected_files.modify is not an array`,
      );
    if (!Array.isArray(t.expected_files.do_not_touch)) {
      // okay if missing — optional field
    }
    if (
      t.expected_files.allowed_extra_files !== undefined &&
      !Array.isArray(t.expected_files.allowed_extra_files)
    ) {
      validationErrors.push(
        `${t.id || "?"}: expected_files.allowed_extra_files is not an array`,
      );
    }
  }
  if (t.depends_on && !Array.isArray(t.depends_on)) {
    validationErrors.push(`${t.id || "?"}: depends_on is not an array`);
  }
}

// validate requirements
for (const r of requirements) {
  if (!r.requirement_id)
    validationErrors.push(`requirements.jsonl: entry missing "requirement_id"`);
  if (!r.requirement_text)
    validationErrors.push(
      `${r.requirement_id || "?"}: missing "requirement_text"`,
    );
}

// validate graph structure
const nodeIds = new Set();
for (const g of graph) {
  if (!g.record_type) {
    validationErrors.push(`graph.jsonl: entry missing "record_type"`);
    continue;
  }
  if (g.record_type === "node") {
    if (!g.node_id)
      validationErrors.push(`graph.jsonl: node missing "node_id"`);
    else nodeIds.add(g.node_id);
  } else if (g.record_type === "edge") {
    if (!g.from)
      validationErrors.push(
        `graph.jsonl: edge missing "from" (edge_id=${g.edge_id || "?"})`,
      );
    if (!g.to)
      validationErrors.push(
        `graph.jsonl: edge missing "to" (edge_id=${g.edge_id || "?"})`,
      );
    if (!g.edge_type)
      validationErrors.push(
        `graph.jsonl: edge missing "edge_type" (edge_id=${g.edge_id || "?"})`,
      );
  } else {
    validationErrors.push(
      `graph.jsonl: unknown record_type "${g.record_type}"`,
    );
  }
}

// graph edge references
for (const g of graph) {
  if (g.record_type !== "edge") continue;
  if (g.from && !nodeIds.has(g.from))
    validationErrors.push(
      `graph.jsonl: edge ${g.from} → ${g.to} references unknown source "${g.from}"`,
    );
  if (g.to && !nodeIds.has(g.to))
    validationErrors.push(
      `graph.jsonl: edge ${g.from} → ${g.to} references unknown target "${g.to}"`,
    );
}

// task dependency references
const taskIds = new Set(tasks.map((t) => t.id));
for (const t of tasks) {
  if (!t.depends_on) continue;
  for (const d of t.depends_on) {
    if (typeof d !== "string") {
      validationErrors.push(
        `${t.id}: depends_on contains non-string value "${d}"`,
      );
    } else if (!taskIds.has(d)) {
      validationErrors.push(`${t.id}: depends on unknown task "${d}"`);
    }
  }
}

if (validationErrors.length > 0) {
  die(
    `input validation failed with ${validationErrors.length} error(s):\n` +
      validationErrors.map((e, i) => `  [${i + 1}] ${e}`).join("\n"),
  );
}

log(
  `input validation passed: ${tasks.length} tasks, ${requirements.length} requirements, ${graph.length} graph records`,
);

// ── DAG validation ────────────────────────────────────────────────────────
// separate nodes and edges
const nodes = graph.filter((r) => r.record_type === "node");
const edges = graph.filter((r) => r.record_type === "edge");

// build node set for edge validation
const nodeSet = new Set(nodes.map((n) => n.node_id));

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

if (fs.existsSync(stateFile)) {
  const stateEntries = readJSONL(stateFile);
  for (const s of stateEntries) {
    if (s.status === "verified") verified.add(s.task_id);
  }
  log(`resumed state: ${verified.size} verified`);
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
info(
  `  pi_loop ── ${tasks.length} tasks │ model ${model} │ timeout ${taskTimeoutMs > 0 ? `${taskTimeoutMs}ms` : "off"}`,
);
info(`  log  ${logFile}`);

let completed = verified.size;

function taskNumber() {
  return completed + 1;
}

function isReady(task) {
  const deps = task.depends_on || [];
  return deps.every((d) => verified.has(d));
}

function getRemaining() {
  return tasks.filter((t) => !verified.has(t.id)).length;
}

function gitStatusShort() {
  const raw = execSync("git status --short", { encoding: "utf8" }).trim();
  if (!raw) return "";
  return raw
    .split("\n")
    .filter((l) => {
      // exclude untracked state file (managed outside git)
      if (l.startsWith("??") && l.includes(stateGitPath)) return false;
      return true;
    })
    .join("\n");
}

function gitHead() {
  return execSync("git rev-parse HEAD", { encoding: "utf8" }).trim();
}

function gitHeadShort(ref = "HEAD") {
  return execSync(`git rev-parse --short ${ref}`, { encoding: "utf8" }).trim();
}

function changedFilesBetween(fromRef, toRef = "HEAD") {
  const out = execSync(`git diff --name-only ${fromRef}..${toRef}`, {
    encoding: "utf8",
  }).trim();
  return out ? out.split("\n").filter(Boolean) : [];
}

function isAncestor(maybeAncestor, ref) {
  try {
    execSync(`git merge-base --is-ancestor ${maybeAncestor} ${ref}`, {
      stdio: "ignore",
    });
    return true;
  } catch {
    return false;
  }
}

function implementationLogCount(taskID) {
  const file = "implementation-log.jsonl";
  if (!fs.existsSync(file)) return 0;
  let count = 0;
  for (const line of fs.readFileSync(file, "utf8").split("\n")) {
    const trimmed = line.trim();
    if (!trimmed) continue;
    try {
      const obj = JSON.parse(trimmed);
      if (obj.task_id === taskID) {
        count++;
      } else if (obj.task === taskID) {
        log(
          `WARN: ${file} record uses "task" instead of "task_id" for ${taskID}`,
        );
        count++;
      }
    } catch {
      die(`invalid JSON in ${file}: ${trimmed.slice(0, 80)}...`);
    }
  }
  return count;
}

function findExistingVerifiedTaskCommit(task) {
  const expectedSubject =
    task.commit_policy?.commit_message || `task(${task.id}): ${task.title}`;
  const logOutput = execSync("git log --format=%H%x00%s", {
    encoding: "utf8",
  }).trim();
  if (!logOutput) return "";

  for (const line of logOutput.split("\n")) {
    const [hash, subject] = line.split("\0");
    if (subject !== expectedSubject) continue;

    const files = execSync(`git show --name-only --format= ${hash}`, {
      encoding: "utf8",
    })
      .split("\n")
      .map((f) => f.trim())
      .filter(Boolean);
    if (!files.includes("implementation-log.jsonl")) {
      log(
        `${task.id}: found matching commit ${gitHeadShort(hash)} but it does not touch implementation-log.jsonl`,
      );
      continue;
    }
    if (implementationLogCount(task.id) <= 0) {
      log(
        `${task.id}: found matching commit ${gitHeadShort(hash)} but no implementation-log record exists`,
      );
      continue;
    }
    return hash;
  }

  return "";
}

function commitTaskState(taskID, taskCommitHash) {
  appendJSONL(stateFile, {
    task_id: taskID,
    status: "verified",
    commit_hash: taskCommitHash,
    timestamp: new Date().toISOString(),
  });
  log(`${taskID}: state recorded (commit=${taskCommitHash})`);
}

// ── fallback log extraction ────────────────────────────────────────────────
function extractLastAttemptLog(tid, lastAttempt) {
  if (!fs.existsSync(logFile))
    return "(no logs available from previous attempt)";
  const content = fs.readFileSync(logFile, "utf8");
  const lines = content.split("\n");
  const tag = `[${tid}/${lastAttempt}]`;
  const collected = [];
  let found = false;
  for (let i = lines.length - 1; i >= 0; i--) {
    if (lines[i].startsWith(tag)) {
      collected.unshift(lines[i]);
      found = true;
    } else if (found && lines[i].includes(`=== ${tid}:`)) {
      break;
    }
  }
  if (!found) return "(no logs available from previous attempt)";
  return collected.join("\n").replace(/\\n/g, "\n");
}

// ── prompt builders ────────────────────────────────────────────────────────
function buildPromptBase(candidate, freshPrompt) {
  const taskObjectJSON = JSON.stringify(candidate, null, 2);
  return `You are executing a single task from a DAG of implementation tasks.

RULES:
- Read AGENTS.md for project conventions.
- You MAY read task-relevant spec, DAG, and planning files when the task prompt names them or when needed to understand intent.
- Treat spec, DAG, and planning files as reference-only context. They do not authorize extra implementation work.
- The current task object and this loop prompt are authoritative for scope, allowed files, validation, commit policy, and done definition.
- If reference files conflict with the current task object or this loop prompt, follow the current task object and this loop prompt.
- Do NOT implement behavior outside the current task, even if reference files mention later tasks.
- Do NOT modify planning artifacts unless they are explicitly listed in allowed task files.
- The authoritative current task object is included below as JSON.
- Every shell command you run must use an explicit 3-minute timeout. If your shell tool has a timeout parameter, set it to 180 seconds. If you use a shell-level wrapper, use 3 minutes.
- Final validation is mandatory and must be exactly: go test -race -timeout 3m ./...
- If any command times out, report the command, inspect the code for the root cause, fix it, and retry only when justified.
- If files from a prior attempt already exist on disk, read them, identify what is correct, fix only what is broken, run tests, and commit. Do not rewrite from scratch.
- If go test fails (in any package — whether you modified it directly or as a side-effect), do NOT commit and do NOT leave for human review. Diagnose every failing test, fix the root cause in any file necessary, re-run go test -race -timeout 3m ./..., and iterate until all tests pass. Only commit when the full test suite is green.
- When appending to implementation-log.jsonl, the JSON record MUST use the field "task_id" (not "task"). Example: {"task_id":"TASK-001","status":"passed",...}
- NEVER run git rebase, git reset --hard, git push --force, git commit --amend, or any command that rewrites commit history. Only create new commits with git commit.

CURRENT TASK OBJECT (authoritative JSON):
${taskObjectJSON}

TASK-SUPPLIED FRESH SESSION PROMPT:
${freshPrompt}

OVERRIDE:
- Regardless of any verification command embedded in the task text, final validation for this loop run must be: go test -race -timeout 3m ./...
- Do not mark the task done or commit unless that command passes.`;
}

function buildFallbackPrompt(candidate, freshPrompt, reason, lastAttempt) {
  const logContent = extractLastAttemptLog(candidate.id, lastAttempt);
  const base = buildPromptBase(candidate, freshPrompt);
  return `FALLBACK ATTEMPT — this is the final retry. All previous attempts with ${model} failed.
Previous failure: ${reason}
Inspect existing code on disk carefully. Fix only what is broken. Do not rewrite from scratch.

---
LOGS FROM PREVIOUS FAILED ATTEMPT (model: ${model}):
${logContent}

---
${base}`;
}

while (true) {
  const candidate = tasks.find((t) => !verified.has(t.id) && isReady(t));

  if (!candidate) {
    const pending = tasks.filter((t) => !verified.has(t.id));
    if (pending.length === 0) {
      info(`\n✓ All ${tasks.length} tasks verified`);
      log(`loop complete: ${completed} verified`);
      break;
    }
    const blocked = pending.filter((t) => !isReady(t));
    if (blocked.length === pending.length) {
      die(
        `all ${pending.length} pending tasks are blocked — dependencies must be verified before dependents run`,
      );
    }
    die(
      `no ready task found but ${pending.length} pending (should not happen)`,
    );
  }

  const recoveredCommit = findExistingVerifiedTaskCommit(candidate);
  if (recoveredCommit) {
    const recoveredShort = gitHeadShort(recoveredCommit);
    commitTaskState(candidate.id, recoveredShort);
    retries.delete(candidate.id);
    lastFailReason.delete(candidate.id);
    completed++;
    verified.add(candidate.id);
    info(
      `  ↻ Recovered ${candidate.id} from existing verified commit ${recoveredShort}`,
    );
    continue;
  }

  const tid = candidate.id;
  const title = candidate.title;
  const freshPrompt = candidate.fresh_session_prompt;
  const expectedFiles = [
    ...(candidate.expected_files?.create || []),
    ...(candidate.expected_files?.modify || []),
  ];
  const allowedExtraFiles = candidate.expected_files?.allowed_extra_files || [];
  const allowedFiles = new Set([
    ...expectedFiles.map(toGitPath),
    ...allowedExtraFiles.map(toGitPath),
    "implementation-log.jsonl",
  ]);
  const remaining = getRemaining();
  const reqText = taskReqs(candidate);

  info("");
  info("┌─────────────────────────────────────────────────────────┐");
  info(
    `│  Task ${String(taskNumber()).padStart(2, "0")}/${tasks.length}   ${tid}                       │`,
  );
  info(`│  ${title.padEnd(55).slice(0, 55)}│`);
  info("├─────────────────────────────────────────────────────────┤");
  info(
    `│  Files   ${([...expectedFiles, ...allowedExtraFiles].join(", ") || "(none)").padEnd(50).slice(0, 50)}│`,
  );
  info(
    `│  Verified ${completed}/${tasks.length}   remaining ${remaining}                      │`,
  );
  info("└─────────────────────────────────────────────────────────┘");

  log(`=== ${tid}: ${title} ===`);
  log(`expected files: ${expectedFiles.join(", ") || "(none)"}`);
  if (reqText) log(`requirements:\n${reqText}`);

  const startStatus = gitStatusShort();
  if (startStatus) {
    die(`git dirty before ${tid}; refusing to start:\n${startStatus}`);
  }

  const beforeHead = gitHead();
  const beforeLogCount = implementationLogCount(tid);

  try {
    const nextAttempt = (retries.get(tid) || 0) + 1;
    const useFallback = nextAttempt > MAX_RETRIES;
    const activeModel = useFallback ? FALLBACK_MODEL : model;

    // ── construct prompt ──────────────────────────────────────────────────
    let prompt;
    if (useFallback) {
      const reason = lastFailReason.get(tid) || "unknown";
      prompt = buildFallbackPrompt(
        candidate,
        freshPrompt,
        reason,
        retries.get(tid),
      );
      log(
        `${tid}: using fallback model ${FALLBACK_MODEL} for attempt ${nextAttempt} (previous model: ${model})`,
      );
      info(`  ⚠ fallback model ${FALLBACK_MODEL} — final attempt`);
    } else {
      prompt = buildPromptBase(candidate, freshPrompt);
    }
    // ── invoke pi ─────────────────────────────────────────────────────────
    const result = await runPi(prompt, tid, nextAttempt, activeModel);

    if (result.code !== 0) {
      log(`${tid}: pi exited with code ${result.code}`);
      info(
        "  Validation/session failed. The loop may checkpoint dirty partial work as a WIP commit before retrying.",
      );
      failTask(tid, taskNumber(), tasks.length, `pi exit code ${result.code}`);
    }

    if (!result.sawAgentEnd) {
      log(`${tid}: pi exited 0 but no agent_end event`);
      failTask(tid, taskNumber(), tasks.length, "no agent_end event");
    }

    const postStatus = gitStatusShort();
    if (postStatus) {
      log(`${tid}: git dirty after pi exit 0:\n${postStatus}`);
      info(postStatus);
      info(
        "  Dirty tree after agent exit. The loop may checkpoint dirty partial work as a WIP commit before retrying.",
      );
      failTask(tid, taskNumber(), tasks.length, "git dirty after pi exit 0");
    }

    const afterHead = gitHead();
    if (afterHead === beforeHead) {
      log(
        `${tid}: HEAD unchanged after pi exit 0 (before=${gitHeadShort(beforeHead)})`,
      );
      failTask(
        tid,
        taskNumber(),
        tasks.length,
        "HEAD unchanged after pi exit 0",
      );
    }

    // detect history rewrite (rebase, amend, reset)
    if (!isAncestor(beforeHead, afterHead)) {
      log(
        `${tid}: history rewritten — ${gitHeadShort(beforeHead)} is not ancestor of ${gitHeadShort(afterHead)}`,
      );
      // rebase is permanent — don't retry, exit 2 directly
      log(
        `${tid}: loop broken — history rewritten (rebase/amend), unrecoverable`,
      );
      die(`history rewritten (rebase/amend) at ${tid}`, 2);
    }

    const changedFiles = changedFilesBetween(beforeHead, afterHead);
    const forbidden = changedFiles.filter((f) => !allowedFiles.has(f));
    if (forbidden.length > 0) {
      log(
        `${tid}: WARN verified commit touched ${forbidden.length} file(s) outside expected scope: ${forbidden.join(", ")}`,
      );
      warn(
        `${tid}: verified commit touched ${forbidden.length} file(s) outside expected scope; continuing by policy`,
      );
    }

    const afterLogCount = implementationLogCount(tid);
    if (afterLogCount <= beforeLogCount) {
      log(
        `${tid}: implementation-log.jsonl count ${afterLogCount} (was ${beforeLogCount})`,
      );
      failTask(
        tid,
        taskNumber(),
        tasks.length,
        "no new implementation-log record",
      );
    }

    const taskCommitHash = gitHeadShort(afterHead);
    commitTaskState(tid, taskCommitHash);

    retries.delete(tid); // clear retry counter on success
    lastFailReason.delete(tid);
    completed++;
    verified.add(tid);

    info(
      `  ✓ Task ${String(completed).padStart(2, "0")}/${tasks.length} VERIFIED  (${taskCommitHash})  —  ${title}`,
    );
    log(`${tid}: verified, commit=${taskCommitHash}`);
  } catch (e) {
    if (e instanceof RetrySignal) {
      continue; // retry same task next loop iteration
    }
    log(
      `${tid}: unexpected exception: ${e.message}\n${e.stack || "(no stack)"}`,
    );
    failTask(
      tid,
      taskNumber(),
      tasks.length,
      `unexpected exception: ${e.message}`,
    );
  }
}

// ── run pi as child process ───────────────────────────────────────────────
function runPi(prompt, tid, attempt, modelToUse) {
  const tag = `${tid}/${attempt}`;
  return new Promise((resolve) => {
    let settled = false;
    let timeoutID = null;
    let sawAgentEnd = false;

    function finish(code) {
      if (settled) return;
      settled = true;
      if (timeoutID) clearTimeout(timeoutID);
      resolve({ code, sawAgentEnd });
    }

    const child = spawn(
      "pi",
      ["--model", modelToUse, "--mode", "json", "--no-session"],
      {
        cwd: PROJECT_ROOT,
        stdio: ["pipe", "pipe", "pipe"],
      },
    );

    logStream.write(`[${tag}] [prompt] ${prompt.replace(/\n/g, '\\n')}\n`);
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

    function fmtResultFull(content) {
      if (!content) return "(empty)";
      if (Array.isArray(content)) {
        const texts = content
          .filter((c) => c.type === "text")
          .map((c) => c.text);
        return texts.join("\n");
      }
      return String(content);
    }

    function logToolResult(toolName, isError, content) {
      const body = fmtResultFull(content);
      const prefix = `[${tag}] [tool:${toolName}]`;
      const status = isError ? "ERROR" : "OK";
      if (!body || body === "(empty)") {
        logStream.write(`${prefix} => ${status} (empty)\n`);
        return;
      }
      const escaped = body.replace(/\n/g, "\\n");
      const spoolFile = path.join(
        tmpdir(),
        `pi_loop_spool_${tid}_${attempt}_${toolName}_${Date.now()}.tmp`,
      );
      try {
        fs.writeFileSync(spoolFile, escaped, "utf8");
        const readBack = fs.readFileSync(spoolFile, "utf8");
        logStream.write(`${prefix} => ${status}: ${readBack}\n`);
      } finally {
        try {
          fs.unlinkSync(spoolFile);
        } catch (_) {}
      }
    }

    function handleJSONLine(line) {
      let ev;
      try {
        ev = JSON.parse(line);
      } catch {
        return;
      }

      switch (ev.type) {
        case "session":
          logStream.write(`[${tag}] [session] id=${ev.id} cwd=${ev.cwd}\n`);
          break;

        case "tool_execution_start":
          flushText();
          logStream.write(
            `[${tag}] [tool:${ev.toolName}] ${JSON.stringify(ev.args)}\n`,
          );
          break;

        case "tool_execution_end":
          flushText();
          logToolResult(ev.toolName, ev.isError, ev.result?.content);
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
                if (lines[i].trim())
                  logStream.write(`[${tag}] ${lines[i].trim()}\n`);
              }
              textAcc = lines[lines.length - 1];
            }
          } else if (delta.type === "toolcall_start") {
            flushText();
            logStream.write(
              `[${tag}] [toolcall:${delta.toolName}] ${JSON.stringify(delta.args)}\n`,
            );
          } else if (
            delta.type === "toolcall_delta" ||
            delta.type === "thinking_delta"
          ) {
            // skip verbose streaming deltas
          }
          break;
        }

        case "turn_start":
          logStream.write(`[${tag}] [turn_start]\n`);
          break;

        case "message_end":
          flushText();
          break;

        case "turn_end":
          flushText();
          logStream.write(`[${tag}] [turn_end]\n`);
          break;

        case "agent_start":
          logStream.write(`[${tag}] [agent_start]\n`);
          break;

        case "agent_end":
          sawAgentEnd = true;
          flushText();
          logStream.write(`[${tag}] [agent_end]\n`);
          break;

        case "auto_retry_start":
          logStream.write(
            `[${tag}] [auto_retry] attempt=${ev.attempt}/${ev.maxAttempts} delay=${ev.delayMs}ms: ${ev.errorMessage}\n`,
          );
          break;

        case "auto_retry_end":
          logStream.write(
            `[${tag}] [auto_retry] ${ev.success ? "recovered" : "FAILED"} attempt=${ev.attempt}${ev.finalError ? ": " + ev.finalError : ""}\n`,
          );
          break;

        case "compaction_start":
          logStream.write(`[${tag}] [compaction] reason=${ev.reason}\n`);
          break;

        case "compaction_end":
          logStream.write(
            `[${tag}] [compaction] ${ev.aborted ? "aborted" : "done"} willRetry=${ev.willRetry}\n`,
          );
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
      text
        .split("\n")
        .filter((l) => l.trim())
        .forEach((line) => {
          logStream.write(`[${tag}] [stderr] ${line}\n`);
        });
    });

    child.on("close", (code) => {
      flushText();
      // Process any remaining buffer
      if (lineBuf.trim()) handleJSONLine(lineBuf);
      log(
        `pi exited code=${code} output_len=${outLen} agent_end=${sawAgentEnd}`,
      );
      finish(code ?? -1);
    });

    child.on("error", (err) => {
      log(`pi spawn error: ${err.message}`);
      finish(-1);
    });

    if (taskTimeoutMs > 0) {
      timeoutID = setTimeout(() => {
        log(`pi task timeout (${taskTimeoutMs}ms) — killing`);
        child.kill("SIGTERM");
        finish(-1);
      }, taskTimeoutMs);
    }
  });
}
