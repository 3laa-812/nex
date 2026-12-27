import { clsx, type ClassValue } from "clsx";
import { extendTailwindMerge } from "tailwind-merge";

// tailwind-merge must know the NEX scale, or a later class cannot override an earlier one.
const merge = extendTailwindMerge({
  extend: {
    theme: {
      text: ["2xs", "xs", "sm", "md", "lg", "xl", "subtitle", "2xl", "title", "3xl", "4xl", "timer"],
      radius: ["xs", "sm", "md", "lg", "xl", "pill"],
      shadow: ["sm", "md", "lg", "press", "blob"],
    },
  },
});

export const cn = (...inputs: ClassValue[]) => merge(clsx(inputs));
