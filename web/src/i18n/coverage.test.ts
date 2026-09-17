import assert from "node:assert/strict";
import test from "node:test";
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";

// Fails if a .tsx under app/ or components/ contains a Vietnamese-diacritic
// string as JSX text — i.e. a hardcoded label that bypassed the vi catalog.
const ROOTS = ["src/app", "src/components"];
const VIET = /[àáạảãâầấậẩẫăằắặẳẵèéẹẻẽêềếệểễìíịỉĩòóọỏõôồốộổỗơờớợởỡùúụủũưừứựửữỳýỵỷỹđÀ-Ỹ]/;
// Allowlist: i18n itself, tests, and ChatSurface (large legacy port from the old
// FocusDrawer; its strings are centralized during the P2 chat rework — see plan).
const ALLOW = /[/\\]i18n[/\\]|\.test\.tsx?$|ChatSurface\.tsx$/;

function walk(dir: string, out: string[] = []): string[] {
  let entries: string[] = [];
  try { entries = readdirSync(dir); } catch { return out; }
  for (const name of entries) {
    const p = join(dir, name);
    if (statSync(p).isDirectory()) walk(p, out);
    else if (p.endsWith(".tsx")) out.push(p);
  }
  return out;
}

test("no hardcoded Vietnamese JSX text outside the catalog", () => {
  const offenders: string[] = [];
  for (const root of ROOTS) {
    for (const file of walk(root)) {
      if (ALLOW.test(file)) continue;
      const src = readFileSync(file, "utf8");
      for (const m of src.matchAll(/>([^<>{}\n]+)</g)) {
        const text = m[1].trim();
        if (text && VIET.test(text)) offenders.push(`${file}: ${text}`);
      }
    }
  }
  assert.deepEqual(offenders, [], `Un-catalogued Vietnamese JSX text found:\n${offenders.join("\n")}`);
});
