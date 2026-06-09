import assert from "node:assert/strict";
import test from "node:test";

import { progressMemoryLabel, progressStateLabel, progressToolLabel, progressValidationLabel } from "./progress.ts";

test("progressToolLabel explains internal tools in Vietnamese", () => {
  assert.equal(progressToolLabel("pattern.match", "running"), "Đang đối chiếu cách cục");
  assert.equal(progressToolLabel("pattern.match", "completed"), "Đã đối chiếu cách cục");
  assert.equal(progressToolLabel("time.layers.get", "running"), "Đang xác định lớp vận hạn");
  assert.equal(progressToolLabel("knowledge.search", "completed"), "Đã tra cứu tri thức luận giải");
  assert.equal(progressToolLabel("unknown.tool", "running"), "Đang xử lý thêm dữ liệu");
});

test("progress labels hide implementation names", () => {
  const labels = [
    progressStateLabel("Starting OpenCode analysis agent"),
    progressToolLabel("pattern.match", "running"),
    progressMemoryLabel("baseline.menh_tai_quan_di"),
    progressValidationLabel("pass"),
  ];

  for (const label of labels) {
    assert.equal(label.includes("OpenCode"), false);
    assert.equal(label.includes("pattern.match"), false);
    assert.equal(label.includes("baseline"), false);
  }
});

test("progressStateLabel translates known backend states", () => {
  assert.equal(progressStateLabel("Anchored chart and analysis session"), "Đã chuẩn bị lá số và phiên luận giải");
  assert.equal(progressStateLabel("Checking baseline analysis memory"), "Đang kiểm tra phần tổng luận đã lưu");
  assert.equal(progressStateLabel("Ensuring whole-chart baseline exists before specific analysis"), "Đang bảo đảm có nền tổng quan trước khi luận chi tiết");
});
