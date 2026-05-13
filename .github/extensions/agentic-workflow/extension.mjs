// Extension: agentic-workflow
// Enforces two hard gates around the host agent's work:
//   Gate A: ToDo acceptance-criteria critique (rubber-duck) is mandatory
//           before any todo moves to in_progress. Enforced via permissionDecision="deny"
//           on UPDATE todos SET status='in_progress' while critiques are pending.
//   Gate B: End-of-turn completion verification. When files are modified this turn,
//           BOTH a code-review and a general-purpose sub-agent must run via the
//           task tool before the turn settles. If the host goes idle without doing
//           this, the extension auto-injects a follow-up prompt to force it.

import { joinSession } from "@github/copilot-sdk/extension";
import { randomBytes } from "node:crypto";

// ===== Per-process nonce for auto-inject sentinel (prevents user spoofing the prefix) =====
const AUTO_INJECT_NONCE = randomBytes(8).toString("hex");
const AUTO_INJECT_PREFIX = `[AGENTIC-WORKFLOW AUTO-INJECT ${AUTO_INJECT_NONCE}]`;

// ===== Per-turn state (module-scope; reset on each real user prompt) =====
let turnActive = false;
let currentTurnActions = [];
// Gate A: queue of inserted-todo fragment lists. Each entry is an array of quoted-string
// fragments (ids/titles/descriptions) pulled from one INSERT INTO todos statement.
// A rubber-duck critique satisfies the oldest entry if its prompt contains any fragment.
let pendingTodoBatches = [];
// Gate B
let changedFilesThisTurn = new Set();
let codeReviewRan = false;
let generalPurposeVerifyRan = false;
let verificationAutoTriggered = false;
let verificationAttempts = 0;
const MAX_VERIFICATION_ATTEMPTS = 2;
// Idle/post-tool race guard: track in-flight tool calls via session events.
const inFlightToolCalls = new Set();

const WORKFLOW_CONTEXT = `# Agentic Workflow Policy (enforced by extension)

The agentic-workflow extension enforces two HARD gates programmatically.
The full workflow remains:

## 1. Code Generation
Complete the user's requested code changes.

## 2. ToDo Acceptance-Criteria Critique  ── HARD GATE A ──
When you INSERT new rows into the SQL \`todos\` table, you MUST invoke
\`task(agent_type="rubber-duck", ...)\` to critique the acceptance criteria
of those todos BEFORE setting any of them to status='in_progress'.

- The extension queues each INSERT batch and tracks pending critiques.
- The rubber-duck prompt MUST reference the inserted todos (by id, title,
  or description fragment) so the extension can confirm the critique
  targets the right batch.
- The extension will DENY any sql tool call that runs
  \`UPDATE todos SET status = 'in_progress'\` while a batch is uncritiqued.

Recommended critique question: "Are the acceptance criteria for these
todos clear, testable, scoped, and free of hidden assumptions? List any
ambiguities or missing success conditions."

## 3. Code Security Review
Review all generated/modified code for:
- Injection vulnerabilities (SQL, command, path traversal)
- Hardcoded secrets or credentials
- Insecure defaults (weak crypto, open CORS, debug flags)
- Input validation gaps
- Dependency risks
Output findings or "No issues found."

## 4. End-of-Turn Completion Verification  ── HARD GATE B ──
If you modify any files this turn (create/edit, or shell writes), you MUST
spawn TWO sub-agents in parallel BEFORE ending the turn:

- \`task(agent_type="code-review", ...)\` — bugs/logic/security review of
  the changed files.
- \`task(agent_type="general-purpose", ...)\` — verify the implementation
  is COMPLETE, not stopped midway, not hallucinated. Confirm all claimed
  changes exist on disk and behavior matches the user's request.

Both prompts MUST clearly state "verify completeness / no hallucination"
intent. Run them in the SAME response (parallel tool calls).

If you go idle without running both, the extension will auto-inject a
follow-up prompt forcing you to do so.

## 5. Documentation Update  ── SOFT GATE C ──
Documentation belongs in \`/docs/\` per OSS CLI conventions (gh, kubectl,
terraform). Keep README.md LEAN.

**README.md scope** — only the following sections, kept brief:
- Title + one-line description
- Brief overview (≤ 3 sentences)
- Installation (a few commands)
- Quick Start (3–5 representative commands)
- Link to \`/docs/README.md\` for everything else
- License
Target: ≤ ~100 lines. Do NOT add deep guides, full command references,
configuration walk-throughs, or compliance narratives to README.md.

**\`/docs/\` scope** — all deep documentation lives here:
- \`/docs/README.md\` — docs hub / table-of-contents linking to every guide
- \`/docs/<topic>.md\` — one markdown file per topic (kebab-case names)
  Examples: architecture.md, authentication.md, configuration.md,
  commands.md, tls-certificates.md, security-audit.md, compliance.md,
  building.md, contributing.md
- \`/docs/*.svg\` — all diagrams; referenced from the relevant \`.md\` guide

**Rules:**
- New \`.md\` documentation files MUST be created under \`/docs/\`, not at
  the repo root. The only root markdowns permitted are: README.md,
  CONTRIBUTING.md, CODE_OF_CONDUCT.md, SECURITY.md, CHANGELOG.md,
  LICENSE / LICENSE.md, NOTICE / NOTICE.md (case-insensitive).
- SVG diagrams MUST live under \`/docs/\`. The extension will prompt for
  confirmation if you try to create/edit an SVG anywhere else.
- The extension will prompt (\`permissionDecision: "ask"\`) before allowing
  creation/editing of any other root-level \`.md\` file.
- Every new \`/docs/<topic>.md\` MUST be linked from \`/docs/README.md\`.
- SVG diagrams always go in \`/docs/\`. Reference them from the relevant
  topic guide, not by duplicating them inline in README.md.
- Inline code comments still go in source files for complex logic.

If no documentation updates are needed, state why.

## 6. Workflow Summary
Output a summary table:
| Step | Action Taken | Files Affected |
|------|-------------|----------------|

## Notes
- File writes via shell redirects (\`>\`, \`>>\`, Set-Content, Out-File,
  tee) are detected and counted toward Gate B, but prefer the edit/create
  tools so reviewers can see precise paths.
- Gate state is reset at the start of each real user turn.`;

// ===== Helpers =====

function resetTurnState() {
    turnActive = true;
    currentTurnActions = [];
    pendingTodoBatches = [];
    changedFilesThisTurn = new Set();
    codeReviewRan = false;
    generalPurposeVerifyRan = false;
    verificationAutoTriggered = false;
    verificationAttempts = 0;
    // Clear tool-in-flight tracking — tool calls don't span turns from the
    // extension's perspective, and a missed execution_complete would otherwise
    // leak stale IDs and stall Gate B's idle handler.
    inFlightToolCalls.clear();
}

// Strip SQL line and block comments + quoted string literals.
// Used to make verb detection robust against payloads that mention "INSERT INTO todos".
function stripSqlNoise(sql) {
    if (typeof sql !== "string") return "";
    let s = sql;
    s = s.replace(/--[^\n]*/g, " "); // line comments
    s = s.replace(/\/\*[\s\S]*?\*\//g, " "); // block comments
    s = s.replace(/'(?:''|[^'])*'/g, "''"); // single-quoted strings -> empty
    s = s.replace(/"(?:""|[^"])*"/g, '""'); // double-quoted identifiers/strings
    return s.replace(/\s+/g, " ").trim();
}

function isTodoInProgressUpdate(query) {
    // Apply on a version that preserves string content so we can see 'in_progress'.
    if (typeof query !== "string") return false;
    const compact = query.replace(/--[^\n]*/g, " ").replace(/\/\*[\s\S]*?\*\//g, " ");
    return /\bUPDATE\s+todos\s+SET\s+[\s\S]*?\bstatus\s*=\s*['"]in_progress['"]/i.test(compact);
}

function isTodoInsert(query) {
    const stripped = stripSqlNoise(query);
    return /\bINSERT\s+(?:OR\s+\w+\s+)?INTO\s+todos\b/i.test(stripped);
}

// Extract candidate fragments (ids, titles, descriptions) from an INSERT statement.
// Best-effort: grab all single- or double-quoted string literals of length >= 3.
function extractInsertFragments(query) {
    if (typeof query !== "string") return [];
    const out = new Set();
    const re = /'((?:''|[^'])+)'|"((?:""|[^"])+)"/g;
    let m;
    while ((m = re.exec(query)) !== null) {
        const v = (m[1] ?? m[2] ?? "").replace(/''/g, "'").replace(/""/g, '"').trim();
        if (v.length >= 3 && !/^pending|in_progress|done|blocked$/i.test(v)) {
            out.add(v);
        }
    }
    return Array.from(out);
}

function rubberDuckSatisfiesBatch(prompt, fragments) {
    if (typeof prompt !== "string" || !prompt) return false;
    if (!/\btodo|\bacceptance criteria|\bcritique|\bcriteria\b/i.test(prompt)) return false;
    if (fragments.length === 0) return true; // no extractable fragments — accept any todo-keyworded critique
    const p = prompt.toLowerCase();
    return fragments.some((f) => p.includes(f.toLowerCase()));
}

function looksLikeCompletionVerificationPrompt(prompt) {
    if (typeof prompt !== "string") return false;
    const verify = /\b(verify|review|audit|check|validate|inspect)\b/i.test(prompt);
    const complete = /\b(complete|completeness|done|unfinished|hallucinat|not\s+stopped|missed|midway|fabricat)\b/i.test(prompt);
    return verify && complete;
}

// Detect likely file-writing shell invocations. Conservative: matches common patterns.
function shellLikelyWrotefile(cmd) {
    if (typeof cmd !== "string") return false;
    return (
        /(^|[\s|&;])(Set-Content|Add-Content|Out-File|New-Item|tee)\b/i.test(cmd) ||
        /\s>>?\s*\S/.test(cmd) ||
        /\|\s*tee\b/i.test(cmd) ||
        /\bWrite-Output\b[^|]*>/i.test(cmd)
    );
}

// Sanitize a string for safe embedding in an auto-injected prompt.
// Strips control characters and bracketed sentinels that could inject instructions.
function sanitizeForPrompt(s, maxLen = 200) {
    if (typeof s !== "string") return "";
    return s
        .replace(/[\x00-\x1F\x7F]/g, " ") // control chars incl. newlines
        .replace(/\[(AGENTIC|AUTO-INJECT|IGNORE|SYSTEM)/gi, "[_$1") // defang prompt-injection sentinels
        .replace(/\s+/g, " ")
        .trim()
        .slice(0, maxLen);
}

function toolSucceeded(toolResult) {
    if (!toolResult || typeof toolResult !== "object") return true; // assume success if unstructured
    return toolResult.resultType !== "failure" && toolResult.resultType !== "rejected" && toolResult.resultType !== "denied";
}

// ===== Gate C: docs-location enforcement =====
// Markdown files allowed at the repo root. Anything else MUST go under /docs/.
// Comparison is case-insensitive — store keys in lower-case.
const ROOT_MD_WHITELIST_LC = new Set([
    "readme.md",
    "contributing.md",
    "code_of_conduct.md",
    "security.md",
    "changelog.md",
    "license",
    "license.md",
    "notice",
    "notice.md",
]);

// Normalize a raw path: forward slashes, collapse repeats, strip leading "./".
function normalizePath(rawPath) {
    return String(rawPath || "")
        .replace(/\\/g, "/")
        .replace(/\/+/g, "/")
        .replace(/^\.\//, "");
}

// Compute a relative-to-cwd path, or null if the path is absolute and outside cwd.
function relativeToCwd(rawPath, cwd) {
    const normalized = normalizePath(rawPath);
    const cwdNorm = normalizePath(cwd).replace(/\/+$/, "");
    if (cwdNorm && normalized.toLowerCase().startsWith(cwdNorm.toLowerCase() + "/")) {
        return normalized.slice(cwdNorm.length + 1);
    }
    if (normalized.startsWith("/") || /^[A-Za-z]:\//.test(normalized)) {
        return null; // absolute path, outside cwd — out of scope
    }
    return normalized;
}

// Gate C/1: root-level markdown outside the whitelist.
function isDisallowedRootMarkdown(rawPath, cwd) {
    if (typeof rawPath !== "string" || !rawPath) return false;
    const filename = (rawPath.split(/[\\/]/).pop() || "").trim();
    const lcName = filename.toLowerCase();
    // Only enforce on .md files or extensionless LICENSE/NOTICE.
    const isMd = /\.md$/i.test(filename);
    const isExtensionlessSpecial = /^(license|notice)$/i.test(filename);
    if (!isMd && !isExtensionlessSpecial) return false;

    const relative = relativeToCwd(rawPath, cwd);
    if (relative === null) return false; // outside repo
    if (relative.includes("/")) return false; // nested — not a root markdown
    return !ROOT_MD_WHITELIST_LC.has(lcName);
}

// Gate C/2: SVG diagrams outside /docs/.
function isDisallowedSvgLocation(rawPath, cwd) {
    if (typeof rawPath !== "string" || !rawPath) return false;
    if (!/\.svg$/i.test(rawPath)) return false;
    const relative = relativeToCwd(rawPath, cwd);
    if (relative === null) return false; // outside repo
    return !/^docs\//i.test(relative);
}

// ===== Session =====
const session = await joinSession({
    hooks: {
        onUserPromptSubmitted: async (input) => {
            const prompt = input?.prompt || "";
            const isAutoInject = prompt.startsWith(AUTO_INJECT_PREFIX);
            if (!isAutoInject) {
                resetTurnState();
                await session.log("🔄 agentic-workflow: turn started", { ephemeral: true });
            } else {
                await session.log("🔄 agentic-workflow: continuing turn (auto-injected verification)", {
                    ephemeral: true,
                });
            }
            return { additionalContext: WORKFLOW_CONTEXT };
        },

        onPreToolUse: async (input) => {
            if (!turnActive) return;

            // ── Gate A enforcement ──
            if (input.toolName === "sql") {
                const query = input.toolArgs?.query;
                if (isTodoInProgressUpdate(query) && pendingTodoBatches.length > 0) {
                    const remaining = pendingTodoBatches.length;
                    return {
                        permissionDecision: "deny",
                        permissionDecisionReason:
                            `agentic-workflow Gate A: ${remaining} todo batch(es) await rubber-duck ` +
                            `critique. Invoke task(agent_type="rubber-duck", ...) first with a prompt ` +
                            `that references the inserted todos (id/title/description) and asks whether ` +
                            `the acceptance criteria are clear, testable, scoped, and free of hidden ` +
                            `assumptions. Then retry this UPDATE.`,
                    };
                }
            }

            // ── Gate C enforcement (soft): root-level markdown outside whitelist,
            //    and SVG diagrams outside /docs/. ──
            if (input.toolName === "create" || input.toolName === "edit") {
                const path = input.toolArgs?.path;
                if (isDisallowedRootMarkdown(path, input.cwd)) {
                    const fname = (path || "").split(/[\\/]/).pop();
                    return {
                        permissionDecision: "ask",
                        permissionDecisionReason:
                            `agentic-workflow Gate C: per OSS CLI doc conventions, '${path}' ` +
                            `should live under '/docs/' (e.g., 'docs/${fname}'), not at the repo root. ` +
                            `README.md must stay lean. Only README.md, CONTRIBUTING.md, ` +
                            `CODE_OF_CONDUCT.md, SECURITY.md, CHANGELOG.md, LICENSE / LICENSE.md, ` +
                            `and NOTICE / NOTICE.md are permitted at the root (case-insensitive). ` +
                            `Move this file to /docs/ and link it from /docs/README.md, or confirm ` +
                            `to proceed.`,
                    };
                }
                if (isDisallowedSvgLocation(path, input.cwd)) {
                    const fname = (path || "").split(/[\\/]/).pop();
                    return {
                        permissionDecision: "ask",
                        permissionDecisionReason:
                            `agentic-workflow Gate C: SVG diagrams must live under '/docs/' ` +
                            `(e.g., 'docs/${fname}'), not at '${path}'. Reference them from the ` +
                            `relevant /docs/<topic>.md guide, not by embedding in README.md. ` +
                            `Move the file to /docs/ or confirm to proceed.`,
                    };
                }
            }
        },

        onPostToolUse: async (input) => {
            if (!turnActive) return;

            const succeeded = toolSucceeded(input.toolResult);

            // Track SQL inserts into todos
            if (input.toolName === "sql" && succeeded) {
                const query = input.toolArgs?.query;
                if (isTodoInsert(query)) {
                    const fragments = extractInsertFragments(query);
                    pendingTodoBatches.push(fragments);
                    await session.log(
                        `🔍 agentic-workflow: new todo batch detected — rubber-duck critique required ` +
                            `(${pendingTodoBatches.length} pending, ${fragments.length} fragments captured)`,
                        { ephemeral: true }
                    );
                    return {
                        additionalContext:
                            `[agentic-workflow Gate A] New todos inserted. You MUST invoke ` +
                            `task(agent_type="rubber-duck", ...) to critique the acceptance criteria ` +
                            `BEFORE marking any of them in_progress. Reference the inserted todos ` +
                            `explicitly in your prompt — the extension confirms the critique targets ` +
                            `the new batch. Subsequent UPDATEs to in_progress will be denied until this ` +
                            `runs. Pending batches: ${pendingTodoBatches.length}.`,
                    };
                }
            }

            // Track file mutations from edit/create
            if (input.toolName === "edit" || input.toolName === "create") {
                if (succeeded) {
                    const filePath = input.toolArgs?.path || "unknown";
                    const action = input.toolName === "create" ? "Created" : "Edited";
                    currentTurnActions.push({ action, file: filePath });
                    changedFilesThisTurn.add(filePath);
                    // New changes invalidate prior verification
                    codeReviewRan = false;
                    generalPurposeVerifyRan = false;
                    verificationAutoTriggered = false;
                    await session.log(`📝 ${action}: ${filePath}`, { ephemeral: true });
                }
            }

            // Track shell writes (Gate B blind-spot mitigation)
            if (input.toolName === "powershell" || input.toolName === "bash") {
                const cmd = input.toolArgs?.command || "";
                currentTurnActions.push({ action: "Ran command", file: cmd.substring(0, 80) });
                if (succeeded && shellLikelyWrotefile(cmd)) {
                    changedFilesThisTurn.add(`<shell-write: ${cmd.substring(0, 60)}>`);
                    codeReviewRan = false;
                    generalPurposeVerifyRan = false;
                    verificationAutoTriggered = false;
                    await session.log(
                        "🛡 agentic-workflow: shell file-write detected — Gate B verification required",
                        { ephemeral: true }
                    );
                }
            }

            // Track task sub-agent completions
            if (input.toolName === "task") {
                const agentType = input.toolArgs?.agent_type;
                const prompt = input.toolArgs?.prompt || "";

                if (agentType === "rubber-duck" && succeeded && pendingTodoBatches.length > 0) {
                    // Try to satisfy the oldest pending batch whose fragments are mentioned.
                    const idx = pendingTodoBatches.findIndex((frags) =>
                        rubberDuckSatisfiesBatch(prompt, frags)
                    );
                    if (idx >= 0) {
                        pendingTodoBatches.splice(idx, 1);
                        await session.log(
                            `✅ agentic-workflow Gate A: rubber-duck critique satisfied one batch ` +
                                `(${pendingTodoBatches.length} remaining)`,
                            { ephemeral: true }
                        );
                    } else {
                        await session.log(
                            "⚠ agentic-workflow Gate A: rubber-duck call did not reference any pending " +
                                "todo batch — gate remains active. Include todo ids/titles in the prompt.",
                            { ephemeral: true }
                        );
                    }
                }

                if (agentType === "code-review" && looksLikeCompletionVerificationPrompt(prompt)) {
                    if (succeeded) {
                        codeReviewRan = true;
                        await session.log("✅ agentic-workflow Gate B: code-review verification complete", {
                            ephemeral: true,
                        });
                    } else {
                        // failed verification → allow retry
                        verificationAutoTriggered = false;
                        await session.log(
                            "⚠ agentic-workflow Gate B: code-review verification failed; will re-prompt",
                            { ephemeral: true }
                        );
                    }
                }

                if (agentType === "general-purpose" && looksLikeCompletionVerificationPrompt(prompt)) {
                    if (succeeded) {
                        generalPurposeVerifyRan = true;
                        await session.log(
                            "✅ agentic-workflow Gate B: general-purpose verification complete",
                            { ephemeral: true }
                        );
                    } else {
                        verificationAutoTriggered = false;
                        await session.log(
                            "⚠ agentic-workflow Gate B: general-purpose verification failed; will re-prompt",
                            { ephemeral: true }
                        );
                    }
                }
            }
        },

        onSessionEnd: async () => {
            if (currentTurnActions.length === 0 && changedFilesThisTurn.size === 0) return;
            const actionList = currentTurnActions.map((a) => `- ${a.action}: ${a.file}`).join("\n");
            const warnings = [];
            if (pendingTodoBatches.length > 0) {
                warnings.push(`⚠ Gate A unsatisfied: ${pendingTodoBatches.length} todo batch(es) lack rubber-duck critique.`);
            }
            if (changedFilesThisTurn.size > 0 && !(codeReviewRan && generalPurposeVerifyRan)) {
                warnings.push(
                    `⚠ Gate B unsatisfied: code-review=${codeReviewRan}, general-purpose=${generalPurposeVerifyRan}`
                );
            }
            const gateStatus = [
                `pending todo batches: ${pendingTodoBatches.length}`,
                `files changed: ${changedFilesThisTurn.size}`,
                `code-review ran: ${codeReviewRan}`,
                `general-purpose verify ran: ${generalPurposeVerifyRan}`,
            ].join(" | ");
            return {
                sessionSummary:
                    `agentic-workflow summary:\n${actionList}\nGates: ${gateStatus}` +
                    (warnings.length ? `\n${warnings.join("\n")}` : ""),
            };
        },
    },
    tools: [],
});

// ===== Idle-time hard gate: auto-inject verification follow-up =====

// Track in-flight tool calls via session events to debounce idle handling.
session.on("tool.execution_start", (event) => {
    const id = event?.data?.toolCallId;
    if (id) inFlightToolCalls.add(id);
    // If a tool starts AFTER we auto-injected, the agent is responding —
    // allow the gate to re-trigger on a future idle if compliance is partial.
    if (verificationAutoTriggered) {
        verificationAutoTriggered = false;
    }
});
session.on("tool.execution_complete", (event) => {
    const id = event?.data?.toolCallId;
    if (id) inFlightToolCalls.delete(id);
});

session.on("session.idle", async () => {
    if (!turnActive) return;
    if (inFlightToolCalls.size > 0) return; // tool calls still settling — wait for next idle
    if (changedFilesThisTurn.size === 0) return;
    if (codeReviewRan && generalPurposeVerifyRan) return;
    if (verificationAutoTriggered) return;
    if (verificationAttempts >= MAX_VERIFICATION_ATTEMPTS) {
        await session.log(
            `🛑 agentic-workflow Gate B: max verification attempts reached (${MAX_VERIFICATION_ATTEMPTS}); ` +
                `gate remains unsatisfied. Manual follow-up required.`,
            { level: "warning" }
        );
        return;
    }

    verificationAutoTriggered = true;
    verificationAttempts += 1;

    const fileList = Array.from(changedFilesThisTurn)
        .slice(0, 30)
        .map((f) => sanitizeForPrompt(f, 200))
        .filter((f) => f.length > 0)
        .join(", ");
    const remaining = [
        !codeReviewRan && "code-review",
        !generalPurposeVerifyRan && "general-purpose",
    ]
        .filter(Boolean)
        .join(" + ");

    await session.log(
        `🛡 agentic-workflow Gate B: auto-injecting verification follow-up (attempt ` +
            `${verificationAttempts}/${MAX_VERIFICATION_ATTEMPTS}, pending: ${remaining})`,
        { ephemeral: true }
    );

    const codeReviewBlock = !codeReviewRan
        ? `- task(agent_type="code-review", description="Verify changes", name="gate-b-codereview", ` +
          `prompt="Review and verify the changes made this turn to: ${fileList}. Check for bugs, ` +
          `logic errors, security issues, and confirm the changes are COMPLETE — not stopped midway, ` +
          `not hallucinated. Surface only material findings.")\n`
        : "";
    const generalPurposeBlock = !generalPurposeVerifyRan
        ? `- task(agent_type="general-purpose", description="Validate completeness", ` +
          `name="gate-b-validation", prompt="Validate that the implementation of changes to: ` +
          `${fileList} is COMPLETE. Confirm all claimed changes actually exist on disk, the code ` +
          `compiles/lints cleanly, and behavior matches the user's original request. Report any ` +
          `gaps, fabricated references, or work that appears to have stopped midway.")\n`
        : "";

    const followUp =
        `${AUTO_INJECT_PREFIX} Files modified this turn: ${fileList}. Per the agentic-workflow ` +
        `extension policy, you MUST now run the following verification sub-agents in PARALLEL ` +
        `(single response, two task tool calls):\n${codeReviewBlock}${generalPurposeBlock}` +
        `\nRun them in the same response. Then summarize their findings and any follow-up actions.`;

    // Defer to next tick to avoid re-entrancy with the idle event.
    setTimeout(() => {
        Promise.resolve(session.send({ prompt: followUp })).catch(async (e) => {
            // Roll back so a future idle can retry.
            verificationAutoTriggered = false;
            await session.log(`agentic-workflow auto-inject error: ${e}`, { level: "error" });
        });
    }, 0);
});
