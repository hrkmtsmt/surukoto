import type { Copy } from "../i18n";
import { Container } from "./Container";
import { Install } from "./Install";
import { Lines } from "./Lines";
import { Terminal } from "./Terminal";

export function Hero({ copy }: { copy: Copy }) {
  return (
    <section id="top" className="hero">
      <Container>
        <div className="hero-text">
          <div className="hero-heading">
            <p className="category">{copy.category}</p>
            <h1>
              <Lines lines={copy.headline} />
            </h1>
          </div>
          <p className="lead">
            <Lines lines={copy.lead} />
          </p>
          <Install copy={copy} place="top" />
        </div>
        <div className="hero-demo">
          <p>{copy.demo.hint}</p>
          <Terminal copy={copy} />
        </div>
      </Container>
    </section>
  );
}
