<script lang="ts">
  // A tennis ball that bounces once per click, and a quiet line that answers.
  let { notes }: { notes: string[] } = $props();
  let hits = $state(0);
  const note = $derived(hits === 0 ? '' : notes[Math.min(hits, notes.length) - 1]);
</script>

<button type="button" class="ball-btn" aria-label="Bounce the tennis ball" onclick={() => hits++}>
  {#key hits}<span class="ball" class:bounce={hits > 0} aria-hidden="true"></span>{/key}
</button>
<span class="ball-note" aria-live="polite">{note}</span>

<style>
  .ball-btn {
    width: 44px;
    height: 44px;
    padding: 0;
    border: 0;
    background: transparent;
    cursor: pointer;
    align-self: center;
  }
  .ball {
    display: block;
    width: 34px;
    height: 34px;
    margin: 5px;
    border-radius: 50%;
    background: #d4ec4a;
    border: 2px solid #1c1b19;
    box-shadow: inset 6px -4px 0 -3px #f7f5f0;
  }
  .bounce {
    animation: bounce 0.9s cubic-bezier(0.3, 1.6, 0.5, 1);
  }
  @keyframes bounce {
    30% { transform: translateY(-34px); }
    55% { transform: translateY(0); }
    72% { transform: translateY(-10px); }
  }
  .ball-note {
    display: block;
    flex-basis: 100%;
    min-height: 1.4em;
    font-family: 'Inter Variable', system-ui, sans-serif;
    font-size: 0.875rem;
    font-weight: 400;
    letter-spacing: 0;
    color: var(--muted);
  }
</style>
