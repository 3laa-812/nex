import type { ReactNode, SVGProps } from "react";

// One icon registry (DESIGN.md §11). 2.5px round stroke, currentColor.
// `mirror: true` icons flip in RTL; everything else never mirrors.
type Glyph = { mirror: boolean; d: ReactNode; box?: string };

const ICONS = {
  arrow: { mirror: true, d: <path d="M3 12h17M14 5l7 7-7 7" /> },
  /** The wavy arrow that follows a handwritten link. */
  handArrow: { mirror: true, box: "0 0 40 18", d: <path d="M2 10C12 6 22 12 36 8M28 2L37 8L29 15" /> },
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
  info: { mirror: false, d: <><circle cx="12" cy="12" r="9" /><path d="M12 11v6M12 7.5v.5" /></> },
  star: { mirror: false, d: <path d="M12 3l3 6.5 6.5 1-5 4.8 1.3 6.7-5.8-3.3L6.200 22l1.300-6.700-5-4.800 6.500-1z" /> },
  calendar: { mirror: false, d: <path d="M4 6h16v15H4zM4 10.500h16M8 3v5M16 3v5" /> },
  heart: { mirror: false, d: <path d="M12 20C5 15 2.500 11.500 3.500 8c1.200-4 6.500-4.500 8.500-.5 2-4 7.300-3.500 8.500.5 1 3.500-1.500 7-8.500 12z" /> },
  bell: { mirror: false, d: <path d="M6 16V11c0-8 12-8 12 0v5l2 2H4zM10 21h4" /> },
  settings: { mirror: false, d: <><circle cx="12" cy="12" r="3" /><path d="M12 2v4M12 18v4M2 12h4M18 12h4M5 5l2.800 2.800M16.200 16.200L19 19M19 5l-2.800 2.800M7.800 16.200L5 19" /></> },
  user: { mirror: false, d: <><circle cx="12" cy="8" r="4" /><path d="M4 21c1-9 15-9 16 0" /></> },
  lock: { mirror: false, d: <path d="M5 11h14v10H5zM8 11V8c0-6 8-6 8 0v3" /> },
  eye: { mirror: false, d: <><path d="M2 12c5-9 15-9 20 0-5 9-15 9-20 0z" /><circle cx="12" cy="12" r="3" /></> },
  eyeOff: { mirror: false, d: <path d="M2 12c5-9 15-9 20 0-5 9-15 9-20 0zM4 4l16 16" /> },
  trash: { mirror: false, d: <path d="M4 7h16M9 7V4h6v3M6 7l1 14h10l1-14M10 11v6M14 11v6" /> },
  download: { mirror: false, d: <path d="M12 3v12M7 11l5 5 5-5M4 21h16" /> },
  upload: { mirror: false, d: <path d="M12 16V4M7 9l5-5 5 5M4 21h16" /> },
  more: { mirror: false, d: <path d="M5 12h.01M12 12h.01M19 12h.01" /> },
  home: { mirror: false, d: <path d="M3 11l9-8 9 8M5 10v11h5v-6h4v6h5V10" /> },
} satisfies Record<string, Glyph>;

export type IconName = keyof typeof ICONS;

type Props = Omit<SVGProps<SVGSVGElement>, "children"> & {
  name: IconName;
  /** Accessible name. Omit for decorative icons next to a text label. */
  label?: string;
};

export function Icon({ name, label, className, ...rest }: Props) {
  const icon: Glyph = ICONS[name];
  return (
    <svg
      viewBox={icon.box ?? "0 0 24 24"}
      className={className ? `nex-icon ${className}` : "nex-icon"}
      data-mirror={icon.mirror}
      data-name={name}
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
