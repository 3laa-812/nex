"use client";

type Step = { label: string; caption: string };

type Props = {
  label: string;
  /** Potential, Practice, Proof, Opportunity, in that order. */
  steps: readonly [Step, Step, Step, Step];
  selected?: number;
  onSelect?: (index: number) => void;
};

/** Four blobs. DOM order stays; RTL reverses them visually through direction. */
export function LoopSteps({ label, steps, selected, onSelect }: Props) {
  return (
    <ol className="nex-loop" aria-label={label}>
      {steps.map((step, i) => (
        <li key={step.label}>
          <button
            type="button"
            aria-pressed={selected === i}
            onClick={() => onSelect?.(i)}
          >
            <span>{i + 1}</span>
            {step.label}
          </button>
          <p>{step.caption}</p>
        </li>
      ))}
    </ol>
  );
}
