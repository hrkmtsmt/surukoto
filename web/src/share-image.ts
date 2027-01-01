import { readFile } from "node:fs/promises";
import { createRequire } from "node:module";
import { type CSSProperties, createElement, type ReactNode } from "react";
import satori from "satori";
import sharp from "sharp";
import type { Copy } from "./i18n";
import { type Line, openingTasks, run, type Span } from "./terminal";

const colors = { page: "#0f1210", window: "#1b1f1c", edge: "#3b403c", ink: "#f1f1f1", muted: "#acb1ad", faint: "#8c928e", focus: "#5cc8d8", error: "#ff8787" };
const inks: Record<string, string> = { focus: colors.focus, focusStrong: colors.focus, faint: colors.faint, errorStrong: colors.error };
const fontSize = 20;
const letterWidth = fontSize * 0.6;
const lineHeight = 30;

const box = (style: CSSProperties, ...children: ReactNode[]) => createElement("div", { style: { display: "flex", boxSizing: "border-box", ...style } }, ...children);

// Drawn as boxes, because the packaged JetBrains Mono has no line-drawing letters.
function rule({ text }: Span, color: string) {
  if (text === "│") return box({ width: letterWidth, height: lineHeight, marginLeft: 5, marginRight: -5, borderLeft: `2px solid ${color}` });
  if (text === "┌") return box({ width: letterWidth - 5, height: lineHeight / 2, marginTop: lineHeight / 2, marginLeft: 5, borderLeft: `2px solid ${color}`, borderTop: `2px solid ${color}` });
  return box({ width: text.length * letterWidth, height: 3, marginTop: lineHeight / 2 - 1, background: color });
}

function words(span: Span): ReactNode[] {
  const color = inks[span.style] ?? colors.ink;

  if (/^[│┌━─]+$/.test(span.text)) {
    return [rule(span, color)];
  }

  const fontWeight = span.style.endsWith("Strong") ? 700 : 400;
  return span.text.split(/(?<=\S )(?=\S)/).map((text) => box({ whiteSpace: "pre", color, fontWeight }, text));
}

const row = (line: Line) => box({ flexWrap: "wrap", minHeight: lineHeight }, ...line.flatMap(words));

function screen({ demo }: Copy): Line[] {
  const tasks = openingTasks(demo.focus, demo.backlog);
  return ["suru list", "suru promote 4"].flatMap((command) => [
    [{ text: "$ ", style: "faint" }, { text: command, style: "plain" }] satisfies Line,
    ...run(command, tasks, demo.notHere).lines,
  ]);
}

async function fonts() {
  const require = createRequire(import.meta.url);
  const files = [
    { name: "JetBrains Mono", file: "jetbrains-mono/files/jetbrains-mono-latin" },
    { name: "M PLUS Rounded 1c", file: "m-plus-rounded-1c/files/m-plus-rounded-1c-japanese" },
  ];
  return Promise.all(
    files.flatMap(({ name, file }) =>
      ([400, 700] as const).map(async (weight) => ({
        name,
        weight,
        style: "normal" as const,
        data: await readFile(require.resolve(`@fontsource/${file}-${weight}-normal.woff`)),
      })),
    ),
  );
}

export async function shareImage(copy: Copy): Promise<Buffer> {
  const icon = await readFile("public/favicon.svg", "base64");
  const message = box(
    { flexDirection: "column", width: 500, gap: 36 },
    box({ alignItems: "center", gap: 18, fontSize: 36, fontWeight: 700 }, createElement("img", { src: `data:image/svg+xml;base64,${icon}`, width: 64, height: 64 }), "surukoto"),
    box({ flexDirection: "column", fontSize: 58, fontWeight: 700, lineHeight: 1.35 }, ...copy.headline.map((line) => box({}, line))),
    box({ fontSize: 24, color: colors.muted }, copy.category),
  );
  const terminal = box(
    { flexDirection: "column", width: 548, padding: "22px 28px 28px", background: colors.window, border: `1px solid ${colors.edge}`, borderRadius: 24, fontSize, lineHeight: `${lineHeight}px` },
    box({ gap: 10, marginBottom: 20 }, ...["#ff5f57", "#febc2e", "#28c840"].map((background) => box({ width: 14, height: 14, borderRadius: 7, background }))),
    ...screen(copy).map(row),
  );
  const svg = await satori(
    box({ width: "100%", height: "100%", alignItems: "center", justifyContent: "space-between", padding: "0 56px 0 64px", background: colors.page, color: colors.ink, fontFamily: "JetBrains Mono, M PLUS Rounded 1c" }, message, terminal),
    { width: 1200, height: 630, fonts: await fonts() },
  );
  return sharp(Buffer.from(svg)).png().toBuffer();
}
