import { Icon } from "./icon";

/** Only for a real verification. Never a generic badge. */
export function VerifiedCoin({ label }: { label: string }) {
  return (
    <span className="nex-coin" role="img" aria-label={label}>
      <span>
        <i>{label}</i>
        <i>
          <Icon name="check" />
        </i>
      </span>
    </span>
  );
}
