import { cleanup, render, screen, waitFor } from "@testing-library/svelte";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Capture, Task, TaskState } from "../bindings/task-app/internal/store/sqlcdb/models";
import { localToday, shiftDay } from "./day";
import MainView from "./MainView.svelte";

const listBoard = vi.fn();
const capture = vi.fn();
const updateTask = vi.fn();
const deleteTask = vi.fn();
const skipDelete = vi.fn();
const setSkipDelete = vi.fn();
const createState = vi.fn();
const renameState = vi.fn();
const reorderStates = vi.fn();
const moveTask = vi.fn();
const retryCapture = vi.fn();
const dismissCapture = vi.fn();
const deleteState = vi.fn();
const runtimeStatus = vi.fn();
const setSize = vi.fn();
const setMinSize = vi.fn();
const setPosition = vi.fn();
const windowPosition = { x: 793, y: 170 };
const windowScreen = {
  WorkArea: { X: 0, Y: 33, Width: 1728, Height: 994 },
};

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: () => () => {},
  },
  Window: {
    Size: async () => ({ width: 880, height: 680 }),
    Position: async () => windowPosition,
    GetScreen: async () => windowScreen,
    SetSize: (...args: unknown[]) => setSize(...args),
    SetMinSize: (...args: unknown[]) => setMinSize(...args),
    SetPosition: (...args: unknown[]) => setPosition(...args),
    SetBackgroundColour: async () => {},
    IsMaximised: async () => false,
  },
}));

vi.mock("../bindings/task-app/internal/service", () => ({
  TaskService: {
    ListBoard: () => listBoard(),
    Capture: (text: string) => capture(text),
    UpdateTask: (edit: unknown) => updateTask(edit),
    DeleteTask: (id: string) => deleteTask(id),
    AddTask: async () => task("added"),
    SkipDeleteConfirm: () => skipDelete(),
    SetSkipDeleteConfirm: (skip: boolean) => setSkipDelete(skip),
    CreateState: (name: string) => createState(name),
    RenameState: (id: string, name: string) => renameState(id, name),
    ReorderStates: (ids: string[]) => reorderStates(ids),
    MoveTaskState: (id: string, stateID: string) => moveTask(id, stateID),
    RetryCapture: (id: string) => retryCapture(id),
    DismissCapture: (id: string) => dismissCapture(id),
    DeleteState: (id: string) => deleteState(id),
    CalendarStatus: async () => ({
      supported: true,
      status: "full",
      calendars: [{ id: "cal-home", title: "Home", source: "iCloud" }],
      selected_id: "cal-home",
      default_id: "cal-home",
    }),
    RequestCalendarAccess: async () => ({
      supported: true,
      status: "full",
      calendars: [{ id: "cal-home", title: "Home", source: "iCloud" }],
      selected_id: "cal-home",
      default_id: "cal-home",
    }),
    SetCalendarID: async (id: string) => ({
      supported: true,
      status: "full",
      calendars: [{ id: "cal-home", title: "Home", source: "iCloud" }],
      selected_id: id,
      default_id: "cal-home",
    }),
    RuntimeStatus: () => runtimeStatus(),
  },
}));

function states(): TaskState[] {
  return [
    { id: "s1", name: "Not started", sort_order: 0, created_at: "2026-12-25T00:00:00Z", locked: 1 },
    { id: "s2", name: "Started", sort_order: 1, created_at: "2026-12-25T00:00:00Z", locked: 0 },
    { id: "s3", name: "Done", sort_order: 2, created_at: "2026-12-25T00:00:00Z", locked: 1 },
  ];
}

function task(title: string, extra: Partial<Task> = {}): Task {
  const today = localToday();
  return {
    id: extra.id ?? "01900000-0000-7000-8000-000000000001",
    raw_input: title,
    title,
    category: "Inbox",
    priority: "normal",
    due_at: extra.due_at ?? { String: today, Valid: true },
    status: "open",
    ai_status: "done",
    ai_error: { String: "", Valid: false },
    retry_count: 0,
    next_run_at: "2026-12-25T00:00:00Z",
    external_refs: "[]",
    created_at: extra.created_at ?? "2026-12-25T00:00:00Z",
    updated_at: "2026-12-25T00:00:00Z",
    deleted_at: { String: "", Valid: false },
    capture_id: { String: "01900000-0000-7000-8000-000000000099", Valid: true },
    parent_task_id: extra.parent_task_id ?? { String: "", Valid: false },
    sort_order: 0,
    source_quote: title,
    time_phrase: "",
    user_edited: 0,
    state_id: extra.state_id ?? { String: "s1", Valid: true },
    description: title,
    starts_at: extra.starts_at ?? { String: today, Valid: true },
    finished_at: extra.finished_at ?? { String: "", Valid: false },
  };
}

function pendingCapture(raw: string, status = "pending"): Capture {
  return {
    id: "01900000-0000-7000-8000-000000000099",
    raw_text: raw,
    granularity: "normal",
    ai_status: status,
    ai_error: { String: "", Valid: false },
    retry_count: 0,
    next_run_at: "2026-12-25T00:00:00Z",
    created_at: "2026-12-25T00:00:00Z",
    updated_at: "2026-12-25T00:00:00Z",
    model_output_json: { String: "", Valid: false },
    user_edited: 0,
    training_exported: 0,
    training_excluded: 0,
  };
}

function board(items: Task[] = [], pending: Capture[] = []) {
  return {
    pending,
    tasks: items,
    recent: items.filter((item) => !item.parent_task_id.Valid).slice(0, 3),
    tags: {},
    states: states(),
  };
}

describe("MainView", () => {
  beforeEach(() => {
    listBoard.mockReset();
    capture.mockReset();
    updateTask.mockReset();
    deleteTask.mockReset();
    skipDelete.mockReset();
    setSkipDelete.mockReset();
    createState.mockReset();
    renameState.mockReset();
    reorderStates.mockReset();
    moveTask.mockReset();
    retryCapture.mockReset();
    dismissCapture.mockReset();
    deleteState.mockReset();
    runtimeStatus.mockReset();
    runtimeStatus.mockResolvedValue({ phase: "ready", backend: "metal", percent: 100, message: "", ready: true, endpoint: "" });
    setSize.mockReset();
    setMinSize.mockReset();
    listBoard.mockResolvedValue(board());
    capture.mockResolvedValue(pendingCapture("buy milk"));
    updateTask.mockResolvedValue(task("buy oat milk"));
    deleteTask.mockResolvedValue(undefined);
    skipDelete.mockResolvedValue(false);
    setSkipDelete.mockResolvedValue(undefined);
    createState.mockResolvedValue(states()[1]);
    renameState.mockResolvedValue(states()[1]);
    reorderStates.mockResolvedValue(undefined);
    moveTask.mockResolvedValue(task("buy milk", { state_id: { String: "s2", Valid: true } }));
    retryCapture.mockResolvedValue(undefined);
    dismissCapture.mockResolvedValue(undefined);
    deleteState.mockResolvedValue(undefined);
    localStorage.clear();
  });

  afterEach(() => {
    cleanup();
  });

  it("renders the split layout without placeholder or icon", async () => {
    const { container } = render(MainView);
    expect(screen.queryByRole("heading")).toBeNull();
    const input = screen.getByRole("textbox");
    expect(input).not.toHaveAttribute("placeholder");
    expect(screen.getByRole("button", { name: "Capture" })).toBeDisabled();
    expect(container.querySelector("main")).not.toBeNull();
    expect(container.querySelector(".compose")).not.toBeNull();
    expect(container.querySelector(".stack")).not.toBeNull();
    expect(container.querySelector(".tasks")).not.toBeNull();
    expect(screen.getByRole("button", { name: "Menu" })).toBeInTheDocument();
    expect(screen.queryByText("task-app")).toBeNull();
    expect(screen.queryByRole("button", { name: "Edit states" })).toBeNull();
    expect(container.querySelector(".tasks .tasks-head .toolbar .daybar")).not.toBeNull();
    expect(container.querySelector(".tasks .tasks-body")).not.toBeNull();
    expect(input).toHaveAttribute("rows", "3");
    await waitFor(() => expect(listBoard).toHaveBeenCalled());
  });

  it("keeps a fixed compose column when the panel opens", async () => {
    const user = userEvent.setup();
    const { container } = render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    await user.click(screen.getByRole("button", { name: "Edit states" }));
    expect(container.querySelector("main")?.className).toContain("wide");
    expect(setSize).toHaveBeenCalledWith(1200, 680);
    expect(setMinSize).toHaveBeenCalledWith(1080, 480);
    expect(setPosition).toHaveBeenCalledWith(528, 170);
  });

  it("shows a clock time next to a timed task title", async () => {
    const today = localToday();
    listBoard.mockResolvedValue(
      board([
        task("call dentist", {
          starts_at: { String: `${today}T15:00:00`, Valid: true },
          due_at: { String: `${today}T16:00:00`, Valid: true },
        }),
      ]),
    );
    render(MainView);
    expect(await screen.findByText("call dentist")).toBeInTheDocument();
    expect(document.querySelector(".time")?.textContent).toMatch(/3:00/);
    expect(document.querySelector(".time")?.textContent).toMatch(/4:00/);
  });

  it("shows and saves clock times in the task editor", async () => {
    const user = userEvent.setup();
    const today = localToday();
    listBoard.mockResolvedValue(
      board([
        task("call dentist", {
          starts_at: { String: `${today}T15:00:00`, Valid: true },
          due_at: { String: `${today}T16:00:00`, Valid: true },
        }),
      ]),
    );
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Edit task" }));
    expect(screen.getByLabelText("Start time")).toHaveValue("15:00");
    expect(screen.getByLabelText("End time")).toHaveValue("16:00");
    await user.clear(screen.getByLabelText("Start time"));
    await user.type(screen.getByLabelText("Start time"), "17:30");
    await user.clear(screen.getByLabelText("End time"));
    await user.type(screen.getByLabelText("End time"), "18:15");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(updateTask).toHaveBeenCalled());
    expect(updateTask.mock.calls[0][0]).toMatchObject({
      starts_at: `${today}T17:30:00`,
      due_at: `${today}T18:15:00`,
    });
  });

  it("shows a quiet local AI setup pill while the runtime is installing", async () => {
    listBoard.mockResolvedValue(board([task("buy milk")]));
    runtimeStatus.mockResolvedValue({
      phase: "download-model",
      backend: "metal",
      percent: 42,
      message: "Setting up local AI (Metal)... 42%",
      ready: false,
      endpoint: "",
    });
    render(MainView);
    expect(await screen.findByText("Setting up local AI (Metal)... 42%")).toBeInTheDocument();
  });

  it("groups today's tasks under states", async () => {
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    expect(await screen.findByText("buy milk")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "▾ Not started" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Move down" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Move up" })).toBeNull();
  });

  it("opens the task editor from the pencil and closes on cancel", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Edit task" }));
    expect(screen.getByLabelText("Name")).toHaveValue("buy milk");
    await user.click(screen.getByRole("button", { name: "Cancel" }));
    expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
  });

  it("saves the task editor and closes it", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Edit task" }));
    const name = screen.getByLabelText("Name");
    await user.clear(name);
    await user.type(name, "buy oat milk");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(updateTask).toHaveBeenCalled());
    expect(screen.queryByRole("button", { name: "Save" })).toBeNull();
  });

  it("blocks opening another task while the editor is dirty", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(
      board([
        task("buy milk"),
        task("call mom", { id: "01900000-0000-7000-8000-000000000002" }),
      ]),
    );
    render(MainView);
    const edits = await screen.findAllByRole("button", { name: "Edit task" });
    await user.click(edits[0]);
    await user.type(screen.getByLabelText("Name"), " now");
    await user.click(edits[1]);
    expect(screen.getByLabelText("Name")).toHaveValue("buy milk now");
  });

  it("asks before deleting unless confirmation is skipped", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Delete task" }));
    expect(screen.getByText("Delete this task?")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(deleteTask).toHaveBeenCalled());
  });

  it("opens the states menu with an in-row add field and an X close", async () => {
    const user = userEvent.setup();
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    expect(screen.getByRole("button", { name: "Edit states" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Calendar" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Edit states" }));
    expect(screen.getByRole("button", { name: "Edit states" })).toBeInTheDocument();
    expect(screen.getByText("Menu")).toBeInTheDocument();
    expect(screen.getByText("Not started")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Cancel" })).toBeNull();
    const head = document.querySelector(".states-head");
    expect(head?.firstElementChild?.querySelector("[aria-label='Close states']")).not.toBeNull();
    expect(head?.lastElementChild?.textContent).toBe("Add");
    await user.click(screen.getByRole("button", { name: "Add" }));
    expect(screen.getByRole("button", { name: "Close states" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Close states" }));
    expect(screen.queryByRole("button", { name: "Close states" })).toBeNull();
  });

  it("closes the hamburger when the dimmed task column is clicked", async () => {
    const user = userEvent.setup();
    const { container } = render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    expect(screen.getByText("Menu")).toBeInTheDocument();
    const dim = container.querySelector(".tasks-dim") as HTMLButtonElement;
    expect(dim).not.toBeNull();
    await user.click(dim);
    expect(screen.queryByText("Menu")).toBeNull();
    expect(container.querySelector(".tasks-dim")).toBeNull();
  });

  it("opens calendar setup from the hamburger menu", async () => {
    const user = userEvent.setup();
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    await user.click(screen.getByRole("button", { name: "Calendar" }));
    expect(screen.getByRole("button", { name: "Calendar" })).toBeInTheDocument();
    expect(await screen.findByRole("button", { name: "Close calendar" })).toBeInTheDocument();
    expect(screen.getByLabelText("Send events to")).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Home · iCloud" })).toBeInTheDocument();
  });

  it("hides in-progress captures and still shows recently added", async () => {
    listBoard.mockResolvedValue(board([task("buy milk")], [pendingCapture("buy milk and call mom")]));
    render(MainView);
    expect(await screen.findByText("Recently Added")).toBeInTheDocument();
    expect(screen.queryByText("In progress")).toBeNull();
    expect(screen.queryByText("Unpacking brain dump...")).toBeNull();
  });

  it("retries and edits a failed capture", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([], [pendingCapture("call mom", "failed")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Retry" }));
    await waitFor(() => expect(retryCapture).toHaveBeenCalled());
    await user.click(screen.getByRole("button", { name: "Edit" }));
    expect(screen.getByRole("textbox")).toHaveValue("call mom");
  });

  it("hides tomorrow-only tasks from today and can switch days", async () => {
    const user = userEvent.setup();
    const tomorrow = shiftDay(localToday(), 1);
    listBoard.mockResolvedValue(
      board([
        task("today task"),
        task("friday task", {
          id: "01900000-0000-7000-8000-000000000003",
          starts_at: { String: tomorrow, Valid: true },
          due_at: { String: tomorrow, Valid: true },
        }),
      ]),
    );
    render(MainView);
    expect(await screen.findByText("today task")).toBeInTheDocument();
    expect(screen.queryByText("friday task")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Next day" }));
    expect(await screen.findByText("friday task")).toBeInTheDocument();
  });

  it("moves a task down a state and can jump back to today", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Move down" }));
    await waitFor(() => expect(moveTask).toHaveBeenCalledWith("01900000-0000-7000-8000-000000000001", "s2"));
    await user.click(screen.getByRole("button", { name: "Next day" }));
    expect(screen.getByRole("button", { name: "Jump to today" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Jump to today" }));
    expect(screen.queryByRole("button", { name: "Jump to today" })).toBeNull();
  });

  it("blocks Edit states while the editor is dirty", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Edit task" }));
    await user.type(screen.getByLabelText("Name"), " now");
    await user.click(screen.getByRole("button", { name: "Menu" }));
    await user.click(screen.getByRole("button", { name: "Edit states" }));
    expect(screen.getByRole("button", { name: "Save" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Close states" })).toBeNull();
  });

  it("does not offer delete on locked states", async () => {
    const user = userEvent.setup();
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    await user.click(screen.getByRole("button", { name: "Edit states" }));
    expect(screen.getByRole("button", { name: "Delete state" })).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Delete state" })).toHaveLength(1);
  });

  it("captures trimmed semantic text", async () => {
    const user = userEvent.setup();
    render(MainView);
    const input = screen.getByRole("textbox");
    await user.type(input, "  buy milk  ");
    await user.click(screen.getByRole("button", { name: "Capture" }));
    await waitFor(() => expect(capture).toHaveBeenCalledWith("buy milk"));
    expect(input).toHaveValue("");
  });

  it("captures from the main input when Enter is pressed", async () => {
    const user = userEvent.setup();
    render(MainView);
    const input = screen.getByRole("textbox");
    await user.type(input, "call mom");
    await user.keyboard("{Enter}");
    await waitFor(() => expect(capture).toHaveBeenCalledWith("call mom"));
    expect(input).toHaveValue("");
  });

  it("reorders states only from the grip and clamps locked boundaries", async () => {
    const user = userEvent.setup();
    const { container } = render(MainView);
    await user.click(await screen.findByRole("button", { name: "Menu" }));
    await user.click(screen.getByRole("button", { name: "Edit states" }));
    expect(screen.queryByText("drag the handle to reorder")).toBeNull();
    const rows = [...container.querySelectorAll(".state-row")] as HTMLElement[];
    expect(rows).toHaveLength(3);
    expect(rows[0].querySelector(".handle")).toBeNull();
    expect(rows[2].querySelector(".handle")).toBeNull();
    const handle = rows[1].querySelector(".handle") as HTMLElement;
    expect(handle).toHaveAttribute("draggable", "true");
    expect(rows[1]).not.toHaveAttribute("draggable", "true");
    expect(handle.className).toContain("handle");

    handle.dispatchEvent(new Event("dragstart", { bubbles: true }));
    await waitFor(() => expect(rows[1].className).toContain("dragging"));
    expect(handle.className).toContain("grabbing");

    rows[0].dispatchEvent(new MouseEvent("dragover", { bubbles: true, clientY: 0 }));
    await waitFor(() => expect(rows[1].className).toContain("drop-before"));
    expect(rows[0].className).not.toContain("drop-before");

    rows[2].dispatchEvent(new MouseEvent("dragover", { bubbles: true, clientY: 999 }));
    await waitFor(() => expect(rows[1].className).toContain("drop-after"));
    expect(rows[2].className).not.toContain("drop-after");

    handle.dispatchEvent(new Event("dragend", { bubbles: true }));
    await waitFor(() => expect(rows[1].className).not.toContain("dragging"));
    expect(rows[1].className).not.toContain("drop-before");
    expect(rows[1].className).not.toContain("drop-after");
    expect(handle.className).not.toContain("grabbing");
  });

  it("tightens delete dialog spacing", async () => {
    const user = userEvent.setup();
    listBoard.mockResolvedValue(board([task("buy milk")]));
    const { container } = render(MainView);
    await user.click(await screen.findByRole("button", { name: "Delete task" }));
    const confirm = container.querySelector(".confirm") as HTMLElement;
    expect(confirm).not.toBeNull();
    expect(confirm.querySelector(".skip")).not.toBeNull();
    expect(confirm.querySelector(".actions")).not.toBeNull();
  });

  it("keeps the day header sticky and the arrows centered on the date", async () => {
    const { container } = render(MainView);
    await waitFor(() => expect(listBoard).toHaveBeenCalled());
    const tasks = container.querySelector(".tasks") as HTMLElement;
    const head = container.querySelector(".tasks-head") as HTMLElement;
    const body = container.querySelector(".tasks-body") as HTMLElement;
    const daybar = container.querySelector(".daybar") as HTMLElement;
    expect(tasks.contains(head)).toBe(true);
    expect(tasks.contains(body)).toBe(true);
    expect(head.contains(daybar)).toBe(true);
    expect(body.contains(daybar)).toBe(false);
    expect(daybar.querySelector("[aria-label='Previous day']")).not.toBeNull();
    expect(daybar.querySelector("[aria-label='Next day']")).not.toBeNull();
  });

  it("keeps the compose stack centered across repeated deletes", async () => {
    const user = userEvent.setup();
    const items = [
      task("one", { id: "01900000-0000-7000-8000-000000000011" }),
      task("two", { id: "01900000-0000-7000-8000-000000000012" }),
      task("three", { id: "01900000-0000-7000-8000-000000000013" }),
    ];
    listBoard.mockResolvedValue(board(items));
    skipDelete.mockResolvedValue(true);
    const { container } = render(MainView);
    expect(await screen.findByText("one")).toBeInTheDocument();
    const stack = container.querySelector(".stack") as HTMLElement;
    const compose = container.querySelector(".compose") as HTMLElement;
    expect(stack).not.toBeNull();
    expect(compose.classList.contains("compose")).toBe(true);

    let remaining = [...items];
    for (const title of ["one", "two", "three"]) {
      remaining = remaining.filter((item) => item.title !== title);
      listBoard.mockResolvedValue(board(remaining));
      const row = screen.getByText(title).closest("li");
      await user.click(row!.querySelector("[aria-label='Delete task']") as HTMLElement);
      await waitFor(() => expect(screen.queryByText(title)).toBeNull());
      expect(container.querySelector(".stack")).toBe(stack);
    }
  });

  it("lets a parent task change its date from the editor", async () => {
    const user = userEvent.setup();
    const tomorrow = shiftDay(localToday(), 1);
    listBoard.mockResolvedValue(board([task("buy milk")]));
    render(MainView);
    await user.click(await screen.findByRole("button", { name: "Edit task" }));
    await user.click(screen.getByRole("button", { name: "Edit date" }));
    if (tomorrow.slice(0, 7) !== localToday().slice(0, 7)) {
      await user.click(screen.getByRole("button", { name: "Next month" }));
    }
    const dayNumber = String(Number(tomorrow.slice(8)));
    await user.click(screen.getByRole("button", { name: dayNumber }));
    await user.click(screen.getByRole("button", { name: dayNumber }));
    await user.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => expect(updateTask).toHaveBeenCalled());
    expect(updateTask.mock.calls[0][0]).toMatchObject({
      id: "01900000-0000-7000-8000-000000000001",
      starts_at: tomorrow,
      due_at: tomorrow,
    });
  });
});
