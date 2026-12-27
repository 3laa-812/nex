"use client";

import { useId, type ComponentProps, type ReactNode } from "react";
import { cn } from "@/shared/lib/cn";
import { Icon } from "./icon";

type FieldProps = {
  label: string;
  help?: string;
  error?: string;
};

type ControlProps = {
  id: string;
  className: string;
  "aria-invalid": true | undefined;
  "aria-describedby": string | undefined;
};

/** Label, control, error and help, wired together for assistive tech. */
function Field({
  label,
  help,
  error,
  id,
  className,
  children,
}: FieldProps & {
  id?: string;
  className?: string;
  children: (control: ControlProps) => ReactNode;
}) {
  const auto = useId();
  const controlId = id ?? auto;
  const helpId = help ? `${controlId}-help` : undefined;
  const errId = error ? `${controlId}-err` : undefined;
  return (
    <div className="nex-field">
      <label htmlFor={controlId}>{label}</label>
      {children({
        id: controlId,
        className: cn("nex-input", className),
        "aria-invalid": error ? true : undefined,
        "aria-describedby": [errId, helpId].filter(Boolean).join(" ") || undefined,
      })}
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

type InputProps = Omit<ComponentProps<"input">, "dir"> &
  FieldProps & {
    /**
     * Email, URL, phone, password, codes, handles: LTR data that still sits at
     * the inline-start edge. Everything else uses dir="auto" (DESIGN.md §8).
     */
    ltrData?: boolean;
  };

export function Input({ label, help, error, ltrData, id, className, ...props }: InputProps) {
  return (
    <Field label={label} help={help} error={error} id={id} className={className}>
      {(control) => <input dir={ltrData ? "ltr" : "auto"} {...control} {...props} />}
    </Field>
  );
}

type TextareaProps = Omit<ComponentProps<"textarea">, "dir"> & FieldProps;

export function Textarea({ label, help, error, id, className, rows = 4, ...props }: TextareaProps) {
  return (
    <Field label={label} help={help} error={error} id={id} className={className}>
      {(control) => <textarea dir="auto" rows={rows} {...control} {...props} />}
    </Field>
  );
}

type SelectProps = Omit<ComponentProps<"select">, "children"> &
  FieldProps & {
    options: readonly { value: string; label: string }[];
    /** The first, empty-value option. */
    placeholder?: string;
  };

export function Select({ label, help, error, id, className, options, placeholder, ...props }: SelectProps) {
  return (
    <Field label={label} help={help} error={error} id={id} className={className}>
      {(control) => (
        <select {...control} {...props}>
          {placeholder !== undefined && <option value="">{placeholder}</option>}
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
      )}
    </Field>
  );
}
