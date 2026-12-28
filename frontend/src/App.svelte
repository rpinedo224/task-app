<script lang="ts">
  import { onMount } from "svelte";
  import CaptureView from "./CaptureView.svelte";
  import MainView from "./MainView.svelte";

  let hash = $state(window.location.hash);

  onMount(() => {
    const onHash = () => {
      hash = window.location.hash;
    };
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  });

  const capture = $derived(hash === "#/capture" || hash.startsWith("#/capture"));
</script>

{#if capture}
  <CaptureView />
{:else}
  <MainView />
{/if}
