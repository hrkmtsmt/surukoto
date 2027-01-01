import type { ReactNode } from "react";
import type { Copy, Feature } from "../i18n";
import { Card } from "./Card";
import { Column, Grid } from "./Grid";
import { Lines } from "./Lines";
import { Section } from "./Section";

function FeatureCard({ feature, children }: { feature: Feature; children: ReactNode }) {
  return (
    <Column size="xl">
      <Card title={feature.title}>
        <p>
          <Lines lines={feature.text} />
        </p>
        <div className="sample">{children}</div>
      </Card>
    </Column>
  );
}

export function Features({ copy }: { copy: Copy }) {
  const { features, demo } = copy;
  return (
    <Section title={features.title}>
      <Grid>
        <FeatureCard feature={features.limit}>
          <span>
            <b>Your hands are full!</b> FOCUS is 3/3.
          </span>
        </FeatureCard>
        <FeatureCard feature={features.choice}>
          <span>
            $ <b>suru config focus.limit</b> 1
          </span>
        </FeatureCard>
        <FeatureCard feature={features.backlog}>
          <span>
            $ <b>suru delete</b> 5
          </span>
        </FeatureCard>
        <FeatureCard feature={features.fireworks}>
          <span>
            <b>Congratulations!</b> ✓ {demo.focus[0]}
          </span>
        </FeatureCard>
        <FeatureCard feature={features.ai}>
          <span>
            $ claude mcp add --scope user surukoto -- <b>suru mcp</b>
          </span>
        </FeatureCard>
        <FeatureCard feature={features.anywhere}>
          <span>
            ~/any/folder $ <b>suru list</b>
          </span>
        </FeatureCard>
      </Grid>
    </Section>
  );
}
