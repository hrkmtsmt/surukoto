import { CheckIcon, CopyIcon } from "@primer/octicons-react";
import type { Copy } from "../i18n";
import { installCommand, otherInstalls } from "../site";
import { Lines } from "./Lines";

export function Install({ copy, place }: { copy: Copy; place: "top" | "bottom" }) {
  const { install } = copy;
  return (
    <div className="install" data-copied={install.copied} data-by-hand={install.byHand}>
      <div className="install-command">
        <code>{installCommand}</code>
        <button id={`install-${place}`} type="button" aria-label={install.copy} title={install.copy} hidden>
          <CopyIcon size={16} aria-hidden="true" />
          <CheckIcon size={16} aria-hidden="true" />
        </button>
      </div>
      <p className="install-notes">
        <Lines lines={install.notes} />
      </p>
      <a href={otherInstalls}>{install.others}</a>
      <span className="visually-hidden" role="status" />
    </div>
  );
}
