import { MoonIcon, SunIcon } from "@primer/octicons-react";
import type { Copy } from "../i18n";

export function ThemeToggle({ copy }: { copy: Copy }) {
  return (
    <button type="button" className="icon-button theme-toggle" aria-label={copy.darkMode} aria-pressed="false" hidden>
      <MoonIcon className="moon" size={16} aria-hidden="true" />
      <SunIcon className="sun" size={16} aria-hidden="true" />
    </button>
  );
}
