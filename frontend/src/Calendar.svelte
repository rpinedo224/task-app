<script lang="ts">
  import { monthCells, weekStart } from "./day";
  import ChevronLeftIcon from "./ChevronLeftIcon.svelte";
  import ChevronRightIcon from "./ChevronRightIcon.svelte";

  let {
    value,
    rangeEnd = "",
    onpick,
  }: {
    value: string;
    rangeEnd?: string;
    onpick: (day: string) => void;
  } = $props();

  const startOn = weekStart();
  let cursor = $state("");
  const year = $derived(Number((cursor || value).slice(0, 4)));
  const month = $derived(Number((cursor || value).slice(5, 7)) - 1);
  const cells = $derived(monthCells(year, month, startOn));
  const labels = $derived(
    Array.from({ length: 7 }, (_, index) =>
      new Date(2026, 5, startOn + index).toLocaleDateString(undefined, { weekday: "narrow" }),
    ),
  );

  function shiftMonth(delta: number) {
    const next = new Date(year, month + delta, 1);
    cursor = `${next.getFullYear()}-${String(next.getMonth() + 1).padStart(2, "0")}-01`;
  }
</script>

<div class="calendar">
  <div class="head">
    <button type="button" class="icon" aria-label="Previous month" onclick={() => shiftMonth(-1)}>
      <ChevronLeftIcon />
    </button>
    <span>{new Date(year, month, 1).toLocaleDateString(undefined, { month: "long", year: "numeric" })}</span>
    <button type="button" class="icon" aria-label="Next month" onclick={() => shiftMonth(1)}>
      <ChevronRightIcon />
    </button>
  </div>
  <div class="week">
    {#each labels as label, index (index)}
      <span>{label}</span>
    {/each}
  </div>
  <div class="grid">
    {#each cells as cell, index (index)}
      {#if cell}
        <button
          type="button"
          class={{ picked: cell === value || cell === rangeEnd, span: rangeEnd !== "" && cell > value && cell < rangeEnd }}
          onclick={() => onpick(cell)}
        >{Number(cell.slice(8))}</button>
      {:else}
        <span></span>
      {/if}
    {/each}
  </div>
</div>

<style>
  .calendar {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    padding: 0.7rem;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
  }
  .head,
  .week,
  .grid {
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: 0.15rem;
    align-items: center;
  }
  .head {
    grid-template-columns: auto 1fr auto;
  }
  .head span {
    text-align: center;
    font-size: var(--font-meta);
  }
  .week span,
  .grid span,
  .grid button {
    text-align: center;
    font-size: var(--font-small);
  }
  .grid button {
    padding: 0.28rem 0;
    border: 0;
    background: transparent;
  }
  .grid button.picked {
    background: rgb(245 245 245 / 0.16);
    border-radius: 4px;
  }
  .grid button.span {
    background: rgb(245 245 245 / 0.08);
  }
  .icon {
    display: inline-flex;
    padding: 0.2rem;
    border: 0;
    background: transparent;
  }
</style>
