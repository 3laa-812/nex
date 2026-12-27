// Fails when ar/en message catalogs drift (DESIGN.md §12 i18n gates):
// - a key exists in one locale and not the other
// - an Arabic plural lacks any of zero, one, two, few, many, other
// - a message hard-codes physical directions ("on the left")
import { readFileSync } from "node:fs";

const load = (l) => JSON.parse(readFileSync(new URL(`../messages/${l}.json`, import.meta.url), "utf8"));
const flat = (o, p = "") =>
  Object.entries(o).flatMap(([k, v]) => (v && typeof v === "object" ? flat(v, `${p}${k}.`) : [[`${p}${k}`, String(v)]]));

const en = new Map(flat(load("en")));
const ar = new Map(flat(load("ar")));
const errors = [];

for (const k of en.keys()) if (!ar.has(k)) errors.push(`missing in ar: ${k}`);
for (const k of ar.keys()) if (!en.has(k)) errors.push(`missing in en: ${k}`);

const AR_PLURALS = ["zero", "one", "two", "few", "many", "other"];
for (const [k, v] of ar) {
  if (/,\s*plural\s*,/.test(v)) {
    for (const cat of AR_PLURALS) if (!new RegExp(`\\b${cat}\\s*\\{`).test(v)) errors.push(`ar plural "${k}" lacks "${cat}"`);
  }
}
for (const [k, v] of en) if (/\b(on the )?(left|right)\b/i.test(v)) errors.push(`en "${k}" names a physical direction`);
for (const [k, v] of ar) if (/(يسار|يمين)/.test(v)) errors.push(`ar "${k}" names a physical direction`);

// Both languages must take the same {placeholders}, and no message may be empty.
// A name is "{x}" or "{x, plural, …}"; plural branch text such as "{day}" is skipped.
const placeholders = (v) => {
  const names = new Set();
  let depth = 0;
  for (let i = 0; i < v.length; i++) {
    if (v[i] === "{") {
      const name = depth % 2 === 0 && /^\{\s*(\w+)\s*[,}]/.exec(v.slice(i));
      if (name) names.add(name[1]);
      depth++;
    } else if (v[i] === "}") depth--;
  }
  return [...names].sort().join(",");
};
for (const [k, v] of en) {
  const other = ar.get(k);
  if (other === undefined) continue;
  if (!v.trim() || !other.trim()) errors.push(`empty message: ${k}`);
  if (placeholders(v) !== placeholders(other)) errors.push(`placeholders differ in ar and en: ${k}`);
}

if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log(`messages ok: ${en.size} keys in ar and en`);
