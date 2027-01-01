import type { Line, Span } from "./terminal";

export const flameDelay = 38;

const igniteFrames = 16;
const smokeFrames = 16;
const clearFrames = 5;
const flameRise = 4;
const smokeLife = 4;
const levels = "▁▂▃▄▅▆▇█";
const blank: Span = { text: " ", style: "plain" };

const range = (length: number) => [...Array(length).keys()];

function flicker(column: number, step: number) {
  const value = Math.sin(column * 127.1 + step * 311.7) * 43758.5;
  return value - Math.floor(value);
}

function sway(column: number, step: number) {
  return 0.5 + 0.24 * Math.sin(column * 0.9 + step * 0.9) + 0.16 * Math.sin(column * 0.37 - step * 0.7) + 0.3 * (flicker(column, step) - 0.5);
}

function flame(step: number, column: number, width: number): Span {
  const spread = igniteFrames - flameRise + 1;
  const age = step - ((width - 1 - column) * spread) / width;

  if (age < 0) {
    return age > -1.5 && flicker(column, step) > 0.6 ? { text: "·", style: "spark2" } : blank;
  }

  const height = Math.min(1, (age + 1) / flameRise) * Math.min(1, Math.max(0.1, 0.25 + sway(column, step) * 0.95));
  const level = Math.min(levels.length - 1, Math.floor(height * levels.length));
  return { text: levels[level], style: height > 0.62 ? "spark2" : "error" };
}

function smoke(age: number, column: number, step: number, behind: Span): Span {
  const thickness = 1 - age / smokeLife + (flicker(column, step) - 0.5) * 0.35;

  if (thickness > 0.75) return { text: "▓", style: "faint" };
  if (thickness > 0.45) return { text: "▒", style: "faint" };
  if (thickness > 0.2) return { text: "░", style: "faint" };
  return behind;
}

export function burning(message: Line, width: number): Line[] {
  const letters = message.flatMap(({ text, style }) => [...text].map((letter) => ({ text: letter, style })));
  return range(igniteFrames + smokeFrames + clearFrames).map((step) =>
    range(width).map((column) => {
      const age = step - igniteFrames - (column * smokeFrames) / width;
      return age < 0 ? flame(step, column, width) : smoke(age, column, step, letters[column] ?? blank);
    }),
  );
}
