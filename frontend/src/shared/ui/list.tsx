import type { ComponentProps, ReactNode } from "react";

export function List(props: ComponentProps<"ul">) {
  return <ul className="nex-list" {...props} />;
}

type ItemProps = {
  title: ReactNode;
  meta?: ReactNode;
  leading?: ReactNode;
  /** Chip or action at the inline-end. */
  trailing?: ReactNode;
};

export function ListItem({ title, meta, leading, trailing }: ItemProps) {
  return (
    <li>
      {leading}
      <div>
        <b dir="auto">{title}</b>
        {meta && <small>{meta}</small>}
      </div>
      {trailing}
    </li>
  );
}
