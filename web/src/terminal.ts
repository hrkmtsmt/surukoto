export type Style = "plain" | "focus" | "focusStrong" | "faint" | "done" | "error" | "errorStrong" | "rainbow" | `spark${number}`;
export type Span = { text: string; style: Style };
export type Line = Span[];

type Task = { id: number; title: string };
export type Tasks = { focus: Task[]; backlog: Task[]; nextId: number };
export type Result = { tasks: Tasks; lines: Line[]; failed: boolean; animation?: "fireworks" | "flame" };

export const focusLimit = 3;
const congratulations = "Congratulations!";
const burstSteps = 20;
const sparkFrames = 2;
const sparks = ["*", "+", "."];
export const sparkColors = 6;
export const burstLength = burstSteps + sparks.length * sparkFrames - 1;

class CommandError extends Error {}

class HandsFull extends Error {
  constructor(readonly line: Line) {
    super();
  }
}

const span = (text: string, style: Style = "plain"): Span => ({ text, style });

const boxes: Record<string, string> = { "│": " t-rail", "┌": " t-corner" };

export const classOf = ({ text, style }: Span): string => `t-${style}${boxes[text] ?? ""}`;

export const textOf = (line: Line): string => line.map(({ text }) => text).join("").trimEnd();

export function openingTasks(focus: string[], backlog: string[]): Tasks {
  const titled = [...focus, ...backlog].map((title, index) => ({ id: index + 1, title }));
  return { focus: titled.slice(0, focus.length), backlog: titled.slice(focus.length), nextId: titled.length + 1 };
}

function rows(tasks: Task[], firstNumber: number, width: number, style: Style): Line[] {
  return tasks.map(({ title }, index) => [
    span("│", style),
    span(`  ${String(firstNumber + index).padStart(width)}  `, style),
    span(title),
  ]);
}

function list({ focus, backlog }: Tasks): Line[] {
  const total = focus.length + backlog.length;

  if (total === 0) {
    return [[span("No tasks.")]];
  }

  const width = String(total).length;
  const focusLines: Line[] = [
    [
      span("┌", "focusStrong"),
      span(" FOCUS  ", "focusStrong"),
      span("━".repeat(focus.length), "focus"),
      span("─".repeat(focusLimit - focus.length), "faint"),
      span(` ${focus.length}/${focusLimit}`, "focusStrong"),
    ],
    ...rows(focus, 1, width, "focus"),
  ];
  const backlogLines: Line[] = [
    [span("┌", "faint"), span(` BACKLOG  ${backlog.length}`, "faint")],
    ...rows(backlog, focus.length + 1, width, "faint"),
  ];

  return [
    ...(focus.length > 0 ? focusLines : []),
    ...(focus.length > 0 && backlog.length > 0 ? [[]] : []),
    ...(backlog.length > 0 ? backlogLines : []),
  ];
}

function parseNumbers(values: string[], tasks: Tasks): number[] {
  if (values.length === 0) {
    throw new CommandError("requires at least 1 arg(s), only received 0");
  }

  const count = tasks.focus.length + tasks.backlog.length;
  const numbers = values.map((value) => {
    if (!/^[+-]?\d+$/.test(value)) {
      throw new CommandError(`invalid number: ${value}`);
    }

    if (Number(value) < 1 || Number(value) > count) {
      throw new CommandError(`no such task: ${Number(value)}`);
    }

    return Number(value);
  });

  return [...new Set(numbers)].sort((a, b) => a - b);
}

function pickFocus(values: string[], tasks: Tasks): Task[] {
  return parseNumbers(values, tasks).map((number) => {
    if (number > tasks.focus.length) {
      throw new CommandError(`not in FOCUS: ${number}`);
    }

    return tasks.focus[number - 1];
  });
}

function pickBacklog(values: string[], tasks: Tasks): Task[] {
  return parseNumbers(values, tasks).map((number) => {
    if (number <= tasks.focus.length) {
      throw new CommandError(`not in BACKLOG: ${number}`);
    }

    return tasks.backlog[number - 1 - tasks.focus.length];
  });
}

const without = (tasks: Task[], removed: Task[]): Task[] => tasks.filter((task) => !removed.includes(task));
const silent = (tasks: Tasks): Result => ({ tasks, lines: [], failed: false });

function add([raw, ...rest]: string[], tasks: Tasks): Result {
  if (rest.length > 0) {
    throw new CommandError(`accepts at most 1 arg(s), received ${rest.length + 1}`);
  }

  const title = raw.trim();

  if (title === "") {
    throw new CommandError("title is empty");
  }

  if ([...tasks.focus, ...tasks.backlog].some((task) => task.title === title)) {
    throw new CommandError(`task already exists: ${title}`);
  }

  return silent({ ...tasks, backlog: [...tasks.backlog, { id: tasks.nextId, title }], nextId: tasks.nextId + 1 });
}

function promote(values: string[], tasks: Tasks): Result {
  const numbers = values.filter((value) => value !== "--top" && value !== "-t");
  const picked = pickBacklog(numbers, tasks);
  const inFocus = tasks.focus.length;

  if (inFocus >= focusLimit) {
    throw new HandsFull([span("Your hands are full!", "errorStrong"), span(` FOCUS is ${inFocus}/${focusLimit}. Complete or demote one first.`)]);
  }

  if (inFocus + picked.length > focusLimit) {
    throw new HandsFull([span("That is too much at once!", "errorStrong"), span(` FOCUS is ${inFocus}/${focusLimit}, with room for ${focusLimit - inFocus} more.`)]);
  }

  const focus = numbers.length < values.length ? [...picked, ...tasks.focus] : [...tasks.focus, ...picked];
  return silent({ ...tasks, focus, backlog: without(tasks.backlog, picked) });
}

function demote(values: string[], tasks: Tasks): Result {
  const picked = pickFocus(values, tasks);
  const backlog = [...tasks.backlog, ...picked].sort((a, b) => a.id - b.id);
  return silent({ ...tasks, focus: without(tasks.focus, picked), backlog });
}

function complete(values: string[], tasks: Tasks): Result {
  const picked = pickFocus(values, tasks);
  const lines = picked.map(({ title }, index): Line => [
    index === 0 ? span(congratulations, "rainbow") : span(" ".repeat(congratulations.length)),
    span("  ✓", "done"),
    span(` ${title}`),
  ]);
  return { tasks: { ...tasks, focus: without(tasks.focus, picked) }, lines, failed: false, animation: "fireworks" };
}

function parseWords(commandLine: string): string[] {
  return [...commandLine.matchAll(/"([^"]*)"|'([^']*)'|(\S+)/g)].map((match) => match[1] ?? match[2] ?? match[3]);
}

export function run(commandLine: string, tasks: Tasks, notHere: string): Result {
  const fail = (line: Line): Result => ({ tasks, lines: [line], failed: true });
  const [program, command, ...values] = parseWords(commandLine);

  if (program === undefined) {
    return silent(tasks);
  }

  if (program !== "suru") {
    return fail([span(`zsh: command not found: ${program}`)]);
  }

  try {
    if (command === "list" && values.length === 0) return { tasks, lines: list(tasks), failed: false };
    if (command === "add" && values.length > 0) return add(values, tasks);
    if (command === "promote") return promote(values, tasks);
    if (command === "demote") return demote(values, tasks);
    if (command === "complete") return complete(values, tasks);
  } catch (error) {
    if (error instanceof HandsFull) return { ...fail(error.line), animation: "flame" };
    if (!(error instanceof CommandError)) throw error;
    return fail([span("Error:", "error"), span(` ${error.message}`)]);
  }

  return fail([span(notHere, "faint")]);
}

export function suggestions({ focus, backlog }: Tasks, newTitle: string): string[] {
  const isNew = ![...focus, ...backlog].some(({ title }) => title === newTitle);
  const finish = focus.length > 0 ? ["suru complete 1"] : [];
  const pick = backlog.length > 0 ? [`suru promote ${focus.length + 1}`] : [];
  const addNew = isNew ? [`suru add "${newTitle}"`] : [];
  return focus.length >= focusLimit ? [...pick, ...finish, ...addNew] : [...finish, ...pick, ...addNew];
}

export function burst(step: number, width: number): Line {
  return Array.from({ length: width }, (_, column) => {
    const age = step - Math.floor((column * burstSteps) / width);

    if (column % 2 === 1 || age < 0 || age >= sparks.length * sparkFrames) {
      return span(" ");
    }

    return span(sparks[Math.floor(age / sparkFrames)], `spark${Math.floor((column * sparkColors) / width)}`);
  });
}
