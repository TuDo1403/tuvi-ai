import { vi } from "./vi.ts";

type Dict = { [k: string]: string | Dict };

// Dot-path of every string leaf in the catalog, e.g. "shell.tabs.chat".
type Leaves<T> = T extends string
  ? never
  : {
      [K in keyof T & string]: T[K] extends string
        ? K
        : `${K}.${Leaves<T[K]>}`;
    }[keyof T & string];

export type MessageKey = Leaves<typeof vi>;
export type Vars = Record<string, string | number>;

export function resolveMessage(dict: Dict, path: string): string | null {
  let cur: string | Dict = dict;
  for (const part of path.split(".")) {
    if (typeof cur !== "object" || cur === null || !(part in cur)) return null;
    cur = (cur as Dict)[part];
  }
  return typeof cur === "string" ? cur : null;
}

export function interpolate(template: string, vars: Vars): string {
  return template.replace(/\{(\w+)\}/g, (_m, k: string) =>
    k in vars ? String(vars[k]) : `{${k}}`,
  );
}

// Vietnamese has no plural inflection, so interpolation alone covers counts
// ("1 lượt" / "5 lượt"). No ICU machinery needed.
export function t(key: MessageKey, vars?: Vars): string {
  const raw = resolveMessage(vi as Dict, key);
  if (raw === null) {
    if (process.env.NODE_ENV !== "production") {
      console.warn(`[i18n] missing message key: ${key}`);
    }
    return key;
  }
  return vars ? interpolate(raw, vars) : raw;
}

// Single-locale today; the hook indirection lets us swap to a context-driven
// locale later without touching call sites.
export function useT(): typeof t {
  return t;
}
