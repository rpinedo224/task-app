<script lang="ts">
  import { onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import { TaskService } from "../bindings/task-app/internal/service";

  let input = $state("");
  let error = $state("");
  let busy = $state(false);
  let field: HTMLTextAreaElement | undefined = $state();

  function focusField() {
    field?.focus();
    field?.select();
  }

  async function hide() {
    input = "";
    error = "";
    await Window.Hide();
  }

  async function capture() {
    const text = input.trim();
    if (!text || busy) return;
    busy = true;
    try {
      await TaskService.Capture(text);
      await hide();
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  async function goToApp() {
    await TaskService.ShowMain();
    await Window.Hide();
  }

  onMount(() => {
    document.documentElement.classList.add("capture");
    void Window.SetBackgroundColour(10, 10, 10, 255);
    focusField();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        void hide();
      }
    };
    const onShow = () => {
      focusField();
    };
    window.addEventListener("keydown", onKey);
    window.addEventListener("focus", onShow);
    const offFocus = Events.On("common:WindowFocus", onShow);
    const offShow = Events.On("common:WindowShow", onShow);
    return () => {
      document.documentElement.classList.remove("capture");
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("focus", onShow);
      offFocus();
      offShow();
    };
  });
</script>

<main>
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
      rows="2"
      onkeydown={(event) => {
        if (event.key === "Enter" && !event.shiftKey) {
          event.preventDefault();
          void capture();
        }
      }}
    ></textarea>
    <div class="actions">
      <button type="submit" disabled={busy || input.trim() === ""}>Capture</button>
      <button type="button" onclick={() => void goToApp()}>Go to app</button>
    </div>
  </form>
  {#if error}
    <p>{error}</p>
  {/if}
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    height: 100%;
    padding: 2.6rem 1.15rem 1.15rem;
    background: var(--bg);
  }
  form {
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
  }
  textarea {
    width: 100%;
    min-height: 3.4rem;
    padding: 0.55rem 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
    resize: none;
    line-height: 1.4;
  }
  textarea:focus {
    outline: 1px solid var(--text);
    outline-offset: 1px;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 0.45rem;
  }
  button {
    padding: 0.32rem 0.7rem;
    border: 1px solid rgb(245 245 245 / 0.18);
    border-radius: 6px;
    background: rgb(245 245 245 / 0.08);
    color: var(--text);
    font-size: var(--font-meta);
    white-space: nowrap;
  }
  button:disabled {
    opacity: 0.4;
  }
  p {
    margin: 0.35rem 0 0;
    color: var(--muted);
    font-size: var(--font-meta);
  }
</style>
