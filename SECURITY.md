# Security policy

## Reporting a vulnerability

Report suspected vulnerabilities privately via [GitHub private vulnerability reporting](https://github.com/amxv/boat-remote-mcp/security/advisories/new) when enabled. If that option is unavailable, contact the maintainer privately through their GitHub profile before sharing technical details. Do not post exploit details, credentials, or live deployment URLs in a public issue.

Include the affected revision, impact, reproduction steps using synthetic data, and suggested mitigation if available. Do not test against someone else's deployment without authorization.

## Deployment responsibilities

- Use your own trusted Keymaster issuer, exact HTTPS resource URL, and matching owner subject. This server is single-owner; it does not isolate multiple users or tenants.
- Use a Boat key restricted to `sandbox.read`, `sandbox.stop`, and `sandbox.resume`; narrow machine access when supported. Never grant arbitrary API, create, delete or force-stop permissions.
- Keep Boat keys, Keymaster signing keys, and access tokens out of source, URLs, logs and documentation. Rotate credentials if exposure is suspected.
- Stop and resume change machine state and can interrupt work or incur charges. Require appropriate client-side approval; tool annotations are not an authorization boundary.
- Keymaster access tokens are checked offline using cached signing keys, with a maximum token lifetime of one hour. Revoking a client grant does not necessarily invalidate already-issued tokens immediately. Consult the upstream [Keymaster security guide](https://github.com/amxv/keymaster/blob/main/docs/src/content/docs/security.md).
- Keep the server and generated Keymaster verifier updated. Review upstream dependency advisories and run `make check` before deploying changes.

Security reports should target the current `main` branch; this project does not promise maintenance of historical revisions.
