"use client";

import { useState } from "react";
import { Button } from "./button";
import { Card } from "./card";
import { Icon } from "./icon";
import { ConfidenceStars, type Confidence } from "./stars";

type Props = {
  title: string;
  level: Confidence;
  levelLabel: string;
  /** Pass only when a reviewer checked the process, not just the output. */
  processLabel?: string;
  summary: string;
  evidenceTitle: string;
  evidence: readonly { title: string; meta: string }[];
  showLabel: string;
  backLabel: string;
};

/** Flips to the evidence behind the skill. No percentages, ever. */
export function SkillCard(props: Props) {
  const [flipped, setFlipped] = useState(false);
  return (
    <div className="nex-flip" data-flipped={flipped || undefined}>
      <Card tape inert={flipped}>
        <h3 className="m-0 text-subtitle font-black">{props.title}</h3>
        <ConfidenceStars level={props.level} label={props.levelLabel} />
        {props.processLabel && <span className="nex-tag">{props.processLabel}</span>}
        <p className="m-0 text-sm">{props.summary}</p>
        <Button size="sm" className="self-start" onClick={() => setFlipped(true)}>
          {props.showLabel}
        </Button>
      </Card>
      <Card tone="ink" inert={!flipped}>
        <h3 className="m-0 text-lg font-black">{props.evidenceTitle}</h3>
        <ul className="nex-trail">
          {props.evidence.map((item, index) => (
            <li key={`${item.title}-${index}`}>
              <Icon name="check" />
              <span>
                <b>{item.title}</b>
                <small>{item.meta}</small>
              </span>
            </li>
          ))}
        </ul>
        <Button
          variant="sun"
          size="sm"
          className="self-start"
          onClick={() => setFlipped(false)}
        >
          {props.backLabel}
        </Button>
      </Card>
    </div>
  );
}
