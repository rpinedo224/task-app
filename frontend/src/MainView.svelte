<script lang="ts">
  import { onMount, tick } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import { TaskService } from "../bindings/task-app/internal/service";
  import type { CalendarSetup as ServiceCalendarSetup } from "../bindings/task-app/internal/service/models";
  import type { Capture, Task, TaskState } from "../bindings/task-app/internal/store/sqlcdb/models";
  import { fitTextarea } from "./fitTextarea";
  import { addHour, clockValue, dayLabel, localDay, localToday, shiftDay, stampWithTime, timeRangeLabel, visibleOnDay } from "./day";
  import Calendar from "./Calendar.svelte";
  import PencilIcon from "./PencilIcon.svelte";
  import TrashIcon from "./TrashIcon.svelte";
  import BarsIcon from "./BarsIcon.svelte";
  import ChevronUpIcon from "./ChevronUpIcon.svelte";
  import ChevronDownIcon from "./ChevronDownIcon.svelte";
  import ChevronLeftIcon from "./ChevronLeftIcon.svelte";
  import ChevronRightIcon from "./ChevronRightIcon.svelte";
  import XMarkIcon from "./XMarkIcon.svelte";

  type Panel = "none" | "task" | "states" | "calendar";
  type CalendarInfo = { id: string; title: string; source: string };
  type CalendarSetup = {
    supported: boolean;
    status: string;
    calendars: CalendarInfo[];
    selected_id: string;
    default_id: string;
  };
  type ConfirmKind = "task" | "tree" | "state";

  const PANEL = 320;
  const MIN_WIDTH = 760;
  const MIN_HEIGHT = 480;
  const COLLAPSE_KEY = "task-app.collapsed";

  let input = $state("");
  let pending = $state<Capture[]>([]);
  let tasks = $state<Task[]>([]);
  let recent = $state<Task[]>([]);
  let tags = $state<Record<string, string[]>>({});
  let states = $state<TaskState[]>([]);
  let error = $state("");
  let runtimeMessage = $state("");
  let busy = $state(false);
  let panel = $state<Panel>("none");
  let editingID = $state("");
  let draftTitle = $state("");
  let draftState = $state("");
  let draftTags = $state<string[]>([]);
  let draftTag = $state("");
  let draftStart = $state("");
  let draftEnd = $state("");
  let draftStartTime = $state("");
  let draftEndTime = $state("");
  let draftDescription = $state("");
  let originTitle = $state("");
  let originState = $state("");
  let originTags = $state<string[]>([]);
  let originStart = $state("");
  let originEnd = $state("");
  let originStartTime = $state("");
  let originEndTime = $state("");
  let originDescription = $state("");
  let confirmID = $state("");
  let confirmKind = $state<ConfirmKind>("task");
  let skipConfirm = $state(false);
  let skipNext = $state(false);
  let newState = $state("");
  let addingState = $state(false);
  let renamingID = $state("");
  let renameDraft = $state("");
  let dragID = $state("");
  let dropID = $state("");
  let dropPlace = $state<"before" | "after" | "">("");
  let today = $state(localToday());
  let selected = $state(localToday());
  let followToday = $state(true);
  let calendarOpen = $state(false);
  let editorCalendar = $state(false);
  let rangeAnchor = $state("");
  let collapsed = $state<string[]>(loadCollapsed());
  let heldMidnight = $state(false);
  let failedEditID = $state("");
  let overflow = $state(false);
  let menuOpen = $state(false);
  let calendarSetup = $state<CalendarSetup>({
    supported: false,
    status: "not_determined",
    calendars: [],
    selected_id: "",
    default_id: "",
  });
  let field: HTMLTextAreaElement | undefined = $state();
  let compose: HTMLElement | undefined = $state();
  let stack: HTMLElement | undefined = $state();
  let tasksPane: HTMLElement | undefined = $state();
  let tasksWidth = $state(0);
  let layoutLock = $state(false);

  const doneID = $derived(states[states.length - 1]?.id ?? "");
  const dirty = $derived(
    panel === "task" &&
      (draftTitle !== originTitle ||
        draftState !== originState ||
        draftStart !== originStart ||
        draftEnd !== originEnd ||
        draftStartTime !== originStartTime ||
        draftEndTime !== originEndTime ||
        draftDescription !== originDescription ||
        draftTags.join("\0") !== originTags.join("\0")),
  );

  function loadCollapsed(): string[] {
    try {
      const raw = localStorage.getItem(COLLAPSE_KEY);
      const parsed = raw ? (JSON.parse(raw) as unknown) : [];
      return Array.isArray(parsed) ? parsed.filter((item) => typeof item === "string") : [];
    } catch {
      return [];
    }
  }

  function saveCollapsed() {
    localStorage.setItem(COLLAPSE_KEY, JSON.stringify(collapsed));
  }

  function taskDay(task: Task): { start: string; end: string; finished: string } {
    const start = task.starts_at.Valid ? localDay(task.starts_at.String) : today;
    const end = task.due_at.Valid ? localDay(task.due_at.String) : start;
    const finished = task.finished_at?.Valid ? localDay(task.finished_at.String) : "";
    return { start, end, finished };
  }

  function stateOf(task: Task): string {
    return task.state_id.Valid ? task.state_id.String : (states[0]?.id ?? "");
  }

  function isDone(task: Task): boolean {
    return stateOf(task) === doneID;
  }

  function childrenOf(id: string): Task[] {
    return tasks.filter((task) => task.parent_task_id.Valid && task.parent_task_id.String === id);
  }

  function parentOf(task: Task): Task | undefined {
    if (!task.parent_task_id.Valid) return undefined;
    return tasks.find((item) => item.id === task.parent_task_id.String);
  }

  function onDay(task: Task): boolean {
    const days = taskDay(task);
    return visibleOnDay(days.start, days.end, days.finished, selected, today, isDone(task));
  }

  function splitChildren(parent: Task, stateID: string): Task[] {
    return childrenOf(parent.id).filter((child) => stateOf(child) === stateID && onDay(child));
  }

  function visibleTopLevel(): Task[] {
    return tasks.filter((task) => {
      if (task.parent_task_id.Valid) return false;
      if (onDay(task)) return true;
      return childrenOf(task.id).some((child) => onDay(child));
    });
  }

  async function refresh() {
    try {
      const board = await TaskService.ListBoard();
      pending = board.pending ?? [];
      tasks = board.tasks ?? [];
      recent = board.recent ?? [];
      tags = Object.fromEntries(
        Object.entries(board.tags ?? {}).map(([id, names]) => [id, names ?? []]),
      );
      states = board.states ?? [];
      skipConfirm = await TaskService.SkipDeleteConfirm();
      const runtime = await TaskService.RuntimeStatus();
      runtimeMessage = runtime.ready ? "" : runtime.message;
      error = "";
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function capture() {
    const text = input.trim();
    if (!text || busy) return;
    busy = true;
    try {
      await TaskService.Capture(text);
      if (failedEditID) {
        await TaskService.DismissCapture(failedEditID);
        failedEditID = "";
      }
      input = "";
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  let panelOrigin: { x: number; y: number; width: number; height: number } | null = null;

  async function fitWindowOnScreen(width: number, height: number, x: number, y: number) {
    const screen = await Window.GetScreen();
    const area = screen.WorkArea;
    const nextWidth = Math.min(width, area.Width);
    const nextHeight = Math.min(height, area.Height);
    let nextX = x;
    let nextY = y;
    if (nextX + nextWidth > area.X + area.Width) {
      nextX = area.X + area.Width - nextWidth;
    }
    if (nextY + nextHeight > area.Y + area.Height) {
      nextY = area.Y + area.Height - nextHeight;
    }
    if (nextX < area.X) nextX = area.X;
    if (nextY < area.Y) nextY = area.Y;
    await Window.SetSize(nextWidth, nextHeight);
    if (nextX !== x || nextY !== y) await Window.SetPosition(nextX, nextY);
  }

  function lockTasksColumn() {
    const width = Math.round(tasksPane?.getBoundingClientRect().width ?? 0);
    if (width > 0) tasksWidth = width;
    layoutLock = tasksWidth > 0;
  }

  function unlockTasksColumn() {
    layoutLock = false;
  }

  async function revealPanel(next: Panel) {
    if (panelOrigin === null) {
      lockTasksColumn();
      await tick();
      await resizeWindow(true);
    }
    panel = next;
    await tick();
    unlockTasksColumn();
  }

  async function hidePanel() {
    const wasOpen = panel !== "none";
    if (wasOpen) {
      lockTasksColumn();
      await tick();
    }
    panel = "none";
    if (wasOpen) {
      await tick();
      await resizeWindow(false);
    }
    unlockTasksColumn();
  }

  async function resizeWindow(open: boolean) {
    try {
      const size = await Window.Size();
      const pos = await Window.Position();
      const maximised = await Window.IsMaximised();
      if (open) {
        panelOrigin = { x: pos.x, y: pos.y, width: size.width, height: size.height };
        if (!maximised) await fitWindowOnScreen(size.width + PANEL, size.height, pos.x, pos.y);
        await Window.SetMinSize(MIN_WIDTH + PANEL, MIN_HEIGHT);
      } else {
        await Window.SetMinSize(MIN_WIDTH, MIN_HEIGHT);
        if (!maximised) {
          const width = panelOrigin?.width ?? Math.max(MIN_WIDTH, size.width - PANEL);
          const height = panelOrigin?.height ?? size.height;
          const x = panelOrigin?.x ?? pos.x;
          const y = panelOrigin?.y ?? pos.y;
          await fitWindowOnScreen(width, height, x, y);
        }
        panelOrigin = null;
      }
    } catch {
      return;
    }
  }

  function blocked(): boolean {
    return dirty;
  }

  async function openTask(task: Task) {
    if (blocked()) return;
    editingID = task.id;
    draftTitle = task.title;
    draftState = stateOf(task);
    draftTags = [...(tags[task.id] ?? [])];
    draftTag = "";
    const days = taskDay(task);
    draftStart = days.start;
    draftEnd = days.end;
    draftStartTime = task.starts_at.Valid ? clockValue(task.starts_at.String) : "";
    draftEndTime = task.due_at.Valid ? clockValue(task.due_at.String) : "";
    draftDescription = task.description || task.raw_input;
    originTitle = draftTitle;
    originState = draftState;
    originTags = [...draftTags];
    originStart = draftStart;
    originEnd = draftEnd;
    originStartTime = draftStartTime;
    originEndTime = draftEndTime;
    originDescription = draftDescription;
    editorCalendar = false;
    rangeAnchor = "";
    await revealPanel("task");
  }

  async function openStates() {
    if (blocked()) return;
    addingState = false;
    renamingID = "";
    await revealPanel("states");
  }

  async function openCalendar() {
    if (blocked()) return;
    await revealPanel("calendar");
    await loadCalendar(true);
  }

  function applyCalendarSetup(setup: ServiceCalendarSetup) {
    calendarSetup = {
      supported: setup.supported,
      status: setup.status,
      calendars: setup.calendars ?? [],
      selected_id: setup.selected_id,
      default_id: setup.default_id,
    };
  }

  async function loadCalendar(request: boolean) {
    try {
      applyCalendarSetup(
        request
          ? await TaskService.RequestCalendarAccess()
          : await TaskService.CalendarStatus(),
      );
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function chooseCalendar(id: string) {
    try {
      applyCalendarSetup(await TaskService.SetCalendarID(id));
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function closePanel() {
    if (panel === "task" && dirty) return;
    if (panel === "states") await flushStates();
    await hidePanel();
    editingID = "";
    addingState = false;
    renamingID = "";
    editorCalendar = false;
    if (heldMidnight) applyMidnight();
  }

  async function cancelEditor() {
    await hidePanel();
    editingID = "";
    editorCalendar = false;
    if (heldMidnight) applyMidnight();
  }

  function addDraftTag() {
    const name = draftTag.trim();
    if (!name || draftTags.includes(name)) {
      draftTag = "";
      return;
    }
    draftTags = [...draftTags, name];
    draftTag = "";
  }

  async function saveTask() {
    const title = draftTitle.trim();
    if (!title || !editingID) return;
    if (draftEnd < draftStart) {
      error = "End date is before start date";
      return;
    }
    if (draftStart === draftEnd && draftStartTime && draftEndTime && draftEndTime < draftStartTime) {
      error = "End time is before start time";
      return;
    }
    const startsAt = draftStart === draftEnd ? stampWithTime(draftStart, draftStartTime) : draftStart;
    const dueAt =
      draftStart === draftEnd ? stampWithTime(draftEnd || draftStart, draftEndTime || draftStartTime) : draftEnd || draftStart;
    try {
      await TaskService.UpdateTask({
        id: editingID,
        title,
        category: "",
        priority: "",
        due_at: dueAt,
        starts_at: startsAt,
        description: draftDescription,
        state_id: draftState,
        tags: draftTags,
      });
      await refresh();
      await hidePanel();
      editingID = "";
      editorCalendar = false;
      if (heldMidnight) applyMidnight();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  function pickEditorDay(day: string) {
    const editing = tasks.find((task) => task.id === editingID);
    if (editing?.parent_task_id.Valid) return;
    if (!rangeAnchor) {
      rangeAnchor = day;
      draftStart = day;
      draftEnd = day;
      return;
    }
    if (day === rangeAnchor) {
      draftStart = day;
      draftEnd = day;
      rangeAnchor = "";
      editorCalendar = false;
      return;
    }
    if (day < rangeAnchor) {
      error = "End date is before start date";
      return;
    }
    draftStart = rangeAnchor;
    draftEnd = day;
    if (draftStart !== draftEnd) {
      draftStartTime = "";
      draftEndTime = "";
    }
    rangeAnchor = "";
    editorCalendar = false;
  }

  function changeStartTime(value: string) {
    draftStartTime = value;
    if (value && !draftEndTime) draftEndTime = addHour(value);
    if (!value) draftEndTime = "";
  }

  async function requestDelete(task: Task) {
    const tree = !task.parent_task_id.Valid && childrenOf(task.id).length > 0;
    if (skipConfirm && !tree) {
      await removeTask(task.id);
      return;
    }
    confirmID = task.id;
    confirmKind = tree ? "tree" : "task";
    skipNext = false;
  }

  async function requestDeleteState(state: TaskState) {
    confirmID = state.id;
    confirmKind = "state";
    skipNext = false;
  }

  async function confirmDelete() {
    if (!confirmID) return;
    if (confirmKind !== "tree" && skipNext) {
      await TaskService.SetSkipDeleteConfirm(true);
      skipConfirm = true;
    }
    if (confirmKind === "state") {
      await TaskService.DeleteState(confirmID);
      confirmID = "";
      await refresh();
      return;
    }
    await removeTask(confirmID);
    confirmID = "";
  }

  async function removeTask(id: string) {
    try {
      await TaskService.DeleteTask(id);
      const editing = tasks.find((task) => task.id === editingID);
      if (editingID === id || (editing && parentOf(editing)?.id === id)) {
        await hidePanel();
        editingID = "";
        if (heldMidnight) applyMidnight();
      }
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function moveTask(task: Task, delta: number) {
    const index = states.findIndex((state) => state.id === stateOf(task));
    const next = states[index + delta];
    if (!next) return;
    try {
      const updated = await TaskService.MoveTaskState(task.id, next.id);
      if (editingID === task.id) {
        draftState = updated.state_id.Valid ? updated.state_id.String : next.id;
        originState = draftState;
      }
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function createState() {
    const name = newState.trim();
    if (!name) {
      addingState = false;
      newState = "";
      return;
    }
    try {
      await TaskService.CreateState(name);
      newState = "";
      addingState = false;
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function saveRename(id: string) {
    const name = renameDraft.trim();
    if (!name) {
      renamingID = "";
      return;
    }
    try {
      await TaskService.RenameState(id, name);
      renamingID = "";
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function flushStates() {
    if (renamingID) await saveRename(renamingID);
    if (addingState) await createState();
  }

  function resetDrag() {
    dragID = "";
    dropID = "";
    dropPlace = "";
  }

  function unlockedDrop(targetID: string, place: "before" | "after"): { id: string; place: "before" | "after" } {
    const index = states.findIndex((state) => state.id === targetID);
    const last = states.length - 1;
    if (index <= 0) {
      return { id: states[1]?.id ?? targetID, place: "before" };
    }
    if (index >= last) {
      return { id: states[last - 1]?.id ?? targetID, place: "after" };
    }
    return { id: targetID, place };
  }

  function hoverDrop(targetID: string, event: DragEvent) {
    event.preventDefault();
    if (!dragID) return;
    const row = event.currentTarget as HTMLElement;
    const rect = row.getBoundingClientRect();
    const place = event.clientY < rect.top + rect.height / 2 ? "before" : "after";
    const next = unlockedDrop(targetID, place);
    dropID = next.id;
    dropPlace = next.place;
  }

  async function dropState() {
    if (!dragID || !dropID) {
      resetDrag();
      return;
    }
    const ids = states.map((state) => state.id);
    const from = ids.indexOf(dragID);
    let to = ids.indexOf(dropID);
    if (dropPlace === "after") to += 1;
    if (from <= 0 || from >= ids.length - 1) {
      resetDrag();
      return;
    }
    if (to < 1) to = 1;
    if (to > ids.length - 1) to = ids.length - 1;
    ids.splice(from, 1);
    if (from < to) to -= 1;
    if (to < 1) to = 1;
    if (to > ids.length - 1) to = ids.length - 1;
    ids.splice(to, 0, dragID);
    resetDrag();
    if (ids.join("\0") === states.map((state) => state.id).join("\0")) return;
    try {
      await TaskService.ReorderStates(ids);
      await refresh();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  function setDay(day: string) {
    if (blocked()) return;
    selected = day;
    followToday = day === today;
    calendarOpen = false;
  }

  function applyMidnight() {
    const next = localToday();
    const previous = today;
    today = next;
    heldMidnight = false;
    if (followToday || selected === previous || selected === shiftDay(previous, 1)) {
      selected = next;
      followToday = true;
    }
  }

  function checkMidnight() {
    const next = localToday();
    if (next === today) return;
    if (dirty) {
      heldMidnight = true;
      return;
    }
    applyMidnight();
  }

  function toggleCollapse(id: string) {
    collapsed = collapsed.includes(id) ? collapsed.filter((item) => item !== id) : [...collapsed, id];
    saveCollapsed();
  }

  function resizeInput() {
    if (!field) return;
    const minHeight = Math.round(parseFloat(getComputedStyle(field).minHeight) || 0);
    const maxHeight = compose ? Math.max(minHeight, Math.floor(compose.clientHeight * 0.55)) : 240;
    fitTextarea(field, maxHeight, minHeight);
    overflow = Boolean(stack && compose && stack.scrollHeight > compose.clientHeight + 1);
  }

  const failed = $derived(pending.filter((item) => item.ai_status === "failed"));

  function canMoveUp(task: Task): boolean {
    const index = states.findIndex((state) => state.id === stateOf(task));
    if (index <= 0) return false;
    const parent = parentOf(task);
    if (!parent) return true;
    return index > states.findIndex((state) => state.id === stateOf(parent));
  }

  function canMoveDown(task: Task): boolean {
    const index = states.findIndex((state) => state.id === stateOf(task));
    return index >= 0 && index < states.length - 1;
  }

  $effect(() => {
    input;
    pending;
    recent;
    resizeInput();
  });

  onMount(() => {
    void Window.SetBackgroundColour(10, 10, 10, 255);
    void refresh();
    resizeInput();
    const onResize = () => resizeInput();
    const timer = window.setInterval(checkMidnight, 15000);
    window.addEventListener("resize", onResize);
    const off = Events.On("tasks:updated", () => {
      void refresh();
    });
    const offRuntime = Events.On("runtime:progress", (event) => {
      const progress = event.data as { ready?: boolean; message?: string };
      runtimeMessage = progress?.ready ? "" : (progress?.message ?? "");
    });
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape" && menuOpen) menuOpen = false;
      if (!confirmID) return;
      if (event.key === "Escape") confirmID = "";
      if (event.key === "Enter") void confirmDelete();
    };
    window.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("resize", onResize);
      window.removeEventListener("keydown", onKey);
      window.clearInterval(timer);
      off();
      offRuntime();
    };
  });
</script>

<main
  class={{ wide: panel !== "none", locked: layoutLock }}
  style={layoutLock ? `--tasks-width: ${tasksWidth}px` : undefined}
>
  <section class={{ compose: true, overflow }} bind:this={compose}>
    <div class="stack" bind:this={stack}>
      <form
        onsubmit={(event) => {
          event.preventDefault();
          void capture();
        }}
      >
        <textarea
          bind:this={field}
          bind:value={input}
          maxlength="4000"
          autocomplete="off"
          spellcheck="true"
          rows="3"
          oninput={resizeInput}
          onkeydown={(event) => {
            if (event.key === "Enter" && !event.shiftKey) {
              event.preventDefault();
              void capture();
            }
          }}
        ></textarea>
        <button type="submit" disabled={busy || input.trim() === ""}>Capture</button>
      </form>
      {#if error}
        <p class="error">{error}</p>
      {/if}
      {#if failed.length > 0}
        <div class="queue">
          <span>Failed</span>
          {#each failed as item (item.id)}
            <div class="queue-item">
              <p>{item.raw_text}</p>
              <div class="queue-actions">
                <button type="button" onclick={() => void TaskService.RetryCapture(item.id).then(refresh)}>Retry</button>
                <button type="button" onclick={() => void TaskService.DismissCapture(item.id).then(refresh)}>Dismiss</button>
                <button
                  type="button"
                  onclick={() => {
                    input = item.raw_text;
                    failedEditID = item.id;
                  }}
                >Edit</button>
              </div>
            </div>
          {/each}
        </div>
      {/if}
      {#if recent.length > 0}
        <div class="recent">
          <span>Recently Added</span>
          {#each recent as item (item.id)}
            <p>{item.title} · {localDay(item.created_at)}</p>
          {/each}
        </div>
      {/if}
      {#if runtimeMessage}
        <p class="runtime-pill">{runtimeMessage}</p>
      {/if}
    </div>
  </section>
  <section class={{ tasks: true, dimmed: menuOpen }} bind:this={tasksPane}>
    {#if menuOpen}
      <button type="button" class="tasks-dim" aria-label="Close menu" onclick={() => (menuOpen = false)}></button>
    {/if}
    <div class="tasks-head">
      <div class="toolbar">
        <span></span>
        <div class="daybar">
          <button type="button" class="icon" aria-label="Previous day" onclick={() => setDay(shiftDay(selected, -1))}>
            <ChevronLeftIcon />
          </button>
          <button type="button" class="day" onclick={() => (calendarOpen = !calendarOpen)}>{dayLabel(selected, today)}</button>
          <button type="button" class="icon" aria-label="Next day" onclick={() => setDay(shiftDay(selected, 1))}>
            <ChevronRightIcon />
          </button>
        </div>
        <div class="today-slot">
          {#if selected !== today}
            <button type="button" aria-label="Jump to today" onclick={() => setDay(today)}>Today</button>
          {/if}
        </div>
      </div>
      {#if calendarOpen}
        <div class="popover">
          <Calendar value={selected} onpick={setDay} />
        </div>
      {/if}
    </div>
    <div class="tasks-body">
    {#each states as state (state.id)}
      <section class="group">
        <button type="button" class="group-title" onclick={() => toggleCollapse(state.id)}>
          {collapsed.includes(state.id) ? "▸" : "▾"} {state.name}
        </button>
        {#if !collapsed.includes(state.id)}
          <ul>
            {#each visibleTopLevel() as parent (parent.id)}
              {#if stateOf(parent) === state.id && onDay(parent)}
                <li>
                  <span class="moves">
                    {#if canMoveUp(parent)}
                      <button class="icon" type="button" aria-label="Move up" onclick={() => void moveTask(parent, -1)}><ChevronUpIcon /></button>
                    {/if}
                    {#if canMoveDown(parent)}
                      <button class="icon" type="button" aria-label="Move down" onclick={() => void moveTask(parent, 1)}><ChevronDownIcon /></button>
                    {/if}
                  </span>
                  <span class="title">{parent.title}</span>
                  {#if timeRangeLabel(parent.starts_at.Valid ? parent.starts_at.String : "", parent.due_at.Valid ? parent.due_at.String : "")}
                    <span class="time">{timeRangeLabel(parent.starts_at.String, parent.due_at.Valid ? parent.due_at.String : "")}</span>
                  {/if}
                  <button class="icon" type="button" aria-label="Edit task" onclick={() => void openTask(parent)}><PencilIcon /></button>
                  <button class="icon" type="button" aria-label="Delete task" onclick={() => void requestDelete(parent)}><TrashIcon /></button>
                </li>
                {#each childrenOf(parent.id).filter((child) => stateOf(child) === state.id && onDay(child)) as child (child.id)}
                  <li class="child">
                    <span class="moves">
                      {#if canMoveUp(child)}
                        <button class="icon" type="button" aria-label="Move up" onclick={() => void moveTask(child, -1)}><ChevronUpIcon /></button>
                      {/if}
                      {#if canMoveDown(child)}
                        <button class="icon" type="button" aria-label="Move down" onclick={() => void moveTask(child, 1)}><ChevronDownIcon /></button>
                      {/if}
                    </span>
                    <span class="title">{child.title}</span>
                    {#if timeRangeLabel(child.starts_at.Valid ? child.starts_at.String : "", child.due_at.Valid ? child.due_at.String : "")}
                      <span class="time">{timeRangeLabel(child.starts_at.String, child.due_at.Valid ? child.due_at.String : "")}</span>
                    {/if}
                    <button class="icon" type="button" aria-label="Edit task" onclick={() => void openTask(child)}><PencilIcon /></button>
                    <button class="icon" type="button" aria-label="Delete task" onclick={() => void requestDelete(child)}><TrashIcon /></button>
                  </li>
                {/each}
              {:else if splitChildren(parent, state.id).length > 0}
                  <li class="ghost">
                    <span class="title">{parent.title}</span>
                    <button class="icon" type="button" aria-label="Edit task" onclick={() => void openTask(parent)}><PencilIcon /></button>
                    <button class="icon" type="button" aria-label="Delete task" onclick={() => void requestDelete(parent)}><TrashIcon /></button>
                  </li>
                  {#each splitChildren(parent, state.id) as child (child.id)}
                    <li class="child">
                      <span class="moves">
                        {#if canMoveUp(child)}
                          <button class="icon" type="button" aria-label="Move up" onclick={() => void moveTask(child, -1)}><ChevronUpIcon /></button>
                        {/if}
                        {#if canMoveDown(child)}
                          <button class="icon" type="button" aria-label="Move down" onclick={() => void moveTask(child, 1)}><ChevronDownIcon /></button>
                        {/if}
                      </span>
                      <span class="title">{child.title}</span>
                      {#if timeRangeLabel(child.starts_at.Valid ? child.starts_at.String : "", child.due_at.Valid ? child.due_at.String : "")}
                        <span class="time">{timeRangeLabel(child.starts_at.String, child.due_at.Valid ? child.due_at.String : "")}</span>
                      {/if}
                      <button class="icon" type="button" aria-label="Edit task" onclick={() => void openTask(child)}><PencilIcon /></button>
                      <button class="icon" type="button" aria-label="Delete task" onclick={() => void requestDelete(child)}><TrashIcon /></button>
                    </li>
                  {/each}
              {/if}
            {/each}
          </ul>
        {/if}
      </section>
    {/each}
    </div>
  </section>
  {#if panel !== "none"}
    <aside class="panel">
      {#if panel === "task"}
        <label>
          Name
          <input bind:value={draftTitle} maxlength="4000" />
        </label>
        <label>
          State
          <select bind:value={draftState}>
            {#each states.filter((state) => {
              const editing = tasks.find((task) => task.id === editingID);
              const parent = editing ? parentOf(editing) : undefined;
              if (!parent) return true;
              return states.findIndex((item) => item.id === state.id) >= states.findIndex((item) => item.id === stateOf(parent));
            }) as state (state.id)}
              <option value={state.id}>{state.name}</option>
            {/each}
          </select>
        </label>
        <div class="tags">
          <span>Tags</span>
          <div class="tag-list">
            {#each draftTags as tag (tag)}
              <button type="button" onclick={() => (draftTags = draftTags.filter((item) => item !== tag))}>{tag}</button>
            {/each}
          </div>
          <form
            onsubmit={(event) => {
              event.preventDefault();
              addDraftTag();
            }}
          >
            <input bind:value={draftTag} maxlength="80" />
            <button type="submit">Add tag</button>
          </form>
        </div>
        <div class="dates">
          <span>Date</span>
          {#if tasks.find((task) => task.id === editingID)?.parent_task_id.Valid}
            <p>{draftStart === draftEnd ? draftStart : `${draftStart} – ${draftEnd}`}</p>
          {:else}
            <button type="button" class="date-field" aria-label="Edit date" onclick={() => (editorCalendar = !editorCalendar)}>
              {draftStart === draftEnd ? draftStart : `${draftStart} – ${draftEnd}`}
            </button>
            {#if editorCalendar}
              <Calendar value={draftStart} rangeEnd={draftEnd === draftStart ? "" : draftEnd} onpick={pickEditorDay} />
            {/if}
          {/if}
        </div>
        {#if draftStart === draftEnd}
          <div class="times">
            <label>
              Start time
              <input
                type="time"
                aria-label="Start time"
                value={draftStartTime}
                disabled={tasks.find((task) => task.id === editingID)?.parent_task_id.Valid}
                oninput={(event) => changeStartTime((event.currentTarget as HTMLInputElement).value)}
              />
            </label>
            <label>
              End time
              <input
                type="time"
                aria-label="End time"
                bind:value={draftEndTime}
                disabled={tasks.find((task) => task.id === editingID)?.parent_task_id.Valid}
              />
            </label>
          </div>
        {/if}
        <label>
          Description
          <textarea bind:value={draftDescription} rows="6"></textarea>
        </label>
        <div class="actions">
          <button type="button" onclick={() => void saveTask()}>Save</button>
          <button type="button" onclick={() => void cancelEditor()}>Cancel</button>
        </div>
      {:else if panel === "calendar"}
        <div class="states-head">
          <div class="states-title">
            <button type="button" class="icon" aria-label="Close calendar" onclick={() => void closePanel()}>
              <XMarkIcon />
            </button>
            <span>Calendar</span>
          </div>
        </div>
        {#if !calendarSetup.supported}
          <p class="muted">Calendar setup is available on Mac.</p>
        {:else if calendarSetup.status === "denied" || calendarSetup.status === "restricted"}
          <p class="muted">Calendar access is off. Allow it in System Settings, then reopen this menu.</p>
        {:else if calendarSetup.status === "write_only"}
          <p class="muted">Task App can add events, but needs full Calendar access to list calendars.</p>
          <button type="button" onclick={() => void loadCalendar(true)}>Allow calendar access</button>
        {:else if calendarSetup.status !== "full"}
          <p class="muted">Allow Calendar access so Task App can use your calendars.</p>
          <button type="button" onclick={() => void loadCalendar(true)}>Allow calendar access</button>
        {:else}
          <label>
            Send events to
            <select
              value={calendarSetup.selected_id}
              onchange={(event) => void chooseCalendar((event.currentTarget as HTMLSelectElement).value)}
            >
              {#each calendarSetup.calendars as calendar (calendar.id)}
                <option value={calendar.id}>{calendar.source ? `${calendar.title} · ${calendar.source}` : calendar.title}</option>
              {/each}
            </select>
          </label>
        {/if}
      {:else}
        <div class="states-head">
          <div class="states-title">
            <button type="button" class="icon" aria-label="Close states" onclick={() => void closePanel()}>
              <XMarkIcon />
            </button>
            <span>States</span>
          </div>
          <button type="button" onclick={() => (addingState = true)}>Add</button>
        </div>
        <ul>
          {#each states as state, index (state.id)}
            {#if addingState && index === states.length - 1}
              <li>
                <input
                  bind:value={newState}
                  maxlength="80"
                  onkeydown={(event) => {
                    if (event.key === "Enter") {
                      event.preventDefault();
                      void createState();
                    }
                  }}
                  onblur={() => void createState()}
                />
              </li>
            {/if}
            <li
              class={{
                "state-row": true,
                locked: state.locked === 1,
                dragging: dragID === state.id,
                "drop-before": dropID === state.id && dropPlace === "before",
                "drop-after": dropID === state.id && dropPlace === "after",
              }}
              ondragover={(event) => hoverDrop(state.id, event)}
              ondrop={(event) => {
                event.preventDefault();
                void dropState();
              }}
              ondragend={resetDrag}
            >
              {#if state.locked !== 1}
                <span
                  class={{ handle: true, grabbing: dragID === state.id }}
                  draggable="true"
                  role="button"
                  tabindex="0"
                  aria-label="Drag to reorder"
                  ondragstart={(event) => {
                    dragID = state.id;
                    event.dataTransfer?.setData("text/plain", state.id);
                    if (event.dataTransfer) event.dataTransfer.effectAllowed = "move";
                  }}
                  ondragend={resetDrag}
                ><BarsIcon /></span>
              {/if}
              {#if renamingID === state.id}
                <input
                  bind:value={renameDraft}
                  maxlength="80"
                  onkeydown={(event) => {
                    if (event.key === "Enter") {
                      event.preventDefault();
                      void saveRename(state.id);
                    }
                    if (event.key === "Escape") renamingID = "";
                  }}
                  onblur={() => void saveRename(state.id)}
                />
              {:else}
                <button
                  class="title"
                  type="button"
                  ondblclick={() => {
                    if (state.locked === 1) return;
                    renamingID = state.id;
                    renameDraft = state.name;
                  }}
                >{state.name}</button>
              {/if}
              {#if state.locked !== 1}
                <button class="icon" type="button" aria-label="Delete state" onclick={() => void requestDeleteState(state)}>
                  <TrashIcon />
                </button>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </aside>
  {/if}
  <button
    type="button"
    class="icon menu-btn"
    aria-label="Menu"
    aria-expanded={menuOpen}
    onclick={() => (menuOpen = !menuOpen)}
  >
    <BarsIcon />
  </button>
  {#if menuOpen}
    <button type="button" class="menu-scrim" aria-label="Close menu" onclick={() => (menuOpen = false)}></button>
    <nav class="menu-sheet" aria-label="App menu">
      <div class="menu-head">
        <button type="button" class="icon" aria-label="Close menu" onclick={() => (menuOpen = false)}>
          <XMarkIcon />
        </button>
        <span>Menu</span>
      </div>
      <button type="button" class="menu-item" onclick={() => void openStates()}>Edit states</button>
      <button type="button" class="menu-item" onclick={() => void openCalendar()}>Calendar</button>
    </nav>
  {/if}
  {#if confirmID}
    <div class="scrim">
      <div class="confirm" role="dialog" aria-modal="true">
        <p>{confirmKind === "state" ? "Delete this state?" : confirmKind === "tree" ? "Delete this task and its subtasks?" : "Delete this task?"}</p>
        {#if confirmKind !== "tree" && confirmKind !== "state"}
          <label class="skip">
            <input type="checkbox" bind:checked={skipNext} />
            Don't ask again
          </label>
        {/if}
        <div class="actions">
          <button type="button" onclick={() => void confirmDelete()}>Delete</button>
          <button type="button" onclick={() => (confirmID = "")}>Cancel</button>
        </div>
      </div>
    </div>
  {/if}
</main>

<style>
  main {
    display: grid;
    grid-template-columns: 320px minmax(320px, 1fr);
    width: 100%;
    height: 100%;
    min-width: 760px;
    min-height: 480px;
    overflow: hidden;
    overscroll-behavior: none;
    position: relative;
    background: var(--bg);
  }
  main.locked {
    grid-template-columns: 320px var(--tasks-width);
    justify-content: start;
  }
  main.wide {
    grid-template-columns: 320px minmax(280px, 1fr) 320px;
    min-width: 760px;
  }
  main.wide.locked {
    grid-template-columns: 320px var(--tasks-width) 320px;
  }
  .compose,
  .tasks,
  .panel {
    min-width: 0;
    min-height: 0;
  }
  .compose {
    display: flex;
    flex-direction: column;
    padding: 2.6rem 1.15rem 1.15rem;
    overflow: hidden;
    overscroll-behavior: none;
    border-right: 1px solid var(--border);
  }
  .menu-btn {
    position: absolute;
    top: 0.85rem;
    left: 0.9rem;
    z-index: 4;
  }
  .menu-scrim {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 220px;
    width: 100px;
    z-index: 5;
    border: 0;
    padding: 0;
    background: transparent;
  }
  .tasks-dim {
    position: absolute;
    inset: 0;
    z-index: 4;
    width: 100%;
    height: 100%;
    padding: 0;
    border: 0;
    border-radius: 0;
    background: rgb(10 10 10 / 0.45);
    cursor: pointer;
  }
  .menu-sheet {
    position: absolute;
    top: 0;
    left: 0;
    z-index: 6;
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
    width: 220px;
    height: 100%;
    padding: 0.85rem 1rem 1rem;
    background: var(--surface);
    border-right: 1px solid var(--border);
  }
  .menu-head {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.4rem;
    font-size: var(--font-heading);
    font-weight: 600;
  }
  .menu-item {
    border: 0;
    background: transparent;
    color: var(--text);
    font-size: var(--font-title);
    font-weight: 700;
    text-align: left;
    padding: 0.2rem 0;
    cursor: pointer;
  }
  .muted {
    color: var(--muted);
  }
  .compose.overflow {
    overflow: auto;
    overscroll-behavior: contain;
  }
  .stack {
    display: flex;
    flex: 1;
    flex-direction: column;
    justify-content: center;
    gap: 0.9rem;
    min-height: 0;
  }
  .compose.overflow .stack {
    justify-content: flex-start;
  }
  .compose.overflow form {
    position: sticky;
    top: 0;
    background: var(--bg);
    padding-bottom: 0.4rem;
    z-index: 1;
  }
  form {
    display: flex;
    flex-direction: column;
    gap: 0.65rem;
  }
  textarea,
  input,
  select {
    width: 100%;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
  }
  textarea {
    min-height: 7.8rem;
    resize: none;
    overflow-y: auto;
    line-height: 1.4;
  }
  .compose textarea {
    overflow-y: hidden;
  }
  textarea:focus,
  input:focus,
  select:focus {
    outline: 1px solid var(--text);
    outline-offset: 1px;
  }
  button {
    align-self: flex-start;
    padding: 0.32rem 0.7rem;
    border: 1px solid rgb(245 245 245 / 0.18);
    border-radius: 6px;
    background: rgb(245 245 245 / 0.08);
    color: var(--text);
    font-size: var(--font-meta);
  }
  button:disabled {
    opacity: 0.4;
  }
  .tasks {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    padding: 0;
    background: var(--bg);
    position: relative;
  }
  .tasks-head {
    flex: none;
    padding: 1.1rem 1.2rem 0.55rem;
    background: var(--bg);
  }
  .tasks-body {
    flex: 1;
    min-height: 0;
    overflow: auto;
    overscroll-behavior: contain;
    padding: 0 1.2rem 1.1rem;
  }
  .panel {
    overflow: auto;
    overscroll-behavior: contain;
    padding: 1.1rem 1.2rem;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    border-left: 1px solid var(--border);
    background: var(--bg);
  }
  .toolbar,
  .actions,
  .tag-list,
  .daybar,
  .queue-actions,
  .moves {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .toolbar {
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    margin-bottom: 0;
  }
  .daybar {
    justify-content: center;
    align-items: center;
    gap: 0.85rem;
  }
  .daybar button {
    align-self: center;
  }
  .daybar .icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
  .today-slot {
    display: flex;
    justify-content: flex-end;
  }
  .states-head,
  .states-title {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .states-head {
    justify-content: space-between;
    margin-bottom: 0.6rem;
  }
  .states-title span {
    font-size: var(--font-heading);
    font-weight: 600;
  }
  .state-row.dragging {
    opacity: 0.45;
  }
  .state-row.drop-before {
    box-shadow: inset 0 2px 0 var(--text);
  }
  .state-row.drop-after {
    box-shadow: inset 0 -2px 0 var(--text);
  }
  .day {
    min-width: 7.5rem;
    border: 0;
    background: transparent;
    font-size: var(--font-body);
    text-align: center;
  }
  .date-field {
    width: 100%;
    align-self: stretch;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: var(--text);
    font-size: var(--font-body);
    text-align: left;
  }
  .popover {
    margin-bottom: 0.8rem;
  }
  .group {
    margin-bottom: 0.7rem;
  }
  .group-title {
    width: 100%;
    text-align: left;
    border: 0;
    background: transparent;
    padding: 0.35rem 0;
    color: var(--text);
    font-size: var(--font-heading);
    font-weight: 600;
  }
  ul {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: 0.6rem;
    padding: 0.7rem 0;
    border-bottom: 1px solid var(--border);
  }
  li.child,
  li.ghost {
    padding-left: 1rem;
  }
  li.ghost .title {
    color: var(--muted);
  }
  .title {
    flex: 1;
    padding: 0;
    border: 0;
    background: transparent;
    text-align: left;
    font-size: var(--font-title);
  }
  .time {
    color: var(--muted);
    font-size: var(--font-meta);
    white-space: nowrap;
  }
  .icon,
  .handle {
    display: inline-flex;
    padding: 0.2rem;
    border: 0;
    background: transparent;
  }
  .handle {
    cursor: grab;
    color: var(--muted);
  }
  .handle:active,
  .handle.grabbing {
    cursor: grabbing;
  }
  .queue,
  .recent,
  .dates,
  .times {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
    color: var(--muted);
    font-size: var(--font-meta);
  }
  .times {
    gap: 0.7rem;
  }
  .times input {
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: var(--text);
    font-size: var(--font-body);
  }
  .queue > span,
  .recent > span {
    color: var(--text);
    font-size: var(--font-heading);
    font-weight: 600;
  }
  .queue-item p,
  .recent p,
  .dates p {
    margin: 0;
    color: var(--text);
  }
  label,
  .tags {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
    color: var(--muted);
    font-size: var(--font-meta);
  }
  .scrim {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgb(10 10 10 / 0.35);
  }
  .confirm {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    width: min(280px, calc(100% - 2rem));
    padding: 0.9rem 1rem;
    border: 1px solid var(--border);
    border-radius: 10px;
    background: var(--surface);
  }
  .confirm p {
    margin: 0;
  }
  .skip {
    flex-direction: row;
    align-items: center;
    gap: 0.4rem;
    margin: 0;
  }
  .skip input {
    width: auto;
  }
  .error {
    margin: 0;
    color: var(--muted);
    font-size: var(--font-meta);
  }
  .runtime-pill {
    margin: auto 0 0;
    color: var(--muted);
    font-size: var(--font-small);
  }
</style>
