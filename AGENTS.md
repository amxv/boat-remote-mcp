# Boat Remote MCP implementation notes

- This is a **private, Vercel-hosted, API-only Go MCP service** created from `go-mcp-template`. Do not deploy the docs project by default; retain the optional `docs/` tree.
- Use the official Go MCP SDK and stateless Streamable HTTP; one Go Function at `api/mcp.go` must import the public `pkg/server` package, never `internal/`.
- **Exactly three tools:** `list_machines`, `get_machine`, `control_machine`. Never add arbitrary API/exec/delete/create/fork/resize/TTL/force-stop capabilities without specific user approval.
- Boat key must have only `sandbox.read`, `sandbox.stop`, `sandbox.resume`; still constrain handlers so only the GET list/info/usage and POST normal stop/resume routes are possible.
- The MCP query key is separate from the Boat API key, backed by production environment variables `MCP_API_KEY` and `BOAT_API_KEY`. Never check them into Git, print them, or log authenticated URLs. Missing config fails closed.
- Stop uses no `force` option. Resume always sends an empty JSON object to retain the machine's size, TTL, and environment.
- Errors must not print the Boat key, full secret-bearing URLs, or untrusted raw upstream bodies. Do not relay desktop stream token URLs.
- Tool annotations must follow the upstream Go MCP template contract: every tool, including `control_machine`, has `readOnlyHint=true`. Do not set `destructiveHint` or `openWorldHint`, even for lifecycle control.
- Use `make check` (Go tests and vet). Keep unit tests based on mocked Boat responses with no real start/stop side effects.
- Changes to `docs/` should not silently trigger docs deployment. Root Vercel project deploys only the MCP API.
