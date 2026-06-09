import assert from "node:assert/strict";
import test from "node:test";

import { normalizeStreamedMarkdown } from "./markdown.ts";

test("normalizeStreamedMarkdown puts prose lines and first heading on separate markdown blocks", () => {
  const input = [
    "Đang dựng lại phần nguyên cục từ dữ liệu sinh gốc và chỉ xét cấu trúc lá số, không đưa vận hạn hay năm hiện tại vào bài luận.",
    "Đã có các trục chính: Mệnh tại Mùi, Thân cư Quan Lộc tại Hợi, Phúc Đức tại Dậu, Tật Ách tại Dần; tiếp theo tôi đối chiếu từng trục trọng yếu để tránh luận từ sao rời rạc.",
    "## 1. Nhận định thẳng",
  ].join("");

  assert.equal(
    normalizeStreamedMarkdown(input),
    [
      "Đang dựng lại phần nguyên cục từ dữ liệu sinh gốc và chỉ xét cấu trúc lá số, không đưa vận hạn hay năm hiện tại vào bài luận.",
      "",
      "Đã có các trục chính: Mệnh tại Mùi, Thân cư Quan Lộc tại Hợi, Phúc Đức tại Dậu, Tật Ách tại Dần; tiếp theo tôi đối chiếu từng trục trọng yếu để tránh luận từ sao rời rạc.",
      "",
      "## 1. Nhận định thẳng",
    ].join("\n"),
  );
});
