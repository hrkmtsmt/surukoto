import { describe, expect, it } from "vitest";
import { burning, flameDelay } from "./flame";
import { type Line, textOf } from "./terminal";

const message: Line = [
  { text: "Your hands are full!", style: "errorStrong" },
  { text: " FOCUS is 3/3.", style: "plain" },
];

const shown = (width: number) => burning(message, width).map(textOf);

describe("burning", () => {
  it.each([1, 5, 30, 80, 200])("given %i columns then every frame fits", (width) => {
    expect(Math.max(...shown(width).map((text) => text.length))).toBeLessThanOrEqual(width);
  });

  it("given the first frame then the flame starts at the right edge", () => {
    expect(shown(80)[0].search(/[▁-█]/)).toBe(79);
  });

  it("given the smoke has cleared then the message is left", () => {
    expect(shown(80).at(-1)?.trimEnd()).toBe("Your hands are full! FOCUS is 3/3.");
  });

  it("given a narrow terminal then the message is cut to fit", () => {
    expect(shown(10).at(-1)).toBe("Your hands");
  });

  it("given any width then it lasts as long as the one in suru", () => {
    expect([30, 200].map((width) => shown(width).length * flameDelay)).toEqual([1406, 1406]);
  });
});
