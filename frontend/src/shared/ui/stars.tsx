"use client";

import { useId } from "react";
import { Icon } from "./icon";

export type Confidence = 1 | 2 | 3;
const LEVELS = [1, 2, 3] as const;

type Props = {
  level: Confidence;
  /** The level in words ("High confidence"). Never stars alone. */
  label: string;
  /** Makes the stars a radio group. */
  onChange?: (next: Confidence) => void;
  /** Accessible name for each choice, in order. */
  optionLabels?: readonly [string, string, string];
};

export function ConfidenceStars({ level, label, onChange, optionLabels }: Props) {
  const name = useId();
  return (
    <span className="nex-stars">
      <span
        role={onChange ? "radiogroup" : undefined}
        aria-label={onChange ? label : undefined}
      >
        {LEVELS.map((n) => {
          const star = <Icon name="star" data-on={n <= level} />;
          if (!onChange) return <span key={n}>{star}</span>;
          return (
            <label key={n}>
              <input
                type="radio"
                name={name}
                className="sr-only"
                aria-label={optionLabels?.[n - 1] ?? String(n)}
                checked={level === n}
                onChange={() => onChange(n)}
              />
              {star}
            </label>
          );
        })}
      </span>
      <b>{label}</b>
    </span>
  );
}
