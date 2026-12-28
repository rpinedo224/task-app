<script lang="ts">
  import { onMount } from "svelte";
  import { Window } from "@wailsio/runtime";
  import { TaskService } from "../bindings/task-app/internal/service";
  import CheckIcon from "./CheckIcon.svelte";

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

  onMount(() => {
    field?.focus();
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.preventDefault();
        void hide();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });
</script>

<main>
  <CheckIcon size={20} />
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
      placeholder="Quick capture"
      autocomplete="off"
    />
    <button type="submit" disabled={busy}>Add</button>
  </form>
  {#if error}
    <p>{error}</p>
  {/if}
</main>

<style>
  main {
    display: flex;
    align-items: center;
    gap: 0.65rem;
    padding: 1rem;
  }
  form {
    display: flex;
    flex: 1;
    gap: 0.5rem;
  }
  input {
    flex: 1;
    padding: 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    color: inherit;
  }
  input:focus {
    outline: 1px solid var(--text);
    outline-offset: 1px;
  }
  button {
    padding: 0.7rem 0.9rem;
    border: 0;
    border-radius: 8px;
    background: var(--text);
    color: var(--inverse);
  }
  button:disabled {
    opacity: 0.5;
  }
  p {
    color: var(--text);
  }
</style>
