import assert from "node:assert/strict";
import test from "node:test";

import { currentActivity } from "./activity.ts";

test("returns the last step while running", () => {
  assert.equal(currentActivity(["Đang tổng hợp", "Đang đối chiếu cách cục"]), "Đang đối chiếu cách cục");
});

test("returns empty string when no steps", () => {
  assert.equal(currentActivity([]), "");
});
