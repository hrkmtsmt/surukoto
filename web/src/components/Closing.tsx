import type { Copy } from "../i18n";
import { Container } from "./Container";
import { Install } from "./Install";

export function Closing({ copy }: { copy: Copy }) {
  return (
    <section className="closing">
      <Container>
        <h2>{copy.closing}</h2>
        <Install copy={copy} place="bottom" />
      </Container>
    </section>
  );
}
