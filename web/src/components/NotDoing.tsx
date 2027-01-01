import type { Copy } from "../i18n";
import { Section } from "./Section";

export function NotDoing({ copy }: { copy: Copy }) {
  const { notDoing } = copy;
  return (
    <Section title={notDoing.title}>
      <ul className="not-doing">
        {notDoing.items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
      <p>{notDoing.note}</p>
    </Section>
  );
}
