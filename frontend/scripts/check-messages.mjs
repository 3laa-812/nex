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

if (errors.length) {
  console.error(errors.join("\n"));
  process.exit(1);
}
console.log(`messages ok: ${en.size} keys in ar and en`);
