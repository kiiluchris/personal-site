<script lang="ts">
  // Server-rendered list that becomes filterable once the island loads.
  type Item = { href: string; title: string; status: string; stack: string; blurb: string; series?: string };
  let { items }: { items: Item[] } = $props();

  const FILTERS = [
    { id: 'all', label: 'everything' },
    { id: 'playable', label: 'playable' },
    { id: 'half-built', label: 'half-built' },
    { id: 'learning-out-loud', label: 'learning out loud' },
  ];
  const CTA: Record<string, string> = { playable: 'Play', 'half-built': 'Build log', 'learning-out-loud': 'Follow along' };

  let filter = $state('all');
  const shown = $derived(items.filter((x) => filter === 'all' || x.status === filter));
</script>

{#if items.length > 1}
<div role="group" aria-label="Filter experiments" class="filters">
  {#each FILTERS as f (f.id)}
    <button type="button" class="pill" class:on={filter === f.id} aria-pressed={filter === f.id} onclick={() => (filter = f.id)}>
      {f.label}
    </button>
  {/each}
</div>
<p class="count muted" aria-live="polite">Showing {shown.length} {shown.length === 1 ? 'experiment' : 'experiments'}.</p>
{/if}

<ul class="grid">
  {#each shown as it (it.href)}
    <li>
      <a class="card lift" href={it.href}>
        <span class="card__meta"><span class="status status--{it.status}">{it.status.replaceAll('-', ' ')}</span><span class="muted">{it.stack}</span></span>
        <span class="card__title">{it.title}</span>
        {#if it.series}<span class="card__series">{it.series}</span>{/if}
        <span class="muted card__blurb">{it.blurb}</span>
        <span class="card__cta">{CTA[it.status]} →</span>
      </a>
    </li>
  {/each}
</ul>
{#if shown.length === 0}<p class="muted">Nothing in this drawer yet. Give it time.</p>{/if}

<style>
  .filters { display: flex; flex-wrap: wrap; gap: 0.6rem; }
  .on { background: var(--ink); color: var(--bg); }
  .count { margin: 1rem 0 0.75rem; font-size: 0.875rem; }
  .grid {
    margin: 0 0 3.5rem;
    padding: 0;
    list-style: none;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr));
    gap: 1rem;
  }
  .grid li { display: flex; }
  .card {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 1.25rem;
    border: 1.5px solid var(--ink);
    border-radius: 14px;
    background: var(--surface);
    color: var(--ink);
    text-decoration: none;
  }
  .card__meta { display: flex; justify-content: space-between; gap: 0.5rem; font-size: 0.8125rem; }
  .status { font-weight: 600; color: var(--muted); }
  .status--playable { color: var(--green); }
  .status--half-built { color: var(--amber); }
  .card__title { font-family: 'Bricolage Grotesque Variable', system-ui, sans-serif; font-weight: 700; font-size: 1.25rem; }
  .card__series { font-size: 0.875rem; font-weight: 500; }
  .card__blurb { font-size: 0.95rem; flex-grow: 1; }
  .card__cta { color: var(--link); font-weight: 500; font-size: 0.95rem; }
</style>
