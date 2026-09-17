// Client-side color helpers. StarDTO.element is the source of truth for star
// ngũ hành; unknown API elements intentionally render neutral rather than using
// guessed prototype metadata.

export type NguhanhElement = "Kim" | "Mộc" | "Thủy" | "Hỏa" | "Thổ";

// CSS variable for each element
export const ELEMENT_COLOR: Record<string, string> = {
  Kim: "var(--kim)",
  Mộc: "var(--moc)",
  Thủy: "var(--thuy)",
  Hỏa: "var(--hoa)",
  Thổ: "var(--tho)",
};

export function elementColor(element: string | undefined): string | undefined {
  if (!element) return undefined;
  return ELEMENT_COLOR[element];
}

// Sát tinh (hung stars) go in the right column
export const SAT_SET = new Set([
  "Kình Dương", "Đà La", "Hỏa Tinh", "Linh Tinh",
  "Địa Không", "Địa Kiếp", "Thiên Hình", "Đại Hao",
  "Tiểu Hao", "Kiếp Sát", "Thiên Khốc", "Thiên Hư",
  "Tang Môn", "Bạch Hổ", "Quan Phù", "Quan Phủ",
  "Tuế Phá", "Phá Toái", "Thiên Sứ", "Thiên Thương",
  "Cô Thần", "Quả Tú", "Phục Binh", "Bệnh Phù",
  "Điếu Khách", "Phi Liêm", "Thiên Riêu",
]);

const SAT_SET_NORMALIZED = new Set([...SAT_SET].map(normalizeName));

export function isMaleficStar(name: string): boolean {
  return SAT_SET_NORMALIZED.has(normalizeName(name));
}

// Tứ Hóa transform label → CSS variable suffix
export const HOA_CLASS: Record<string, string> = {
  "Lộc": "loc",
  "Quyền": "quyen",
  "Khoa": "khoa",
  "Kỵ": "ky",
};

export function transformClass(label: string): string | undefined {
  return HOA_CLASS[transformShortLabel(label)];
}

export function transformShortLabel(label: string): string {
  return label.replace(/^\s*[A-ZĐ]\.\s*/i, "").replace(/^Hóa\s+/i, "").trim();
}

function normalizeName(value: string): string {
  return value.trim().toLocaleLowerCase("vi-VN");
}

// Brightness label map
export const BRIGHTNESS_LABEL: Record<string, string> = {
  M: "Miếu", V: "Vượng", Đ: "Đắc", B: "Bình", H: "Hãm",
};

// Brightness → glow intensity
export const BRIGHTNESS_LUM: Record<string, string> = {
  M: "2px", V: "1.5px", Đ: "1px", B: "0px", H: "0px",
};
