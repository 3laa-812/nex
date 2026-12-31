import type { ReactNode } from "react";
import { Heading } from "./heading";

/** The column every signed-in page sits in. */
export function PageShell({ narrow = false, children }: { narrow?: boolean; children: ReactNode }) {
  return (
    <main
      className={`mx-auto grid w-full content-start gap-6 px-4 py-8 sm:px-8 ${narrow ? "max-w-3xl" : "max-w-5xl"}`}
    >
      {children}
    </main>
  );
}

/** Eyebrow, title and one line of context. */
export function PageHeader({
  eyebrow,
  title,
  summary,
  children,
}: {
  eyebrow?: string;
  title: ReactNode;
  summary?: ReactNode;
  /** Status chips or facts under the summary. */
  children?: ReactNode;
}) {
  return (
    <header className="grid max-w-3xl gap-3">
      {eyebrow && <p className="m-0 font-bold text-accent-text">{eyebrow}</p>}
      <Heading>{title}</Heading>
      {summary && <p className="m-0 max-w-prose text-lg text-muted">{summary}</p>}
      {children}
    </header>
  );
}
