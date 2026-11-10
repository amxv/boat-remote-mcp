# Boat Remote MCP

Private, narrowly scoped Streamable HTTP MCP server for listing and controlling **existing** Boat machines from ChatGPT. Deployed as a single Go Vercel Function.

## Three tools

| Tool | Arguments | Capability |
| --- | --- | --- |
| `list_machines` | none | List all visible existing VMs, including stopped ones, and their deadlines/snapshot status |
| `get_machine` | `machine_id` | Inspect state, hardware, health, deadline, snapshot status and lifetime compute usage/cost |
| `control_machine` | `machine_id`, `action` (`stop` or `resume`) | Request a normal snapshot-preserving stop or resume with **existing** size/TTL/environment |

Stop and resume are asynchronous. The response says whether Boat accepted the operation. Call `get_machine` afterward to observe when it is finished. A stopped VM has no running Zodex tunnel until resumed.

The API deliberately cannot create/delete/fork/resize machines, force-stop, change TTL, issue arbitrary Boat API requests, run commands, retrieve files, or handle credentials.

## API key permissions

Create a **scoped Boat API key** granting precisely:

- `sandbox.read`
- `sandbox.stop`
- `sandbox.resume`

Leave all other checkboxes off. Account keys can see the active Boat wallet; an optional restriction to specific sandbox IDs limits visibility and actions to those machines. Tokens expire based on their configured TTL and need rotation. Store the key in Vercel as `BOAT_API_KEY`, never in source or GitHub secrets.

## Connection security

The MCP endpoint is `https://<your-vercel-domain>/mcp?key=<separate-random-MCP-key>` with **No authentication** selected in ChatGPT's custom MCP setup. Vercel holds that independently random key in `MCP_API_KEY`.

The two keys are separate:

- `BOAT_API_KEY` is sent as a bearer token **only from Vercel to Boat**.
- `MCP_API_KEY` is the secret required in the query string to invoke this MCP from ChatGPT.

Never put the real Boat token in the URL or repository. A query-string secret may be visible to HTTP intermediaries and should be treated like a password. The handler rejects missing/incorrect/multiple query keys and fails closed when either server-side variable is absent; it never logs keys or authenticated URLs.

## Development

Requirements: Go 1.26+, official Go MCP SDK.

```bash
make check
```

Tests exercise the stateless MCP JSON-RPC handshake, exact tool list, scope enforcement, error redaction, pagination, usage results, stop/resume payload restrictions, and API authentication with a fake Boat server.

## Deployment

The root `api/mcp.go` file is the only Vercel Go Function. Configure:

1. New Vercel project with Root Directory `.` and Framework Preset **Other**.
2. Production environment variables `BOAT_API_KEY` and `MCP_API_KEY`.
3. Production deploy with `vercel --prod --yes`.
4. Connect ChatGPT's custom MCP server to the production `/mcp?key=...` endpoint, with **No authentication**.

The project does not need the local Boat CLI after deployment. It calls Boat's HTTP API directly.

## Optional docs

The upstream Go MCP template's Astro/ZueDocs source remains under `docs/`, but **the docs site is not deployed**. You can configure a separate docs project later.

## License

Apache-2.0 (inherited from [go-mcp-template](https://github.com/amxv/go-mcp-template)).
