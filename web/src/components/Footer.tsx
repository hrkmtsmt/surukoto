import type { Copy } from "../i18n";
import { Container } from "./Container";

export function Footer({ copy, otherLanguageHref }: { copy: Copy; otherLanguageHref: string }) {
  const other = copy.lang === "ja" ? "en" : "ja";
  return (
    <footer className="footer">
      <Container>
        <span>{copy.footerNote}</span>
        <span className="footer-end">
          <a href={otherLanguageHref} hrefLang={other} lang={other}>
            {copy.otherLanguage}
          </a>
          <span>© 2026 hrkmtsmt</span>
        </span>
      </Container>
    </footer>
  );
}
