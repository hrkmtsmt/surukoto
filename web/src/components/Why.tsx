import type { Copy } from "../i18n";
import { Lines } from "./Lines";
import { Section } from "./Section";

export function Why({ copy }: { copy: Copy }) {
  const { why } = copy;
  return (
    <Section title={why.title}>
      <p>
        <Lines lines={why.reason} />
      </p>
      <ul className="questions">
        {why.questions.map((question) => (
          <li key={question}>{question}</li>
        ))}
      </ul>
      <p>
        <Lines lines={why.decision} />
      </p>
    </Section>
  );
}
