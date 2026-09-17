import assert from "node:assert/strict";
import test from "node:test";

import { vi } from "./vi.ts";
import { resolveMessage } from "./t.ts";

test("catalog exposes the four shell tabs", () => {
  for (const key of ["chat", "chart", "history", "account"]) {
    assert.equal(typeof resolveMessage(vi as never, `shell.tabs.${key}`), "string");
  }
});

test("catalog has the offline + restored toasts", () => {
  assert.ok(resolveMessage(vi as never, "toast.offlineSample"));
  assert.ok(resolveMessage(vi as never, "toast.restored")?.includes("{year}"));
});

test("inspector ask CTA exists", () => {
  assert.ok(resolveMessage(vi as never, "inspector.askPalace"));
});
