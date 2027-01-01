import { ChevronDownIcon } from "@primer/octicons-react";
import type { ReactNode } from "react";
import { Column, Grid } from "./Grid";

export function Accordion({ items }: { items: { title: string; content: ReactNode }[] }) {
  return (
    <Grid>
      {items.map(({ title, content }) => (
        <Column key={title} size="full">
          <details className="accordion">
            <summary>
              {title}
              <ChevronDownIcon size={16} aria-hidden="true" />
            </summary>
            <div className="accordion-content">{content}</div>
          </details>
        </Column>
      ))}
    </Grid>
  );
}
