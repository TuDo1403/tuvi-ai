import assert from "node:assert/strict";
import test from "node:test";

import { advanceReveal } from "./useSmoothStream.ts";

test("advances by whole words from the current cursor", () => {
  const full = "Năm nay sự nghiệp khởi sắc";
  const next = advanceReveal(full, 0, 2);
  assert.equal(full.slice(0, next), "Năm nay");
});

test("never exceeds full length", () => {
  const full = "Mệnh Vô Chính Diệu";
  assert.equal(advanceReveal(full, 0, 999), full.length);
});

test("returns cursor unchanged when wordsToAdd is 0", () => {
  const full = "Tử Vi";
  assert.equal(advanceReveal(full, 2, 0), 2);
});

test("reveals the trailing partial word boundary, not mid-word", () => {
  const full = "Thiên Cơ hội Thái Dương";
  const next = advanceReveal(full, 0, 1);
  assert.equal(full.slice(0, next), "Thiên");
});

test("from a mid-string cursor, advances to the next word boundaries", () => {
  const full = "a bb ccc dddd";
  const afterTwo = advanceReveal(full, 0, 2);
  const afterFour = advanceReveal(full, afterTwo, 2);
  assert.equal(full.slice(0, afterFour), "a bb ccc dddd");
});
