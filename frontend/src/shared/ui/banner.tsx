import type { ReactNode } from "react";
import { Icon, type IconName } from "./icon";

export type Tone = "info" | "success" | "warning" | "danger";
export const TONE_ICON: Record<Tone, IconName> = {
  info: "info",
  success: "check",
  warning: "warning",
  danger: "warning",
};

type Props = { tone?: Tone; children: ReactNode; action?: ReactNode };

export function Banner({ tone = "info", children, action }: Props) {
  return (
    <div
      className="nex-banner"
      data-tone={tone}
      role={tone === "danger" ? "alert" : "status"}
    >
      <Icon name={TONE_ICON[tone]} />
      <div>{children}</div>
      {action}
    </div>
  );
}
