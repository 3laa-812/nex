import type { TopicStatus } from "@/shared/api/learning";
import { Chip } from "@/shared/ui";

const TONE = {
  todo: "surface",
  doing: "sun",
  done: "ink",
} as const satisfies Record<TopicStatus, "surface" | "sun" | "ink">;

/** A topic state, always with its label: colour alone never carries meaning. */
export function TopicStatusBadge({ status, label }: { status: TopicStatus; label: string }) {
  return <Chip tone={TONE[status]}>{label}</Chip>;
}
