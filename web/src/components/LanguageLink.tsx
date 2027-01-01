import { GlobeIcon } from "@primer/octicons-react";
import type { Copy } from "../i18n";

export function LanguageLink({ copy, href }: { copy: Copy; href: string }) {
  const other = copy.lang === "ja" ? "en" : "ja";
  return (
    <a className="icon-button" href={href} hrefLang={other} lang={other} aria-label={copy.otherLanguage} title={copy.otherLanguage}>
      <GlobeIcon size={16} aria-hidden="true" />
    </a>
  );
}
