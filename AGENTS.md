# Lockness agent guidance

## Purpose

Lockness is a minimal, local-first CLI/TUI agent harness written in Go. It targets small local models (4-8 billion parameters) with low context windows (16k tokens, with 32k as the maximum).

**Inspiration** : coding agentic harnesses like OpenCode, Mistral's Vibe CLI, Pi.

## Done

- Initialized the repository and README.
- Added this agent guidance file.
- Scaffolded the Go project and main entrypoint.

## Plan

1. Define a minimal configuration and capability model. Every external connection, tool, and MCP server must be disabled by default and explicitly enabled.
2. Build the first local-only vertical slice: configuration, local model connectivity, and the essential toggleable tools.
3. Keep the tool surface small, configurable, and limited to essential functionality to reduce token use.
4. Add sandboxing options after the first version is working.

## Project structure and tooling

Current structure:

```text
AGENTS.md
README.md
justfile
go.mod
go.sum
.gitignore
.vscode/settings.json
cmd/
internal/
```

Tooling: Go, a local model runtime such as Ollama, and optional SearXNG for web search. The Go project layout should remain minimal and evolve only as the harness requires.

## Tool policy

All tools and MCP servers are opt-in, configurable, independently toggleable, and off by default. The initial tool set is:

- File reading
- File search
- File writing
- Whitelisted command execution
- Web search through SearXNG

No tool or MCP server should be enabled implicitly.

## Constraints

- **Privacy:** all outside connections must be opt-in. Prevent data leaks; remain local by default and send no data externally unless explicitly enabled.
- **Token efficiency:** minimize tool definitions, context, and dependencies. Design for 4-8B parameter models, 16k context, and a hard maximum of 32k.
- **Configurability:** tools and MCP servers must be opt-in, configurable, and limited to the essential set.
- **Sandboxing:** add sandboxing options after the first working version.
- **Scope:** personal use only; not production-ready.

## Working instructions

**General instruction** :
- Do only **one step at a time** : always plan before acting, and sum up what was done during this step. Planning count as a step.
- Use the `justfile` for all non-destructive commands, including Git. If a command has no recipe, ask before using a direct fallback.
- Stop and ask before running destructive or state-discarding commands, such as `git reset --hard`, `git clean -fd`, or force-pushes.
- Edit on `dev` by default. Ask before committing or pushing.
- Before pushing to `main`, run `just test`, `just vet`, and `just build`; all must pass. Ask for approval before pushing to `main`.
- If requirements are unclear or a risk is uncertain, stop and ask for details. Clearly state all assumptions and potential errors in your response. The goal is a well-founded app, not a hastily done, unstable piece of software.


**Task-completion report**, must be enforced:
- After every finished task, including tasks that changed no code, provide a chat-only report. Start with a concise overview of what actually changed, the affected files or components, and any relevant verification result. If nothing changed, say so explicitly.
- If the task added or renamed a function, changed a function body, or added or changed a loop or branch, include a logic tree for the affected function set. Show direct sub-function calls as `caller` → `callee`, and nest loops and branches under the function that contains them.
- Identify every function, loop, and branch uniquely with `path/to/file.go:start-end:name`. The file and line range must locate the entry exactly; the name is a human-readable label.
- Give each tree entry a concise technical description of its responsibility, arguments, return values, side effects, or loop/branch condition and action, together with exact source references. Do not paste source code unless the user explicitly requests it.
- Put the overview before the logic tree. For tasks without the structural changes listed above, omit the tree and keep the report concise. Do not write the report to a file.

**Code instructions**, must be enforced :
- Every function must do one and only one thing : divide in multiple subfunction a complex function, even if they are used only once.
- Avoid monolithic code, prefer semantic-friendly code.
- Document every code element—including unchanged code—with concise documentation written for human reviewers.
    - describe each function arguments ;
    - it is not necessary to reference the code item when documenting itself ;
    - be sure to use backticks \` when reference codes 
    - _e.g_: documenting `sum(a int, b int)` can be "Adds two `int`s, `a` and `b`, and returns their sum". 
- prefer concise full name over abbreviations for function, variable, structures, fields name. _E.g_: `model` instead of `m`, `builder` instead of `b`, `context` instead of `ctx`.
