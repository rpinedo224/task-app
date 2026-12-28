import { cleanup, render, screen } from "@testing-library/svelte";
import { afterEach, describe, expect, it, vi } from "vitest";
import App from "./App.svelte";

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: () => () => {},
  },
  Window: {
    Hide: async () => {},
    Size: async () => ({ width: 880, height: 680 }),
    SetSize: async () => {},
    SetMinSize: async () => {},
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
  },
}));

describe("App", () => {
  afterEach(() => {
    cleanup();
    window.location.hash = "";
  });

  it("shows the main split view by default", () => {
    window.location.hash = "";
    render(App);
    expect(screen.queryByRole("heading")).toBeNull();
    expect(screen.getByRole("button", { name: "Capture" })).toBeInTheDocument();
  });

  it("shows the capture view for the capture hash", () => {
    window.location.hash = "#/capture";
    render(App);
    expect(screen.getByPlaceholderText("Quick capture")).toBeInTheDocument();
    expect(screen.queryByRole("heading")).toBeNull();
  });
});
