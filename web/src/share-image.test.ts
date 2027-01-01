// @vitest-environment node
import sharp from "sharp";
import { describe, expect, it } from "vitest";
import { copy, locales } from "./i18n";
import { shareImage } from "./share-image";

describe("shareImage", () => {
  it.each(locales)("given %s then it is as large as the page says", async (locale) => {
    const { format, width, height } = await sharp(await shareImage(copy[locale])).metadata();
    expect([format, width, height]).toEqual(["png", 1200, 630]);
  });
});
