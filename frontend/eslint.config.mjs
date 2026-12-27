import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

// DESIGN.md §9.2 / §12: logical properties only, tokens only.
const PHYSICAL =
  "(^|\\s)(-?(ml|mr|pl|pr|left|right|scroll-ml|scroll-mr|scroll-pl|scroll-pr)-\\S+|text-(left|right)|border-[lr](-\\S+)?|rounded-[lr](-\\S+)?|rounded-(tl|tr|bl|br)(-\\S+)?|float-(left|right))(?=\\s|$)";
const RAW_COLOR = "(^|\\s)\\S*-\\[(#|rgb|hsl|oklch)";
// The theme defines only regular, bold and black; other weights emit no CSS.
const DEAD_WEIGHT = "(^|\\s)font-(thin|extralight|light|medium|semibold|extrabold)(?=\\s|$)";

const designSystemRules = {
  files: ["src/**/*.{ts,tsx}"],
  rules: {
    "no-restricted-syntax": [
      "error",
      {
        selector: `Literal[value=/${PHYSICAL}/]`,
        message: "Use logical Tailwind classes (ms-/me-/ps-/pe-/start-/end-/text-start/border-s/rounded-s…). See DESIGN.md §9.2.",
      },
      {
        selector: `TemplateElement[value.raw=/${PHYSICAL}/]`,
        message: "Use logical Tailwind classes (ms-/me-/ps-/pe-/start-/end-/text-start/border-s/rounded-s…). See DESIGN.md §9.2.",
      },
      {
        selector: `Literal[value=/${DEAD_WEIGHT}/]`,
        message: "Unknown font weight. Use font-regular, font-bold or font-black.",
      },
      {
        selector: `TemplateElement[value.raw=/${DEAD_WEIGHT}/]`,
        message: "Unknown font weight. Use font-regular, font-bold or font-black.",
      },
      {
        selector: `Literal[value=/${RAW_COLOR}/]`,
        message: "No raw colors in classes. Use a semantic token (bg-surface, text-muted, …). See DESIGN.md §2.",
      },
    ],
  },
};

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  designSystemRules,
  globalIgnores([".next/**", "out/**", "build/**", "next-env.d.ts", "src/shared/api/schema.d.ts"]),
]);

export default eslintConfig;
