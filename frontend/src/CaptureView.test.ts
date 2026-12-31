import { cleanup, render, screen, waitFor } from "@testing-library/svelte";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import CaptureView from "./CaptureView.svelte";
import captureSource from "./CaptureView.svelte?raw";
import mainSource from "./MainView.svelte?raw";
import indexHtml from "../index.html?raw";

const capture = vi.fn();
const showMain = vi.fn();
const hide = vi.fn();
const setBackgroundColour = vi.fn();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: () => () => {},
  },
  Window: {
    Hide: () => hide(),
    SetBackgroundColour: (...args: unknown[]) => setBackgroundColour(...args),
  },
}));

vi.mock("../bindings/task-app/internal/service", () => ({
  TaskService: {
    Capture: (text: string) => capture(text),
    ShowMain: () => showMain(),
  },
}));

describe("CaptureView", () => {
  beforeEach(() => {
    capture.mockReset();
    showMain.mockReset();
    hide.mockReset();
    setBackgroundColour.mockReset();
    capture.mockResolvedValue({});
    showMain.mockResolvedValue(undefined);
    hide.mockResolvedValue(undefined);
    setBackgroundColour.mockResolvedValue(undefined);
    document.documentElement.classList.remove("capture");
  });

  afterEach(() => {
    cleanup();
    document.documentElement.classList.remove("capture");
  });

  it("renders the capture field and actions immediately", () => {
    render(CaptureView);
    const field = screen.getByRole("textbox");
    expect(field.tagName).toBe("TEXTAREA");
    expect(field).not.toHaveAttribute("placeholder");
    expect(field).toHaveAttribute("rows", "2");
    expect(screen.getByRole("button", { name: "Capture" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Go to app" })).toBeEnabled();
    expect(screen.queryByText("task-app")).toBeNull();
  });

  it("focuses the capture field on open", async () => {
    render(CaptureView);
    await waitFor(() => expect(screen.getByRole("textbox")).toHaveFocus());
  });

  it("uses the same top inset as the main compose column", () => {
    expect(captureSource).toContain("padding: 2.6rem 1.15rem 1.15rem");
    expect(mainSource).toContain("padding: 2.6rem 1.15rem 1.15rem");
  });

  it("keeps a dark first paint for quick capture", () => {
    expect(indexHtml).toContain("<title>Task App</title>");
    expect(indexHtml).toContain("background: #0a0a0a");
    expect(captureSource).toContain("background: var(--bg)");
  });

  it("marks the document as capture and paints a dark window", async () => {
    render(CaptureView);
    expect(document.documentElement.classList.contains("capture")).toBe(true);
    await waitFor(() => expect(setBackgroundColour).toHaveBeenCalledWith(10, 10, 10, 255));
  });

  it("captures trimmed text on Enter and hides", async () => {
    const user = userEvent.setup();
    render(CaptureView);
    const field = screen.getByRole("textbox");
    await user.type(field, "  buy milk  ");
    await user.keyboard("{Enter}");
    await waitFor(() => expect(capture).toHaveBeenCalledWith("buy milk"));
    expect(hide).toHaveBeenCalled();
  });

  it("does not capture on Shift+Enter", async () => {
    const user = userEvent.setup();
    render(CaptureView);
    await user.type(screen.getByRole("textbox"), "buy milk");
    await user.keyboard("{Shift>}{Enter}{/Shift}");
    expect(capture).not.toHaveBeenCalled();
  });

  it("hides on Escape", async () => {
    const user = userEvent.setup();
    render(CaptureView);
    await user.keyboard("{Escape}");
    await waitFor(() => expect(hide).toHaveBeenCalled());
    expect(capture).not.toHaveBeenCalled();
  });

  it("opens the main app from Go to app", async () => {
    const user = userEvent.setup();
    render(CaptureView);
    await user.click(screen.getByRole("button", { name: "Go to app" }));
    await waitFor(() => expect(showMain).toHaveBeenCalled());
    expect(hide).toHaveBeenCalled();
  });

  it("shows a capture error without hiding", async () => {
    const user = userEvent.setup();
    capture.mockRejectedValue(new Error("capture failed"));
    render(CaptureView);
    await user.type(screen.getByRole("textbox"), "buy milk");
    await user.click(screen.getByRole("button", { name: "Capture" }));
    expect(await screen.findByText("capture failed")).toBeInTheDocument();
    expect(hide).not.toHaveBeenCalled();
  });
});
