"use client";

import { useId } from "react";

type Props<V extends string> = {
  /** Names the group. Always required; hide it when a heading already asks the question. */
  legend: string;
  hideLegend?: boolean;
  options: readonly { value: V; label: string }[];
  /** Controlled selection. Leave undefined and use defaultValue otherwise. */
  value?: V | null;
  defaultValue?: V;
  onChange?: (next: V) => void;
};

/** A single choice shown as pills: native radios, so arrow keys and forms work. */
export function ChoiceGroup<V extends string>({
  legend,
  hideLegend = false,
  options,
  value,
  defaultValue,
  onChange,
}: Props<V>) {
  const name = useId();
  return (
    <fieldset className="nex-choices">
      <legend className={hideLegend ? "sr-only" : undefined}>{legend}</legend>
      <div>
        {options.map((option) => (
          <label key={option.value} className="nex-pick">
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={value === undefined ? undefined : value === option.value}
              defaultChecked={
                value === undefined ? defaultValue === option.value : undefined
              }
              onChange={() => onChange?.(option.value)}
            />
            <span dir="auto">{option.label}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
