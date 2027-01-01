const doneDuration = 2400;

function find<T extends Element>(root: Element, selector: string): T {
  const element = root.querySelector<T>(selector);

  if (!element) {
    throw new Error(`The install block has no ${selector}`);
  }

  return element;
}

export function startInstall(root: HTMLElement): void {
  const command = find<HTMLElement>(root, "code");
  const button = find<HTMLButtonElement>(root, "button");
  const status = find<HTMLElement>(root, "[role=status]");

  const show = (message: string, copied: boolean) => {
    status.textContent = message;
    button.toggleAttribute("data-copied", copied);
  };

  button.hidden = false;
  button.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(command.textContent ?? "");
      show(root.dataset.copied ?? "", true);
    } catch {
      getSelection()?.selectAllChildren(command);
      show(root.dataset.byHand ?? "", false);
    }

    setTimeout(() => show("", false), doneDuration);
  });
}
