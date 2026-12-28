type Props = {
  /** Real earned progress only: Potential, Practice, Proof, Opportunity. */
  earned: 0 | 1 | 2 | 3 | 4;
  label: string;
};

export function ProofStack({ earned, label }: Props) {
  return (
    <div className="nex-stack" role="img" aria-label={label}>
      {Array.from({ length: earned }, (_, i) => (
        <span key={i} className="nex-pop">
          <i />
          <i />
          <i />
        </span>
      ))}
    </div>
  );
}
