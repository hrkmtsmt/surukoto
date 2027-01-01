import type { Copy } from "../i18n";
import { Column, Grid } from "./Grid";
import { Section } from "./Section";

export function Commands({ copy }: { copy: Copy }) {
  return (
    <Section title={copy.commands.title}>
      <Grid type="ul">
        {copy.commands.items.map(({ label, command }) => (
          <Column key={command} type="li" size="xl">
            <div className="card command">
              <span>{label}</span>
              <code>{command}</code>
            </div>
          </Column>
        ))}
      </Grid>
    </Section>
  );
}
