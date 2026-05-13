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

### 3. Documentation Update — SOFT GATE C (extension-enforced)
Documentation belongs in `/docs/` per OSS CLI conventions (gh, kubectl, terraform). Keep `README.md` LEAN.

**`README.md` scope** — only these sections, kept brief:
- Title + one-line description
- Brief overview (≤ 3 sentences)
- Installation (a few commands)
- Quick Start (3–5 representative commands)
- Link to `/docs/README.md` for everything else
- License

Target: ≤ ~100 lines. Do NOT add deep guides, full command references, configuration walk-throughs, or compliance narratives to `README.md`.

**`/docs/` scope** — all deep documentation lives here:
- `/docs/README.md` — docs hub / table-of-contents linking to every guide
- `/docs/<topic>.md` — one markdown file per topic (kebab-case names)
  - Examples: `architecture.md`, `authentication.md`, `configuration.md`, `commands.md`, `tls-certificates.md`, `security-audit.md`, `compliance.md`, `building.md`, `contributing.md`
- `/docs/*.svg` — all diagrams; referenced from the relevant `.md` guide

**Rules:**
- New `.md` documentation files MUST be created under `/docs/`, not at the repo root. The only root markdowns permitted are: `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE` / `LICENSE.md`, `NOTICE` / `NOTICE.md` (case-insensitive).
- SVG diagrams MUST live under `/docs/`. The extension will prompt for confirmation if you try to create/edit an SVG anywhere else.
- The extension will prompt for confirmation (`permissionDecision: "ask"`) before allowing creation/editing of any other root-level `.md` file.
- Every new `/docs/<topic>.md` MUST be linked from `/docs/README.md`.
- SVG diagrams always go in `/docs/`. Reference them from the relevant topic guide; do not duplicate diagrams inline in `README.md`.
- Inline code comments still go in source files for complex logic.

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
