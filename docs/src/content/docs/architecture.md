---
title: Architecture
description: Understand OAuth validation, the stateless MCP transport and the narrow Boat API boundary.
order: 2
category: Design
summary: Request flow, access control, tool capabilities and implementation structure.
---

## Request flow

```text
MCP client
  |  Authorization: Bearer <Keymaster access token>
  v
api/mcp.go                 Vercel Go Function
  |
  v
pkg/server/server.go       Authentication + HTTP
  |-- keymaster/resource   Verify JWT using issuer JWKS (Go module)
  v
pkg/server/tools.go        Stateless MCP tool handlers
  |-- list_machines
  |-- get_machine
  |-- control_machine
  v
pkg/server/boat.go         Fixed Boat API routes
  |  Authorization: Bearer <Boat API key>
  v
Boat API
```

The official Go MCP SDK handles Streamable HTTP in stateless mode with JSON responses. The fixed tool list does not advertise list-change subscriptions. No session database is required in this server.

## OAuth boundary

The server accepts Keymaster ES256 access tokens only for the configured issuer, exact resource audience, owner subject and required `mcp` scope. Token lifetime is limited to one hour. Public signing keys are fetched from the configured issuer and cached; the verifier refuses private network destinations and redirects. The protected resource metadata routes are public by design. Unauthenticated MCP requests receive a `401` challenge; missing configuration returns `503`.

This is a single-owner service. OAuth clients authorized for this resource share the configured Boat key's permissions. The verifier is generated from [Keymaster](https://github.com/amxv/keymaster), not an OAuth authorization server of its own.

## Boat API boundary

Only list, detail, usage, normal stop and resume routes are implemented. Machine IDs are validated; lifecycle actions are restricted to stop or resume. Stop does not request force mode. Resume sends an empty object to preserve existing settings. The response selects explicit machine fields rather than returning complete upstream objects, excluding desktop URL fields.

Lifecycle requests change external machine state; a successful response means the operation was accepted, not that it finished. Tool annotations are client metadata, not permissions. The Boat API key is the upstream permission boundary; keep it scoped to the required actions and machines.

## Source layout

`api/mcp.go` is the Vercel entrypoint. `pkg/server` is importable for other Go HTTP integrations. Token verification comes from the `github.com/amxv/keymaster/resource` module. Tests use a mock upstream and a test issuer. The optional `docs/` app is independent of API credentials.
