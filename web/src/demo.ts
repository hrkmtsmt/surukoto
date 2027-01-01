import { burning, flameDelay } from "./flame";
import type { Copy } from "./i18n";
import { burst, burstLength, classOf, type Line, openingTasks, run, type Span, sparkColors, suggestions } from "./terminal";

const sparkDelay = 16;
const letterDelay = 40;

const wait = (delay: number) => new Promise((resolve) => setTimeout(resolve, delay));

function find<T extends Element>(root: Element, selector: string): T {
  const element = root.querySelector<T>(selector);

  if (!element) {
    throw new Error(`The demo has no ${selector}`);
  }

  return element;
}

function spanElement(part: Span): HTMLElement {
  const element = document.createElement("span");
  element.className = classOf(part);

  if (part.style !== "rainbow") {
    element.textContent = part.text;
    return element;
  }

  const letters = [...part.text].map((text, index, all) => spanElement({ text, style: `spark${Math.floor((index * sparkColors) / all.length)}` }));
  element.append(...letters);
  return element;
}

function lineElement(line: Line): HTMLElement {
  const element = document.createElement("div");
  element.className = "t-line";
  element.append(...line.map(spanElement));
  return element;
}

export function startDemo(root: HTMLElement): void {
  const copy: Copy["demo"] = JSON.parse(root.dataset.copy ?? "");
  const screen = find<HTMLElement>(root, ".t-screen");
  const output = find<HTMLElement>(root, ".t-output");
  const form = find<HTMLFormElement>(root, ".t-prompt");
  const input = find<HTMLInputElement>(form, "input");
  const buttons = find<HTMLElement>(root, ".suggestions");
  const session = { tasks: openingTasks(copy.focus, copy.backlog), busy: false };

  const scroll = () => screen.scrollTo({ top: screen.scrollHeight });

  const print = (lines: Line[]) => {
    output.append(...lines.map(lineElement));
    scroll();
  };

  const columns = () => {
    const probe = spanElement({ text: "0".repeat(10), style: "plain" });
    output.append(probe);
    const width = probe.getBoundingClientRect().width / 10;
    probe.remove();
    return Math.floor(output.clientWidth / width) - 1;
  };

  const animate = async (play: (stage: HTMLElement) => Promise<void>) => {
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const stage = document.createElement("div");
    stage.className = "t-line t-stage";
    stage.ariaHidden = "true";
    output.append(stage);
    scroll();
    await play(stage);
    stage.remove();
  };

  const burn = async (stage: HTMLElement, [message]: Line[]) => {
    for (const line of burning(message, columns())) {
      stage.replaceChildren(...line.map(spanElement));
      await wait(flameDelay);
    }
  };

  const celebrate = async (stage: HTMLElement, [first]: Line[]) => {
    const width = columns();

    for (const step of Array(burstLength).keys()) {
      stage.replaceChildren(...burst(step, width).map(spanElement));
      await wait(sparkDelay);
    }

    const letters = [...spanElement(first[0]).children];
    stage.replaceChildren();

    for (const letter of letters) {
      stage.append(letter);
      await wait(letterDelay);
    }
  };

  const execute = async (commandLine: string) => {
    print([[{ text: "$ ", style: "faint" }, { text: commandLine, style: "plain" }]]);
    const result = run(commandLine, session.tasks, copy.notHere);

    if (result.animation === "fireworks") {
      await animate((stage) => celebrate(stage, result.lines));
    }

    if (result.animation === "flame") {
      await animate((stage) => burn(stage, result.lines));
    }

    print(result.lines);
    session.tasks = result.tasks;
    return result.failed;
  };

  const offer = () => {
    buttons.replaceChildren(
      ...suggestions(session.tasks, copy.newTask).map((command) => {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = command;
        return button;
      }),
    );
  };

  const submit = async (commandLines: string[]) => {
    if (session.busy) return;

    session.busy = true;
    form.classList.add("busy");

    for (const commandLine of commandLines) {
      if (await execute(commandLine)) break;
    }

    offer();
    session.busy = false;
    form.classList.remove("busy");
    scroll();
  };

  form.addEventListener("submit", (event) => {
    event.preventDefault();

    if (session.busy) return;

    const commandLine = input.value.trim();
    input.value = "";
    submit([commandLine]);
  });

  buttons.addEventListener("click", (event) => {
    const button = (event.target as Element).closest("button");

    if (button) submit([button.textContent ?? "", "suru list"]);
  });

  screen.addEventListener("click", () => {
    if (getSelection()?.isCollapsed) input.focus({ preventScroll: true });
  });

  form.hidden = false;
  buttons.hidden = false;
}
