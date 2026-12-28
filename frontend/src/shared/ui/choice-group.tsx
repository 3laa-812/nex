"use client";

import { useId, useState, type ReactNode } from "react";

type Option<V extends string> = { value: V; label: string };

type GroupProps<V extends string> = {
  /** Names the group. Always required; hide it when a heading already asks the question. */
  legend: string;
  hideLegend?: boolean;
  options: readonly Option<V>[];
};

function Group({
  legend,
  hideLegend,
  children,
}: {
  legend: string;
  hideLegend?: boolean;
  children: ReactNode;
}) {
  return (
    <fieldset className="nex-choices">
      <legend className={hideLegend ? "sr-only" : undefined}>{legend}</legend>
      <div>{children}</div>
    </fieldset>
  );
}

type Props<V extends string> = GroupProps<V> & {
  /** Controlled selection. Leave undefined and use defaultValue otherwise. */
  value?: V | null;
  defaultValue?: V;
  onChange?: (next: V) => void;
};

/** A single choice shown as pills: native radios, so arrow keys and forms work. */
export function ChoiceGroup<V extends string>({
  options,
  value,
  defaultValue,
  onChange,
  ...group
}: Props<V>) {
  const name = useId();
  return (
    <Group {...group}>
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
    </Group>
  );
}

type MultiProps<V extends string> = GroupProps<V> & {
  value?: readonly V[];
  defaultValue?: readonly V[];
  onChange?: (next: V[]) => void;
  /** Once reached, the unchecked pills are disabled. */
  max?: number;
};

/** Several choices shown as pills: native checkboxes. */
export function MultiChoiceGroup<V extends string>({
  options,
  value,
  defaultValue = [],
  onChange,
  max,
  ...group
}: MultiProps<V>) {
  const [own, setOwn] = useState<readonly V[]>(defaultValue);
  const picked = value ?? own;
  const full = max !== undefined && picked.length >= max;
  return (
    <Group {...group}>
      {options.map((option) => {
        const on = picked.includes(option.value);
        return (
          <label key={option.value} className="nex-pick">
            <input
              type="checkbox"
              value={option.value}
              checked={on}
              disabled={full && !on}
              onChange={() => {
                const next = on
                  ? picked.filter((v) => v !== option.value)
                  : [...picked, option.value];
                setOwn(next);
                onChange?.(next);
              }}
            />
            <span dir="auto">{option.label}</span>
          </label>
        );
      })}
    </Group>
  );
}
