"use client";

import { useId, type ComponentProps } from "react";
import { Icon } from "./icon";

type Props = Omit<ComponentProps<"input">, "dir"> & {
  label: string;
  help?: string;
  error?: string;
  /**
   * Email, URL, phone, password, codes, handles: LTR data that still sits at
   * the inline-start edge. Everything else uses dir="auto" (DESIGN.md §8).
   */
  ltrData?: boolean;
};

export function Field({ label, help, error, ltrData, id, className, ...props }: Props) {
  const auto = useId();
  const inputId = id ?? auto;
  const helpId = help ? `${inputId}-help` : undefined;
  const errId = error ? `${inputId}-err` : undefined;
  return (
    <div className="nex-field">
      <label htmlFor={inputId}>{label}</label>
      <input
        id={inputId}
        className={className ? `nex-input ${className}` : "nex-input"}
        dir={ltrData ? "ltr" : "auto"}
        aria-invalid={error ? true : undefined}
        aria-describedby={[errId, helpId].filter(Boolean).join(" ") || undefined}
        {...props}
      />
      {error && (
        <p id={errId} className="nex-error">
          <Icon name="warning" /> {error}
        </p>
      )}
      {help && (
        <p id={helpId} className="nex-help">
          {help}
        </p>
      )}
    </div>
  );
}
