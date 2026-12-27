// @vitest-environment node
import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

const read = (name: string) =>
  readFileSync(new URL(`./tokens/${name}`, import.meta.url), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");

const css = read("tokens.css") + read("extensions.css");

const declarations = (block: string) =>
  Object.fromEntries([...block.matchAll(/(--nex-[\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2].trim()]));

const block = (selector: string) => {
  const start = css.indexOf(`${selector} {`);
  expect(start, selector).toBeGreaterThanOrEqual(0);
  return css.slice(start, css.indexOf("}", start));
};

const root = Object.assign({}, ...[...css.matchAll(/(?:^|\n):root\s*\{([^}]*)\}/g)].map((m) => declarations(m[1])));
const darkManual = declarations(block(':root[data-theme="dark"]'));
const darkSystem = declarations(block(':root:not([data-theme="light"])'));

const themes = { light: root, dark: { ...root, ...darkManual } } as Record<string, Record<string, string>>;

const resolve = (theme: Record<string, string>, name: string): string => {
  const value = theme[name];
  const ref = value?.match(/^var\((--nex-[\w-]+)\)$/);
  return ref ? resolve(theme, ref[1]) : value;
};

const luminance = (hex: string) => {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
};

const contrast = (a: string, b: string) => {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
};

// Text / surface pairs the components actually use. Minimum 4.5:1 (WCAG AA).
const PAIRS = [
  ["text", "bg"],
  ["text", "surface"],
  ["text", "surface-sunken"],
  ["text-muted", "bg"],
  ["text-muted", "surface"],
  ["text-accent", "bg"],
  ["text-accent", "surface"],
  ["text-on-ink", "surface-ink"],
  ["text-muted-on-ink", "surface-ink"],
  ["text-on-sun", "surface-sun"],
  ["success", "surface"],
  ["danger", "surface"],
];

describe("theme tokens", () => {
  it("system dark and manual dark are identical", () => {
    expect(darkSystem).toEqual(darkManual);
  });

  describe.each(["light", "dark"])("%s theme", (name) => {
    it.each(PAIRS)("%s on %s is readable", (fg, bg) => {
      const theme = themes[name];
      const ratio = contrast(resolve(theme, `--nex-color-${fg}`), resolve(theme, `--nex-color-${bg}`));
      expect(ratio).toBeGreaterThanOrEqual(4.5);
    });
  });
});
