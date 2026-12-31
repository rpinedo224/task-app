import { cleanup, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.svelte";

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: () => () => {},
  },
  Window: {
    Hide: async () => {},
    Show: async () => {},
    Get: () => ({ Show: async () => {} }),
    Size: async () => ({ width: 880, height: 680 }),
    Position: async () => ({ x: 100, y: 100 }),
    GetScreen: async () => ({ WorkArea: { X: 0, Y: 0, Width: 1728, Height: 1117 } }),
    SetSize: async () => {},
    SetMinSize: async () => {},
    SetPosition: async () => {},
    SetBackgroundColour: async () => {},
    IsMaximised: async () => false,
  },
}));

vi.mock("../bindings/task-app/internal/service", () => ({
  TaskService: {
    ListBoard: async () => ({ pending: [], tasks: [], recent: [], tags: {}, states: [] }),
    Capture: async () => ({}),
    UpdateTask: async () => ({}),
    DeleteTask: async () => {},
    AddTask: async () => ({}),
    SkipDeleteConfirm: async () => false,
    SetSkipDeleteConfirm: async () => {},
    CreateState: async () => ({}),
    RenameState: async () => ({}),
    ReorderStates: async () => {},
    MoveTaskState: async () => ({}),
    RetryCapture: async () => {},
    DismissCapture: async () => {},
    DeleteState: async () => {},
    CalendarStatus: async () => ({ supported: false, status: "unsupported", calendars: [], selected_id: "", default_id: "" }),
    RequestCalendarAccess: async () => ({ supported: false, status: "unsupported", calendars: [], selected_id: "", default_id: "" }),
    SetCalendarID: async () => ({ supported: false, status: "unsupported", calendars: [], selected_id: "", default_id: "" }),
    ShowMain: async () => {},
    RuntimeStatus: async () => ({ phase: "ready", backend: "metal", percent: 100, message: "", ready: true, endpoint: "" }),
  },
}));

describe("App", () => {
  afterEach(() => {
    cleanup();
    window.location.hash = "";
    document.documentElement.classList.remove("capture");
  });

  it("shows the main split view by default", () => {
    window.location.hash = "";
    render(App);
    expect(screen.queryByRole("heading")).toBeNull();
    expect(screen.getByRole("button", { name: "Capture" })).toBeInTheDocument();
  });

  it("shows the capture view for the capture hash", () => {
    window.location.hash = "#/capture";
    const { container } = render(App);
    expect(document.documentElement.classList.contains("capture")).toBe(true);
    expect(screen.getByRole("textbox").tagName).toBe("TEXTAREA");
    expect(screen.getByRole("button", { name: "Capture" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Go to app" })).toBeInTheDocument();
    expect(screen.queryByRole("heading")).toBeNull();
    expect(container.querySelector(".compose")).toBeNull();
    expect(container.querySelector(".tasks")).toBeNull();
    expect(screen.queryByText("task-app")).toBeNull();
  });

  it("does not show quick capture controls in the main view", () => {
    window.location.hash = "";
    render(App);
    expect(screen.queryByRole("button", { name: "Go to app" })).toBeNull();
    expect(screen.queryByText("task-app")).toBeNull();
  });
});
