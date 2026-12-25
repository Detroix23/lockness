# Lockness agent guidance

## Purpose

Lockness is a minimal, local-first CLI/TUI agent harness written in Go. It targets small local models (4-8 billion parameters) with low context windows (16k tokens, with 32k as the maximum).

## Done

- Initialized the repository and README.
- Added this agent guidance file.
- No harness implementation exists yet.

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
.gitignore
.vscode/settings.json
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
