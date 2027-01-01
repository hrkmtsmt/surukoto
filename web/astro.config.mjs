// @ts-check
import { globSync, readFileSync } from "node:fs";
import react from "@astrojs/react";
import { defineConfig, fontProviders } from "astro/config";

const ascii = Array.from({ length: 95 }, (_, i) => String.fromCharCode(32 + i));
const sources = globSync("src/**/*.{ts,tsx,astro}", { cwd: import.meta.dirname }).map((file) => readFileSync(`${import.meta.dirname}/${file}`, "utf8"));

// Only the letters the site uses, because a whole Japanese font is megabytes. What a visitor types beyond them falls back to a font of their own.
const glyphs = [...new Set([...ascii, ...sources.join("").replace(/\s/g, "")])].sort();

/**
 * @param {string} name
 * @param {`--${string}`} cssVariable
 * @param {[number, ...number[]]} weights
 */
const selfHosted = (name, cssVariable, weights) => ({
  name,
  cssVariable,
  weights,
  provider: fontProviders.google(),
  styles: /** @type {["normal"]} */ (["normal"]),
  fallbacks: [],
  options: { experimental: { glyphs } },
});

export default defineConfig({
  site: "https://surukoto.hrkmtsmt.dev",
  devToolbar: { enabled: false },
  integrations: [react()],
  fonts: [
    selfHosted("JetBrains Mono", "--font-latin", [400, 700]),
    selfHosted("M PLUS Rounded 1c", "--font-rounded", [400, 700]),
    selfHosted("Noto Sans JP", "--font-gothic", [400, 500]),
  ],
  i18n: {
    defaultLocale: "ja",
    locales: ["ja", "en"],
    routing: { prefixDefaultLocale: false },
  },
});
