<script lang="ts">
  // "I'm a [backend engineer ↻]": each click swaps the description.
  let { roles }: { roles: string[] } = $props();
  let i = $state(0);
</script>

<button type="button" class="swap" onclick={() => (i = (i + 1) % roles.length)}>
  {#key i}<span class="swap__text" aria-live="polite">{roles[i]}</span>{/key}
  <span aria-hidden="true" class="swap__icon">↻</span>
</button>

<style>
  .swap {
    font: inherit;
    color: var(--ink);
    padding: 0 0.4rem;
    border: 0;
    border-bottom: 2px dashed var(--link);
    border-radius: 4px;
    background: var(--surface);
    cursor: pointer;
  }
  .swap__icon {
    color: var(--link);
  }
  .swap__text {
    display: inline-block;
    animation: swap-in 0.25s ease;
  }
  @keyframes swap-in {
    from {
      opacity: 0.2;
      transform: translateY(4px);
    }
  }
</style>
