---
title: Quickstart
description: Connect your own Boat account to an OAuth-protected MCP server.
order: 1
category: Start
summary: Scoped Boat credentials, Keymaster sign-in, deployment and first tool calls.
---

## Prerequisites

- A Boat account with existing machines.
- A scoped Boat API key granting only `sandbox.read`, `sandbox.stop` and `sandbox.resume`. Restrict machine IDs if possible.
- Your own [Keymaster](https://github.com/amxv/keymaster) issuer, with owner enrollment complete.
- A Vercel account and CLI for deployment. Go 1.26+ is required for local checks.

## Deploy and connect

Clone or fork [Boat Remote MCP](https://github.com/amxv/boat-remote-mcp). Run `make check` to test locally without any real Boat credentials.

Choose an HTTPS endpoint, for example `https://mcp.example.com/mcp`. Follow the [deployment guide](/docs/deployment) to configure the server and deploy to Vercel. Nothing is registered in Keymaster: you approve the server the first time a client connects.

In an OAuth-capable MCP client, add the endpoint URL and authorize it through Keymaster. Do not put a key in the URL.

## Available tools

| Tool | Example arguments | Result |
| --- | --- | --- |
| `list_machines` | `{}` | Existing machines, including stopped machines |
| `get_machine` | `{"machine_id":"bx_23456789"}` | Machine details and lifetime usage |
| `control_machine` | `{"machine_id":"bx_23456789","action":"resume"}` | Whether Boat accepted the lifecycle request |

The example machine ID is synthetic. Use `list_machines` to discover your actual machines. Only request stop or resume for a machine you intend to control. These operations are asynchronous; use `get_machine` to check completion. Stop interrupts workloads and resume can incur charges.
