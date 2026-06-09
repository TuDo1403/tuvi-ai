# MCP Vocabulary Cleanup Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace scattered MCP string identifiers, aliases, and schema enums with shared typed vocabulary helpers.

**Architecture:** Add a small `core/textnorm` package for Vietnamese/ascii search normalization and a `core/vocab` package for typed canonical term registries. Update MCP parsing, ID rendering, schema enums, and search helpers to consume those registries without changing public MCP payload values.

**Tech Stack:** Go 1.23, existing `tuvi/internal/core/canon` enums, existing MCP server package.

---

### Task 1: Core Text Normalization

**Files:**
- Create: `api/internal/core/textnorm/textnorm.go`
- Test: `api/internal/core/textnorm/textnorm_test.go`
- Modify: `api/internal/mcpserver/tools/analysis.go`

- [x] Add `NormalizeSearch(value string) string` that lowercases, trims, removes Vietnamese tone marks, maps `đ` to `d`, converts punctuation to spaces, and collapses whitespace.
- [x] Add a focused test for Vietnamese tone folding and punctuation cleanup.
- [x] Replace the MCP-local `normalizeSearch` body with a wrapper around `textnorm.NormalizeSearch` to preserve existing call sites.
- [x] Run `rtk go test ./internal/core/textnorm ./internal/mcpserver` from `api/`.

### Task 2: Typed Canonical Vocabulary

**Files:**
- Create: `api/internal/core/vocab/registry.go`
- Create: `api/internal/core/vocab/terms.go`
- Test: `api/internal/core/vocab/registry_test.go`

- [x] Add generic `Term[T]` and `Registry[T]` helpers with `ID`, `Parse`, `Enum`, `Label`, and `Aliases` behavior.
- [x] Define registries for palace roles, branches, stems, source layers, transforms, reading topics, reading modes, method profiles, calendars, time modes, timeline modes, directions, grains, pattern scopes, transform sources, and analysis statuses.
- [x] Add round-trip tests for role, branch, stem, source layer, and transform registries.
- [x] Run `rtk go test ./internal/core/vocab`.

### Task 3: MCP IDs, Parsing, and Schemas

**Files:**
- Modify: `api/internal/mcpserver/tools/identifiers.go`
- Modify: `api/internal/mcpserver/tools/parse.go`
- Modify: `api/internal/mcpserver/tools/tools.go`
- Test: `api/internal/mcpserver/tools_test.go`

- [x] Replace hard-coded role, branch, stem, source-layer, and transform ID helpers with `vocab` calls.
- [x] Replace role and branch parsing switches with `vocab.Roles.Parse` and `vocab.Branches.Parse`.
- [x] Replace duplicated schema enum literals with `vocab.<Registry>.Enum()`.
- [x] Add schema tests asserting role and branch enums match `vocab`.
- [x] Run `rtk go test ./internal/mcpserver`.

### Task 4: Verification

**Files:**
- All files above.

- [x] Run `gofmt` on changed Go files.
- [x] Run `rtk go test ./internal/core/textnorm ./internal/core/vocab ./internal/mcpserver` from `api/`.
- [x] Run `rtk git diff --stat` and inspect touched files only.
