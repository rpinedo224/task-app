<script lang="ts">
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { TaskService } from "../bindings/task-app/internal/service";

  let input = $state("");
  let error = $state("");
  let busy = $state(false);
  let field: HTMLInputElement | undefined = $state();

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
    field?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        void hide();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => {
      document.documentElement.classList.remove("capture");
      window.removeEventListener("keydown", onKey);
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
    <input
      bind:this={field}
      bind:value={input}
      maxlength="4000"
      autocomplete="off"
    />
    <button type="submit" disabled={busy || input.trim() === ""}>Capture</button>
    <button type="button" onclick={() => void goToApp()}>Go to app</button>
  </form>
  {#if error}
    <p>{error}</p>
  {/if}
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    justify-content: center;
    height: 100%;
    padding: 0.7rem 0.8rem;
  }
  form {
    display: flex;
    align-items: center;
    gap: 0.45rem;
  }
  input {
    flex: 1;
    min-width: 0;
    padding: 0.45rem 0.6rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
    font-size: var(--font-body);
  }
  input:focus {
    outline: 1px solid var(--text);
    outline-offset: 1px;
  }
  button {
    padding: 0.4rem 0.65rem;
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
