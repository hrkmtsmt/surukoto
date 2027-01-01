import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Terminal } from "./components/Terminal";
import { startDemo } from "./demo";
import { copy } from "./i18n";

function open(demo = copy.en.demo) {
  render(<Terminal copy={{ ...copy.en, demo }} />);
  startDemo(document.querySelector<HTMLElement>(".demo")!);
}

const lines = () => [...screen.getByRole("log").children].map((line) => line.textContent);
const offered = () => within(screen.getByRole("group", { name: "Commands to try" })).getAllByRole("button").map((button) => button.textContent);

function type(commandLine: string) {
  const input = screen.getByRole("textbox", { name: "Command" });
  fireEvent.change(input, { target: { value: commandLine } });
  fireEvent.submit(input);
}

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
  Element.prototype.scrollTo = () => {};
});

describe("startDemo", () => {
  it("given a full FOCUS when one more is promoted then the limit is the last thing said", async () => {
    open();
    const before = lines().length;
    fireEvent.click(screen.getByRole("button", { name: "suru promote 4" }));
    await waitFor(() => expect(lines().slice(before)).toEqual(["$ suru promote 4", "Your hands are full! FOCUS is 3/3. Complete or demote one first."]));
  });

  it("given a full FOCUS when one is finished then the list shows the free place", async () => {
    open();
    const before = lines().length;
    fireEvent.click(screen.getByRole("button", { name: "suru complete 1" }));
    await waitFor(() =>
      expect(lines().slice(before, before + 4)).toEqual([
        "$ suru complete 1",
        "Congratulations!  ✓ Write the report",
        "$ suru list",
        "┌ FOCUS  ━━─ 2/3",
      ]),
    );
  });

  it("given the demo when a command is typed then only that command runs", async () => {
    open();
    type("suru demote 1");
    await waitFor(() => expect(lines().at(-1)).toBe("$ suru demote 1"));
  });

  it("given one is finished then finishing another is offered first again", async () => {
    open();
    type("suru complete 1");
    await waitFor(() => expect(offered()[0]).toBe("suru complete 1"));
  });

  it("given a title with markup when a command shows it then it stays text", async () => {
    open({ ...copy.en.demo, focus: ["<img src=x>"] });
    type("suru complete 1");
    await waitFor(() => expect(lines().at(-1)).toBe("Congratulations!  ✓ <img src=x>"));
  });
});
