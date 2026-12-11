# Boat Remote MCP

A self-hosted Model Context Protocol (MCP) server for inspecting and controlling existing [Boat](https://boat.dev) cloud machines from an AI assistant. Written in Go, with stateless Streamable HTTP and OAuth authentication via [Keymaster](https://github.com/amxv/keymaster).

Run your own deployment with your own Boat API key and Keymaster issuer. No local Boat CLI, session database, or hosted service operated by this project is required.

## Tools

| Tool | Arguments | Capability |
| --- | --- | --- |
| `list_machines` | none | List existing VMs, including stopped machines, and their state, deadlines and snapshot availability |
| `get_machine` | `machine_id` | Inspect hardware, health, snapshot status and lifetime compute usage/cost |
| `control_machine` | `machine_id`, `action` (`stop` or `resume`) | Request a normal snapshot-preserving stop or resume with existing size, TTL and environment |

Stop and resume are asynchronous; call `get_machine` afterward to verify completion. Stopping interrupts running workloads; resuming can incur compute charges. The server cannot create, delete, fork, resize or force-stop machines, change TTL, run commands, retrieve files, or proxy arbitrary API requests.

## Quickstart

Prerequisites: a Boat account, a scoped Boat API key, a deployed Keymaster issuer with an enrolled owner, and a Vercel account for the supported deployment path.

1. Create a Boat API key with only `sandbox.read`, `sandbox.stop` and `sandbox.resume`. Restrict it to specific machines if possible.
2. Deploy your own [Keymaster](https://keymaster.ashray.xyz/docs/setup) authorization server. There is nothing to register there: keymaster adds this server the first time you approve a connection to it.

3. Clone or fork this repository and create a Vercel project with root directory `.` and framework preset **Other**. Configure the following production environment variables:

   | Variable | Example / purpose |
   | --- | --- |
   | `BOAT_API_KEY` | Your scoped Boat API key (secret) |
   | `KEYMASTER_ISSUER` | `https://auth.example.com` (HTTPS origin, no trailing slash) |
   | `MCP_RESOURCE_URL` | `https://mcp.example.com/mcp` (exact public endpoint) |
   | `KEYMASTER_OWNER_SUBJECT` | The same stable owner identifier configured in Keymaster |

4. Deploy with `vercel --prod` from the repository root. Verify the unauthenticated endpoint returns a `401` OAuth challenge before connecting a client:

   ```bash
   curl -i https://mcp.example.com/mcp
   keymaster doctor https://mcp.example.com/mcp --issuer https://auth.example.com
   ```

   Install doctor with `go install github.com/amxv/keymaster/cmd/keymaster@latest`.

5. Add the `/mcp` URL to a compatible MCP client (such as ChatGPT or Claude) using OAuth, then sign in to your own Keymaster instance with your passkey. The first time, keymaster marks the request **New server**; approving it adds the server and connects the client. Do not append secrets to the URL.

See the [deployment guide](docs/src/content/docs/deployment.md) and [architecture](docs/src/content/docs/architecture.md) for details.

## Security model

The MCP endpoint verifies Keymaster-issued access tokens against the configured issuer, exact audience, owner subject, signature, expiry and required `mcp` scope. Missing configuration fails closed. Boat credentials remain server-side and are not passed to MCP clients. Desktop access URL fields are excluded from tool responses. This is a single-owner integration, not a multi-tenant authorization service; every accepted client can use the permissions of the configured Boat key.

Keep credentials out of Git, client configuration and logs. Rotate scoped keys before expiration. See [SECURITY.md](SECURITY.md) for reporting and deployment guidance.

## Development

Requires Go 1.26+. The official Go MCP SDK provides the transport and tool schemas.

```bash
make check  # Go tests and vet
```

Tests use a mock Boat API and test OAuth issuer; no real machines or credentials are needed. The reusable handler is `pkg/server.Handler()`, exposed as a single Go Function in `api/mcp.go`. Token verification uses Keymaster's Go package `github.com/amxv/keymaster/resource`; see its [integration guide](https://keymaster.ashray.xyz/docs/protect-a-server).

The optional Astro/ZueDocs documentation site is independent of the API:

```bash
make docs-install
make docs-check
make docs-build
make docs-dev
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines.

## License

Apache-2.0. Built from [go-mcp-template](https://github.com/amxv/go-mcp-template). See [LICENSE](LICENSE).
