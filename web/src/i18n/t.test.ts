import assert from "node:assert/strict";
import test from "node:test";

import { interpolate, resolveMessage } from "./t.ts";

const dict = {
  shell: { tabs: { chat: "Luận giải", chart: "Lá số" } },
  toast: { restored: "Đã khôi phục lá số · lưu niên {year}" },
};

test("resolveMessage resolves a nested dot path", () => {
  assert.equal(resolveMessage(dict, "shell.tabs.chat"), "Luận giải");
});

test("resolveMessage returns null for a missing path", () => {
  assert.equal(resolveMessage(dict, "shell.tabs.missing"), null);
});

test("resolveMessage returns null when the path stops at an object", () => {
  assert.equal(resolveMessage(dict, "shell.tabs"), null);
});

test("interpolate replaces named placeholders", () => {
  assert.equal(
    interpolate("Đã khôi phục lá số · lưu niên {year}", { year: 2026 }),
    "Đã khôi phục lá số · lưu niên 2026",
  );
});

test("interpolate leaves unknown placeholders intact", () => {
  assert.equal(interpolate("xin chào {name}", {}), "xin chào {name}");
});
