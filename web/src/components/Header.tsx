import { MarkGithubIcon } from "@primer/octicons-react";
import type { Copy } from "../i18n";
import { repository } from "../site";
import { Container } from "./Container";
import { LanguageLink } from "./LanguageLink";
import { Logo } from "./Logo";
import { ThemeToggle } from "./ThemeToggle";

export function Header({ copy, otherLanguageHref }: { copy: Copy; otherLanguageHref: string }) {
  return (
    <header className="header">
      <Container>
        <a className="logo" href="#top">
          <Logo size={40} />
          <span>surukoto</span>
        </a>
        <div className="header-end">
          <a className="icon-button" href={repository} aria-label="GitHub" title="GitHub">
            <MarkGithubIcon size={16} aria-hidden="true" />
          </a>
          <LanguageLink copy={copy} href={otherLanguageHref} />
          <ThemeToggle copy={copy} />
        </div>
      </Container>
    </header>
  );
}
