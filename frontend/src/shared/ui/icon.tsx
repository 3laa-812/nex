import type { SVGProps } from "react";

// One icon registry (DESIGN.md §11). 2.5px round stroke, currentColor.
// `mirror: true` icons flip in RTL; everything else never mirrors.
const ICONS = {
  arrow: { mirror: true, d: <path d="M3 12h17M14 5l7 7-7 7" /> },
  chevron: { mirror: true, d: <path d="M9 5l7 7-7 7" /> },
  back: { mirror: true, d: <path d="M21 12H4M10 5l-7 7 7 7" /> },
  send: { mirror: true, d: <path d="M3 11l18-8-8 18-2-8z" /> },
  external: { mirror: true, d: <path d="M8 16L19 5M10 5h9v9M5 9v10h10" /> },
  search: { mirror: true, d: <><circle cx="10" cy="10" r="6" /><path d="M15 15l6 6" /></> },
  check: { mirror: false, d: <path d="M4 12.5l5 5L20 6.5" /> },
  plus: { mirror: false, d: <path d="M12 4v16M4 12h16" /> },
  close: { mirror: false, d: <path d="M5 5l14 14M19 5L5 19" /> },
  play: { mirror: false, d: <path d="M7 4l13 8-13 8z" /> }, // media: never mirrors
  clock: { mirror: false, d: <><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></> },
  warning: { mirror: false, d: <path d="M12 4l10 17H2zM12 10v5M12 18v.5" /> },
} as const;

export type IconName = keyof typeof ICONS;

type Props = Omit<SVGProps<SVGSVGElement>, "children"> & {
  name: IconName;
  /** Accessible name. Omit for decorative icons next to a text label. */
  label?: string;
};

export function Icon({ name, label, className, ...rest }: Props) {
  const icon = ICONS[name];
  return (
    <svg
      viewBox="0 0 24 24"
      className={className ? `nex-icon ${className}` : "nex-icon"}
      data-mirror={icon.mirror}
      role={label ? "img" : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
      focusable="false"
      {...rest}
    >
      {icon.d}
    </svg>
  );
}
