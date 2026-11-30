---
type: "query"
date: "2026-10-28T06:01:16.027038+00:00"
question: "check why paperclip ai api is failing"
contributor: "graphify"
outcome: "dead_end"
---

# Q: check why paperclip ai api is failing

## Answer

Expanded from graph vocabulary: [paper, clip, api, image, generate, provider, request, response, error, server]. Graph traversal was a dead end for this runtime-only failure. Live evidence shows Paperclip 2026.1023.0 GET /api/health returns 200, while codex_local runs fail curl requests to the correct 127.0.0.1:3100 API URL. The affected agent has dangerouslyBypassApprovalsAndSandbox=true, but run metadata reports permissionMode=approve-all and ACP-style tool execution, so the effective runner remains network-sandboxed. This matches the known Paperclip loopback-sandbox failure pattern; it is not an API outage or auth error.

## Outcome

- Signal: dead_end