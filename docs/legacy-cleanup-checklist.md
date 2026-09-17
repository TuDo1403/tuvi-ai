# Legacy Asset Cleanup Checklist

This file tracks cleanup verification for root-level legacy assets that are no longer part of the
active API/MCP request path.

- [x] Confirmed active runtime stack uses `api/` binaries (`tuvi-api`, `tuvi-mcp`) and `web/`.
- [x] Confirmed no active `api/`, `web/`, or runtime code references `prompts/`.
- [x] Confirmed no active `api/`, `web/`, or runtime code references `tools/`.
- [x] Confirmed MCP `knowledge.search` reads from `data/preprocessed` via `TUVI_KNOWLEDGE_ROOT`.
- [x] Mounted `data/preprocessed` into API container and added `TUVI_KNOWLEDGE_ROOT` default in
  root `docker-compose.yml` for deterministic container behavior.
- [x] Remove `prompts/` directory after confirming no runtime/code dependencies.
- [x] Remove `tools/` directory after confirming no runtime/code dependencies.

Last updated: 2026-06-08.
