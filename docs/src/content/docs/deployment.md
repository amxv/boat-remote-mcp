---
title: Deployment
description: Deploy Boat Remote MCP to Vercel and configure your own Keymaster issuer.
order: 3
category: Operations
summary: OAuth registration, scoped Boat credentials, validation and optional documentation hosting.
---

## 1. Set up Keymaster

[Keymaster](https://github.com/amxv/keymaster) is a separate, self-hosted OAuth authorization server. Follow its [setup guide](https://github.com/amxv/keymaster/blob/main/docs/src/content/docs/setup.md) to configure the issuer, storage, signing key and owner passkey. You do not need its signing key or Redis credentials in Boat Remote MCP.

Choose the final MCP endpoint and add it to Keymaster's `KEYMASTER_RESOURCES_JSON`, preserving any existing resources:

```json
[
  {"resource":"https://mcp.example.com/mcp","name":"Boat Remote MCP","scopes":["mcp"]}
]
```

Redeploy Keymaster to apply the registration. The resource URL must match the MCP client URL exactly.

## 2. Configure the MCP project

Create a Vercel project from your fork, with root directory `.` and framework preset **Other**. The root `vercel.json` exposes `/mcp` and the OAuth protected resource metadata routes via `api/mcp.go`.

Set these production environment variables:

| Variable | Value |
| --- | --- |
| `BOAT_API_KEY` | Secret Boat key with only `sandbox.read`, `sandbox.stop`, `sandbox.resume`; restrict machine access if possible |
| `KEYMASTER_ISSUER` | Your issuer origin, e.g. `https://auth.example.com` (no path or trailing slash) |
| `MCP_RESOURCE_URL` | Exact public HTTPS MCP URL, e.g. `https://mcp.example.com/mcp` |
| `KEYMASTER_OWNER_SUBJECT` | The same stable subject configured in Keymaster |

Store the Boat key as a sensitive environment variable. The other settings are not credentials. Never include tokens in a URL or commit them to Git. Rotate expiring Boat keys as required.

Configure your domain in Vercel and deploy with `vercel --prod` from the repository root. Git auto-deployments are enabled for `main` by the API configuration.

## 3. Verify and connect

```bash
curl -i https://mcp.example.com/mcp
keymaster doctor https://mcp.example.com/mcp --issuer https://auth.example.com
```

The first command should return HTTP 401 with a `WWW-Authenticate` OAuth challenge. Doctor checks discovery, token rejection and issuer compatibility. An HTTP 503 indicates missing or invalid server configuration.

Add the exact endpoint in your MCP client's OAuth connector setup and approve the connection through Keymaster. Start with `list_machines`; avoid live lifecycle calls as smoke tests. For a non-Vercel Go host, mount `pkg/server.Handler()` at `/mcp` and both `/.well-known/oauth-protected-resource` and `/.well-known/oauth-protected-resource/mcp`, and supply HTTPS and the same environment configuration yourself.

## Optional docs site

The `docs/` app can be hosted separately. It does not need Boat or OAuth secrets. Git auto-deployments are disabled in its own Vercel configuration; choose a separate project and deployment workflow if desired.
