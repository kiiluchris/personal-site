<script lang="ts">
  // The footer reward for scrolling all the way down.
  let { truths }: { truths: string[] } = $props();
  let i = $state(0);
</script>

<div class="truths">
  <div class="truths__text">
    <span class="muted">You made it to the bottom. Here's something true about distributed systems:</span>
    {#key i}<span class="truths__line" aria-live="polite">{truths[i]}</span>{/key}
  </div>
  <button type="button" class="pill lift truths__btn" onclick={() => (i = (i + 1) % truths.length)}>Another one</button>
</div>

<style>
  .truths {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 0.9rem;
  }
  .truths__text {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    max-width: 33rem;
  }
  .truths__line {
    font-weight: 500;
    animation: swap-in 0.25s ease;
  }
  .truths__btn {
    background: var(--chip);
  }
  @keyframes swap-in {
    from { opacity: 0.2; transform: translateY(4px); }
  }
</style>
