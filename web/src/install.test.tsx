import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Install } from "./components/Install";
import { copy } from "./i18n";
import { startInstall } from "./install";

function press(writeText: (text: string) => Promise<void>) {
  vi.stubGlobal("navigator", { clipboard: { writeText } });
  render(<Install copy={copy.en} place="top" />);
  startInstall(document.querySelector<HTMLElement>(".install")!);
  fireEvent.click(screen.getByRole("button", { name: "Copy the command" }));
}

describe("startInstall", () => {
  it("given the button when pressed then the command is copied", () => {
    const writeText = vi.fn(async () => {});
    press(writeText);
    expect(writeText).toHaveBeenCalledWith("brew install --cask hrkmtsmt/tap/surukoto");
  });

  it("given the copy worked then it says so", async () => {
    press(async () => {});
    await waitFor(() => expect(screen.getByRole("status").textContent).toBe("Copied"));
  });

  it("given the browser refuses to copy then the command is selected to copy by hand", async () => {
    press(() => Promise.reject(new Error("denied")));
    await waitFor(() => expect(getSelection()?.toString()).toBe("brew install --cask hrkmtsmt/tap/surukoto"));
  });
});
