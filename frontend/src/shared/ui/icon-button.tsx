import type { ComponentProps } from "react";
import { cn } from "@/shared/lib/cn";
import { Icon, type IconName } from "./icon";

type Props = Omit<ComponentProps<"button">, "children" | "aria-label"> & {
  icon: IconName;
  /** Required: an icon-only control has no other name. */
  label: string;
};

export function IconButton({ icon, label, className, type = "button", ...props }: Props) {
  return (
    <button
      type={type}
      aria-label={label}
      className={cn("nex-icon-btn", className)}
      {...props}
    >
      <Icon name={icon} />
    </button>
  );
}
