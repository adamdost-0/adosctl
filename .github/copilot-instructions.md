# adosctl — Copilot Workflow Instructions

## Mandatory Workflow

After completing **any** code changes in this repository, you **MUST** perform all of the following steps in order. Do not skip steps. Label each step clearly in your output.

The `.github/extensions/agentic-workflow` extension enforces two **HARD gates** programmatically. Soft instructions in this doc are reinforced by the extension at runtime via permission denials and auto-injected verification prompts.

### 1. Code Generation
Complete the user's requested code changes fully.

### 1a. ToDo Acceptance-Criteria Critique — HARD GATE A (extension-enforced)
When you INSERT new rows into the SQL `todos` table, you **MUST** invoke a rubber-duck sub-agent via the `task` tool to critique the acceptance criteria before any todo moves to `in_progress`.

- The extension queues each INSERT INTO todos batch and tracks pending critiques.
- Your rubber-duck prompt MUST reference the inserted todos by id/title/description so the extension can confirm the critique targets the right batch.
- The extension will **DENY** any `UPDATE todos SET status = 'in_progress'` while a batch remains uncritiqued.
- Recommended question: *"Are the acceptance criteria for these todos clear, testable, scoped, and free of hidden assumptions?"*

### 2. Code Security Review
Review ALL code you generated or modified for:
- Injection vulnerabilities (SQL, command, path traversal)
- Hardcoded secrets or credentials
- Insecure defaults (weak crypto, open CORS, debug flags)
- Input validation gaps
- Dependency risks

Output a brief security assessment with findings or an explicit "No issues found."

### 3. Documentation Update
Identify and update any documentation affected by the code changes:
- Inline code comments for complex logic
- README.md if public interfaces, commands, or flags changed
- Update the Project Structure section in README.md if files were added or removed
If no documentation updates are needed, state why.

### 4. Diagram Update
If the changes affect architecture, data flow, command tree, or component relationships:
- Update the relevant SVG diagrams in `docs/` (architecture.svg, auth-flow.svg, command-tree.svg)
- Add new SVG diagrams if a new subsystem is introduced
If no diagram updates are needed, state why.

### 4a. End-of-Turn Completion Verification — HARD GATE B (extension-enforced)
If you modified any files this turn (via `create`/`edit` tools or shell writes such as `Set-Content`, `Out-File`, redirects, or `tee`), you **MUST** spawn TWO sub-agents in parallel before ending the turn:

- `task(agent_type="code-review", ...)` — bugs/logic/security review of the changed files.
- `task(agent_type="general-purpose", ...)` — verify the implementation is COMPLETE, not stopped midway, not hallucinated. Confirm all claimed changes exist on disk and behavior matches the user's request.

Both prompts must explicitly state verify-and-completeness intent (use keywords like *verify*, *complete*, *hallucination*, *not stopped midway*). Run them in the same response (parallel `task` tool calls).

If you go idle without running both, the extension will auto-inject a follow-up prompt with a per-process nonce sentinel forcing you to spawn the sub-agents. Up to two auto-injection attempts are made before the gate is logged as unsatisfied.

### 5. Workflow Summary
Output a summary table of each action performed:

| Step | Action Taken | Files Affected |
|------|-------------|----------------|
| ... | ... | ... |

List every step above with what was done and which files were touched.

## Project Context

- **Language:** Go (module: `github.com/adamdost-0/adosctl`)
- **Target:** Azure DevOps Server on-premises (air-gapped, STIG-hardened, DoD IL4-IL6)
- **Diagrams:** SVG files in `docs/` — referenced from README.md
- **Config:** `~/.adosctl/config.toml` via Viper
- **Auth:** PAT and NTLM (Kerberos/SSPI planned)
- **Output:** table | json | yaml | csv via `internal/output/formatter.go`
