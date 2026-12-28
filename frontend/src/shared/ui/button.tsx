import { Slot } from "@radix-ui/react-slot";
import type { ComponentProps } from "react";
import { cn } from "@/shared/lib/cn";

type Props = ComponentProps<"button"> & {
  /** primary: ink pill with pink shadow · secondary: outline · sun: yellow · text: underlined, for minor actions */
  variant?: "primary" | "secondary" | "sun" | "text";
  /** md = 52px (hero), sm = 46px (inline) */
  size?: "md" | "sm";
  /** Replaces the label with bouncing dots; width stays fixed. */
  loading?: boolean;
  /** Render the child (e.g. a Link) with button styles. */
  asChild?: boolean;
};

export function Button({
  variant = "primary",
  size = "md",
  loading = false,
  asChild = false,
  className,
  children,
  disabled,
  ...props
}: Props) {
  const Comp = asChild ? Slot : "button";
  return (
    <Comp
      className={cn("nex-btn", className)}
      data-variant={variant}
      data-size={size}
      aria-busy={loading || undefined}
      disabled={asChild ? undefined : disabled || loading}
      {...props}
    >
      {loading && !asChild ? (
        <>
          <span className="sr-only">{children}</span>
          <span className="nex-dots" aria-hidden="true">
            <i />
            <i />
            <i />
          </span>
        </>
      ) : (
        children
      )}
    </Comp>
  );
}
