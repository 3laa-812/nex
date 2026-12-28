"use client";

import { useId } from "react";

type Props<V extends string> = {
  legend: string;
  hideLegend?: boolean;
  options: readonly { value: V; label: string; description?: string }[];
  value?: V | null;
  defaultValue?: V;
  onChange?: (next: V) => void;
};

/** A single choice where each option needs a sentence of explanation. */
export function RadioCards<V extends string>({
  legend,
  hideLegend,
  options,
  value,
  defaultValue,
  onChange,
}: Props<V>) {
  const name = useId();
  return (
    <fieldset className="nex-choices">
      <legend className={hideLegend ? "sr-only" : undefined}>{legend}</legend>
      <div data-stack>
        {options.map((option) => (
          <label key={option.value} className="nex-opt">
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
            <span>
              <b>{option.label}</b>
              {option.description && <small>{option.description}</small>}
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
