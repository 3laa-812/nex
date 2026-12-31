import type { ReactNode } from "react";
import { Avatar } from "./avatar";

type Props = {
  name: string;
  role: string;
  session: string;
  /** The row's one action, such as booking. Omit when there is none. */
  action?: ReactNode;
};

export function MentorRow({ name, role, session, action }: Props) {
  return (
    <div className="nex-mentor">
      <Avatar name={name} />
      <div>
        <b dir="auto">{name}</b>
        <span>{role}</span>
        <small>{session}</small>
      </div>
      {action}
    </div>
  );
}
