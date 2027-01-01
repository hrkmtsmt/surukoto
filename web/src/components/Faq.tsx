import type { Copy } from "../i18n";
import { Accordion } from "./Accordion";
import { Section } from "./Section";

export function Faq({ copy }: { copy: Copy }) {
  const { faq } = copy;
  return (
    <Section title={faq.title}>
      <Accordion
        items={faq.items.map(({ question, answer }) => ({ title: question, content: <p>{answer}</p> }))}
      />
    </Section>
  );
}
