// ESLint does not read CSS, so the token and direction rules are checked here.
import { globSync, readFileSync } from "node:fs";

const RULES = [
  [/#[0-9a-fA-F]{3,8}\b|\b(rgb|hsl|oklch)a?\(/, "raw color: use a --nex-color-* token"],
  [
    /(^|[;{\s])(margin|padding|border)-(left|right)\b|(^|[;{\s])(left|right)\s*:|text-align:\s*(left|right)/,
    "physical direction: use a logical property",
  ],
];

let failed = 0;
for (const file of globSync("src/**/*.css")) {
  if (file.includes("tokens")) continue; // tokens are where raw values live
  const css = readFileSync(file, "utf8").replace(/\/\*[\s\S]*?\*\//g, (c) =>
    c.replace(/[^\n]/g, ""),
  );
  css.split("\n").forEach((line, i) => {
    for (const [pattern, message] of RULES) {
      if (!pattern.test(line)) continue;
      console.error(`${file}:${i + 1} ${message}`);
      failed++;
    }
  });
}
process.exit(failed ? 1 : 0);
