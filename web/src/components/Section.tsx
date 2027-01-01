import type { ReactNode } from "react";
import { Container } from "./Container";

export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="section">
      <Container>
        <h2>{title}</h2>
        {children}
      </Container>
    </section>
  );
}
