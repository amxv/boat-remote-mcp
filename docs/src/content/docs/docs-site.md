---
title: Documentation site
description: Build or host the optional Astro/ZueDocs documentation for Boat Remote MCP.
order: 4
category: Operations
summary: Local preview, Markdown content and isolated static deployment.
---

The documentation app is independent of the API and lives in `docs/`.

```bash
make docs-install
make docs-dev
```

Articles are under `docs/src/content/docs/`. Navigation and branding are in `docs/src/data/docs.ts`. Run `make docs-check` and then `make docs-build` sequentially before submitting changes.

To host the static output, use a separate Vercel project with root directory `docs` and framework preset **Astro**, or deploy the generated `docs/dist/` directory to a static host. The docs configuration disables automatic Git deployments; deploy explicitly if desired. Do not share API credentials with this project.
