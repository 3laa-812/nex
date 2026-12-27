import type { ComponentProps } from "react";
import { cn } from "@/shared/lib/cn";

type Props = ComponentProps<"h1"> & {
  /** 1 = page title (display face, Lalezar in Arabic) · 2 = section · 3 = card */
  level?: 1 | 2 | 3;
};

const STYLE = {
  1: "nex-display text-title",
  2: "text-xl font-black",
  3: "text-lg font-black",
} as const;

export function Heading({ level = 1, className, ...props }: Props) {
  const Tag = `h${level}` as const;
  return <Tag className={cn("m-0", STYLE[level], className)} {...props} />;
}
