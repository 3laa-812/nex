import { Avatar } from "./avatar";
import { Button } from "./button";
import { Icon } from "./icon";

type Props = {
  name: string;
  role: string;
  session: string;
  booked: boolean;
  bookLabel: string;
  bookedLabel: string;
  onToggle?: () => void;
};

export function MentorRow({
  name,
  role,
  session,
  booked,
  bookLabel,
  bookedLabel,
  onToggle,
}: Props) {
  return (
    <div className="nex-mentor">
      <Avatar name={name} />
      <div>
        <b dir="auto">{name}</b>
        <span>{role}</span>
        <small>{session}</small>
      </div>
      <Button variant="secondary" size="sm" aria-pressed={booked} onClick={onToggle}>
        {booked && <Icon name="check" />}
        {booked ? bookedLabel : bookLabel}
      </Button>
    </div>
  );
}
