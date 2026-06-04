// Client-side star → ngũ-hành element map.
// Ported from the S(name, element, ...) entries in observatory.html prototype.
// TODO(api): StarDTO should expose element — remove this map once the API does.

export type NguhanhElement = "Kim" | "Mộc" | "Thủy" | "Hỏa" | "Thổ";

export const STAR_ELEMENT: Record<string, NguhanhElement> = {
  // chính tinh
  "Tử Vi": "Thổ",
  "Thiên Cơ": "Mộc",
  "Thái Dương": "Hỏa",
  "Vũ Khúc": "Kim",
  "Thiên Đồng": "Thủy",
  "Liêm Trinh": "Hỏa",
  "Thiên Phủ": "Thổ",
  "Thái Âm": "Thủy",
  "Tham Lang": "Thủy",
  "Cự Môn": "Thủy",
  "Thiên Tướng": "Thủy",
  "Thiên Lương": "Mộc",
  "Thất Sát": "Kim",
  "Phá Quân": "Thủy",
  // trợ tinh
  "Văn Xương": "Kim",
  "Văn Khúc": "Thủy",
  "Thiên Khôi": "Hỏa",
  "Thiên Việt": "Hỏa",
  "Tả Phù": "Thổ",
  "Hữu Bật": "Thủy",
  "Lộc Tồn": "Thổ",
  "Thiên Mã": "Hỏa",
  "Kình Dương": "Kim",
  "Đà La": "Kim",
  "Hỏa Tinh": "Hỏa",
  "Linh Tinh": "Hỏa",
  "Địa Không": "Hỏa",
  "Địa Kiếp": "Hỏa",
  // minor stars — pick reasonable elements
  "Tam Thai": "Thổ",
  "Bát Tọa": "Thổ",
  "Ân Quang": "Hỏa",
  "Thiên Quý": "Thổ",
  "Long Trì": "Thủy",
  "Phượng Các": "Thổ",
  "Đào Hoa": "Mộc",
  "Hồng Loan": "Thủy",
  "Thiên Hỉ": "Thủy",
  "Thai Phụ": "Thổ",
  "Phục Binh": "Hỏa",
  "Bác Sĩ": "Thủy",
  "Thanh Long": "Thủy",
  "Tướng Quân": "Mộc",
  "Tiểu Hao": "Hỏa",
  "Đại Hao": "Hỏa",
  "Bạch Hổ": "Kim",
  "Tang Môn": "Mộc",
  "Điếu Khách": "Hỏa",
  "Tuế Phá": "Hỏa",
  "Long Đức": "Mộc",
  "Phúc Đức": "Thổ",
  "Quan Phù": "Hỏa",
  "Kiếp Sát": "Kim",
  "Thiên Không": "Hỏa",
  "Thiên Sứ": "Thủy",
  "Thiên Thương": "Kim",
  "Thiên Hình": "Hỏa",
  "Thiên La": "Thổ",
  "Địa Võng": "Thổ",
  "Giải Thần": "Mộc",
  "Thiên Đức": "Mộc",
  "Thiên Giải": "Mộc",
  "Thiên Y": "Thủy",
  "Thiên Trù": "Thổ",
  "Thiên Quan": "Thổ",
  "Hỉ Thần": "Hỏa",
  "Quốc Ấn": "Thổ",
  "Hoa Cái": "Thổ",
  "Phi Liêm": "Hỏa",
  "Lưu Hà": "Thủy",
  "Thiên Riêu": "Thủy",
  "Thiên Thọ": "Thổ",
  "Thái Tuế": "Hỏa",
  "Bệnh Phù": "Thủy",
  "Quan Phủ": "Hỏa",
  "Thiên Phúc": "Thổ",
  "Phá Toái": "Hỏa",
  "Cô Thần": "Thổ",
  "Quả Tú": "Thổ",
  "Đường Phù": "Thổ",
  "Thiên Tài": "Thổ",
  "Thiên Việt (năm)": "Hỏa",
  "Đẩu Quân": "Mộc",
  "Văn Tinh": "Thủy",
  "Thiên Không (năm)": "Hỏa",
  "Nguyệt Đức": "Thủy",
  "Thiên Thiện": "Thổ",
  "Thiếu Dương": "Hỏa",
  "Phong Cáo": "Thổ",
  "Thiếu Âm": "Thủy",
};

// CSS variable for each element
export const ELEMENT_COLOR: Record<string, string> = {
  Kim: "var(--kim)",
  Mộc: "var(--moc)",
  Thủy: "var(--thuy)",
  Hỏa: "var(--hoa)",
  Thổ: "var(--tho)",
};

export function starColor(name: string): string {
  const el = STAR_ELEMENT[name];
  return el ? ELEMENT_COLOR[el] : "#cfd3e6";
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

// Tứ Hóa transform label → CSS variable suffix
export const HOA_CLASS: Record<string, string> = {
  "Lộc": "loc",
  "Quyền": "quyen",
  "Khoa": "khoa",
  "Kỵ": "ky",
};

// Brightness label map
export const BRIGHTNESS_LABEL: Record<string, string> = {
  M: "Miếu", V: "Vượng", Đ: "Đắc", B: "Bình", H: "Hãm",
};

// Brightness → glow intensity
export const BRIGHTNESS_LUM: Record<string, string> = {
  M: "15px", V: "11px", Đ: "8px", B: "5px", H: "2px",
};
