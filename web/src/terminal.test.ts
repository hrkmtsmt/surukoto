import { describe, expect, it } from "vitest";
import { burst, openingTasks, run, suggestions, type Tasks, textOf } from "./terminal";

const notHere = "Not here.";
const tasks = openingTasks(["Report", "Invoice"], ["Reply", "Tidy", "Dentist"]);
const type = (commandLine: string, before: Tasks = tasks) => run(commandLine, before, notHere);
const shown = (commandLine: string, before: Tasks = tasks) => type(commandLine, before).lines.map(textOf);
const after = (...commandLines: string[]) => commandLines.reduce((before, commandLine) => type(commandLine, before).tasks, tasks);

describe("run", () => {
  it("given two of three places taken when listing then it looks like suru on a terminal", () => {
    expect(shown("suru list")).toEqual([
      "┌ FOCUS  ━━─ 2/3",
      "│  1  Report",
      "│  2  Invoice",
      "",
      "┌ BACKLOG  3",
      "│  3  Reply",
      "│  4  Tidy",
      "│  5  Dentist",
    ]);
  });

  it("given no tasks when listing then it says so", () => {
    expect(shown("suru list", openingTasks([], []))).toEqual(["No tasks."]);
  });

  it("given a backlog task when promoted then it goes to the end of FOCUS without a word", () => {
    expect([shown("suru promote 4"), shown("suru list", after("suru promote 4")).slice(0, 4)]).toEqual([
      [],
      ["┌ FOCUS  ━━━ 3/3", "│  1  Report", "│  2  Invoice", "│  3  Tidy"],
    ]);
  });

  it("given a focus task when demoted then it returns to its original place", () => {
    expect(shown("suru list", after("suru promote 4", "suru demote 3"))).toEqual(shown("suru list"));
  });

  it("given focus tasks when completed then the first is congratulated and the rest line up below it", () => {
    expect(shown("suru complete 2 1")).toEqual(["Congratulations!  ✓ Report", "                  ✓ Invoice"]);
  });

  it("given a finished task then it leaves the list and sets off the fireworks", () => {
    const result = type("suru complete 1");
    expect([result.animation, result.tasks.focus.map((task) => task.title)]).toEqual(["fireworks", ["Invoice"]]);
  });

  it("given a title in quotes when added then it goes to the end of BACKLOG", () => {
    expect(shown('suru add "Buy milk"  ').concat(shown("suru list", after('suru add "Buy milk"')).slice(-1))).toEqual(["│  6  Buy milk"]);
  });

  it.each([
    ["suru promote 3 4", "That is too much at once! FOCUS is 2/3, with room for 1 more."],
    ["suru promote 1", "Error: not in BACKLOG: 1"],
    ["suru demote 3", "Error: not in FOCUS: 3"],
    ["suru complete 3", "Error: not in FOCUS: 3"],
    ["suru complete 9", "Error: no such task: 9"],
    ["suru complete x", "Error: invalid number: x"],
    ["suru complete", "Error: requires at least 1 arg(s), only received 0"],
    ["suru add Reply", "Error: task already exists: Reply"],
    ['suru add " "', "Error: title is empty"],
    ["suru add Buy milk", "Error: accepts at most 1 arg(s), received 2"],
    ["ls -la", "zsh: command not found: ls"],
    ["suru config", notHere],
    ["suru", notHere],
  ])("given %s then it says %s and changes nothing", (commandLine, message) => {
    expect([shown(commandLine), type(commandLine).tasks]).toEqual([[message], tasks]);
  });

  it("given a full FOCUS when promoting then it says your hands are full", () => {
    expect(shown("suru promote 4", after("suru promote 3"))).toEqual(["Your hands are full! FOCUS is 3/3. Complete or demote one first."]);
  });

  it("given a full FOCUS when promoting then the line burns", () => {
    expect(type("suru promote 4", after("suru promote 3")).animation).toBe("flame");
  });

  it("given another mistake then nothing burns", () => {
    expect(type("suru promote 9").animation).toBeUndefined();
  });

  it.each(["suru promote --top 4", "suru promote -t 4"])("given %s then the task becomes the first in FOCUS", (commandLine) => {
    expect(after(commandLine).focus.map(({ title }) => title)).toEqual(["Tidy", "Report", "Invoice"]);
  });
});

describe("suggestions", () => {
  it("given tasks in both places then it offers to finish, pick and add one", () => {
    expect(suggestions(tasks, "Buy milk")).toEqual(["suru complete 1", "suru promote 3", 'suru add "Buy milk"']);
  });

  it("given a full FOCUS then going over the limit is offered first", () => {
    expect(suggestions(after("suru promote 3"), "Buy milk")).toEqual(["suru promote 4", "suru complete 1", 'suru add "Buy milk"']);
  });

  it("given nothing to finish or pick then it offers only to add", () => {
    expect(suggestions(openingTasks([], []), "Buy milk")).toEqual(['suru add "Buy milk"']);
  });

  it("given the task to add is already there then it isn't offered", () => {
    expect(suggestions(openingTasks([], ["Buy milk"]), "Buy milk")).toEqual(["suru promote 1"]);
  });
});

describe("burst", () => {
  it("given the first moment then the sparks start from the left", () => {
    expect(textOf(burst(0, 40))).toBe("*");
  });
});
