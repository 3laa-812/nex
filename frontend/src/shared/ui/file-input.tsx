"use client";

import { useId } from "react";

/** A labelled native file picker. The value is owned by the browser. */
export function FileInput({
  label,
  help,
  error,
  accept,
  multiple,
  disabled,
  onFiles,
}: {
  label: string;
  help?: string;
  error?: string;
  accept?: string;
  multiple?: boolean;
  disabled?: boolean;
  onFiles: (files: File[]) => void;
}) {
  const id = useId();
  return (
    <div className="nex-field">
      <label htmlFor={id}>{label}</label>
      <input
        id={id}
        type="file"
        className="nex-input"
        accept={accept}
        multiple={multiple}
        disabled={disabled}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-err` : help ? `${id}-help` : undefined}
        onChange={(event) => {
          onFiles([...(event.target.files ?? [])]);
          // Lets the same file be chosen again after a failed upload.
          event.target.value = "";
        }}
      />
      {error && (
        <p id={`${id}-err`} className="nex-error" role="alert">
          {error}
        </p>
      )}
      {help && (
        <p id={`${id}-help`} className="nex-help">
          {help}
        </p>
      )}
    </div>
  );
}
