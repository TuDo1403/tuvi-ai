import assert from "node:assert/strict";
import test from "node:test";

import { BREAKPOINTS, isDesktopWidth } from "./useMediaQuery.ts";

test("desktop threshold is 1024", () => {
  assert.equal(BREAKPOINTS.desktop, 1024);
});

test("isDesktopWidth is inclusive at 1024", () => {
  assert.equal(isDesktopWidth(1023), false);
  assert.equal(isDesktopWidth(1024), true);
  assert.equal(isDesktopWidth(1440), true);
});
