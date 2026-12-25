<script lang="ts">
  /*
   * Retry playground.
   * Live mode talks to the Go service in /lab/retry (see API.md there).
   * If no lab URL is set, or the lab doesn't answer, it falls back to an in-browser
   * simulation of the same rules, so the page always works.
   */
  import { onMount } from 'svelte';

  let { labUrl = '' }: { labUrl?: string } = $props();

  type Entry = { tag: string; text: string; tone: 'muted' | 'ink' | 'good' | 'warn' | 'bad' };
  const MAX_ATTEMPTS = 4;

  let mode = $state<'checking' | 'live' | 'sim'>('checking');
  let napping = $state(false);
  let loss = $state(40);
  let useKey = $state(false);
  let busy = $state(false);
  let payments = $state(0);
  let sent = $state(0);
  let charges = $state(0);
  let log = $state<Entry[]>([]);
  let sessionId = '';
  const simSeen = new Set<string>();

  const base = $derived(labUrl.replace(/\/$/, '') + '/retry/v1');
  const lossText = $derived(
    loss === 0
      ? 'Perfect network. Enjoy it, it never lasts.'
      : loss < 40
        ? 'A bit flaky. Like a long tunnel on a phone call.'
        : loss < 70
          ? 'Properly flaky. Like conference Wi-Fi.'
          : 'Chaos. Like everything on a Friday deploy.'
  );
  const extra = $derived(charges - payments);
  const verdict = $derived(
    payments === 0
      ? 'Try it with the key off first. Then on.'
      : extra > 0
        ? `The customer was overcharged ${extra} ${extra === 1 ? 'time' : 'times'}${useKey ? ' before the key went on. Start over for a clean run.' : '. Turn the key on and try again.'}`
        : charges < payments
          ? `${payments - charges} ${payments - charges === 1 ? 'payment' : 'payments'} never reached the server. Retries help, up to a point.`
          : 'Every payment charged exactly once. Lovely.'
  );

  onMount(async () => {
    if (!labUrl) {
      mode = 'sim';
      return;
    }
    try {
      sessionId = await newSession();
      mode = 'live';
    } catch {
      mode = 'sim';
      napping = true;
    }
  });

  async function newSession(): Promise<string> {
    const res = await fetch(`${base}/sessions`, { method: 'POST', signal: AbortSignal.timeout(8000) });
    if (!res.ok) throw new Error(`session: ${res.status}`);
    return (await res.json()).session_id;
  }

  type Outcome = 'charged' | 'replayed' | 'request_lost' | 'reply_lost';

  // One attempt against the real lab.
  async function attemptLive(key: string | null): Promise<Outcome> {
    const headers: Record<string, string> = { 'Content-Type': 'application/json' };
    if (key) headers['Idempotency-Key'] = key;
    const res = await fetch(`${base}/sessions/${sessionId}/payments`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ amount: 1000, chaos: loss / 100 }),
      signal: AbortSignal.timeout(8000),
    });
    if (res.status === 503) return 'request_lost';
    if (res.status === 504) return 'reply_lost';
    if (res.status === 429) throw new Error('rate_limited');
    if (!res.ok) throw new Error(`payment: ${res.status}`);
    const body = await res.json();
    return body.replayed ? 'replayed' : 'charged';
  }

  // The same rules, simulated. Half the losses drop the request, half drop the reply.
  function attemptSim(key: string | null): Outcome {
    const p = loss / 200;
    if (Math.random() < p) return 'request_lost';
    let outcome: Outcome = 'charged';
    if (key && simSeen.has(key)) outcome = 'replayed';
    else {
      if (key) simSeen.add(key);
      charges++;
    }
    if (Math.random() < p) return 'reply_lost';
    return outcome;
  }

  async function pay() {
    if (busy) return;
    busy = true;
    const n = payments + 1;
    const key = useKey ? `pay-${crypto.randomUUID()}` : null;
    const entries: Entry[] = [];
    let done = false;

    try {
      for (let a = 1; a <= MAX_ATTEMPTS && !done; a++) {
        const tag = `#${n}.${a}`;
        sent++;
        const out = mode === 'live' ? await attemptLive(key) : attemptSim(key);
        if (out === 'request_lost') {
          entries.push({ tag, text: 'request lost on the way. retrying…', tone: 'muted' });
        } else if (out === 'reply_lost') {
          entries.push({ tag, text: 'server did the work, but the reply got lost. retrying…', tone: 'warn' });
        } else if (out === 'replayed') {
          entries.push({ tag, text: 'server: seen this key before. replaying the first answer.', tone: 'good' });
          done = true;
        } else {
          entries.push({ tag, text: '200 OK. charged KES 1,000. everyone relaxes.', tone: 'good' });
          done = true;
        }
      }
      if (!done) entries.push({ tag: `#${n}`, text: `gave up after ${MAX_ATTEMPTS} tries. it happens.`, tone: 'bad' });

      if (mode === 'live') {
        const res = await fetch(`${base}/sessions/${sessionId}`, { signal: AbortSignal.timeout(8000) });
        if (res.ok) charges = (await res.json()).charges;
      }
    } catch (err) {
      if ((err as Error).message === 'rate_limited') {
        entries.push({ tag: `#${n}`, text: 'slow down, speed racer. the lab needs a breather.', tone: 'warn' });
      } else {
        entries.push({ tag: `#${n}`, text: 'the lab stopped answering. switching to the in-browser version.', tone: 'warn' });
        mode = 'sim';
        napping = true;
      }
    }

    payments = n;
    log = [...entries.reverse(), ...log].slice(0, 60);
    busy = false;
  }

  async function reset() {
    payments = 0;
    sent = 0;
    charges = 0;
    log = [];
    simSeen.clear();
    if (mode === 'live') {
      try {
        sessionId = await newSession();
      } catch {
        mode = 'sim';
        napping = true;
      }
    }
  }
</script>

<div class="pg">
  <section class="panel controls" aria-label="Controls">
    <p class="mode muted">
      {#if mode === 'checking'}Waking the lab…
      {:else if mode === 'live'}<span class="dot dot--live" aria-hidden="true"></span>Talking to a real Go server.
      {:else if napping}<span class="dot" aria-hidden="true"></span>The lab is napping, so this runs in your browser. Same rules, fewer servers.
      {:else}<span class="dot" aria-hidden="true"></span>Running in your browser.{/if}
    </p>

    <div class="field">
      <label for="loss"><span>How flaky is the network?</span><span class="mono">{loss}%</span></label>
      <input id="loss" type="range" min="0" max="80" step="10" bind:value={loss} aria-valuetext={`${loss}%. ${lossText}`} />
      <span class="muted small">{lossText}</span>
    </div>

    <label class="check">
      <input type="checkbox" bind:checked={useKey} />
      <span>
        <span class="strong">Send an idempotency key</span>
        <span class="muted small">The server remembers each key and replays the first answer instead of charging again.</span>
      </span>
    </label>

    <div class="buttons">
      <button type="button" class="pill pill--solid lift" onclick={pay} disabled={busy || mode === 'checking'}>
        {busy ? 'Paying…' : 'Pay KES 1,000'}
      </button>
      <button type="button" class="pill" onclick={reset} disabled={busy}>Start over</button>
    </div>

    <dl class="stats">
      <div><dt>payments</dt><dd class="mono">{payments}</dd></div>
      <div><dt>requests</dt><dd class="mono">{sent}</dd></div>
      <div class:over={extra > 0}><dt>charges</dt><dd class="mono">{charges}</dd></div>
    </dl>
    <p class="verdict" aria-live="polite">{verdict}</p>
  </section>

  <section class="panel log" aria-labelledby="log-h">
    <h2 id="log-h" class="log__h mono">what happened, newest first</h2>
    <div class="log__scroll">
      {#if log.length === 0}
        <p class="muted log__empty">Nothing yet. Press Pay. It's pretend money, so be brave.</p>
      {:else}
        <ol>
          {#each log as e, i (log.length - i)}
            <li><span class="muted">{e.tag}</span><span class="tone--{e.tone}">{e.text}</span></li>
          {/each}
        </ol>
      {/if}
    </div>
  </section>
</div>

<style>
  .pg { display: flex; flex-wrap: wrap; gap: 1.5rem; align-items: flex-start; }
  .panel { border: 1.5px solid var(--ink); border-radius: 16px; background: var(--surface); }
  .controls { flex: 1 1 20rem; min-width: 0; display: flex; flex-direction: column; gap: 1.25rem; padding: 1.5rem; }
  .log { flex: 2 1 28rem; min-width: 0; overflow: hidden; }
  .mode { margin: 0; font-size: 0.875rem; display: flex; gap: 0.5rem; align-items: baseline; }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--muted); flex: 0 0 auto; }
  .dot--live { background: var(--green); }
  .field { display: flex; flex-direction: column; gap: 0.4rem; }
  .field label { display: flex; justify-content: space-between; font-weight: 500; }
  input[type='range'] { width: 100%; accent-color: var(--link); }
  .check { display: flex; gap: 0.75rem; align-items: flex-start; cursor: pointer; }
  .check input { width: 20px; height: 20px; margin-top: 0.2rem; accent-color: var(--link); }
  .check > span { display: flex; flex-direction: column; }
  .strong { font-weight: 500; }
  .small { font-size: 0.875rem; }
  .mono { font-family: 'JetBrains Mono Variable', ui-monospace, monospace; }
  .buttons { display: flex; flex-wrap: wrap; gap: 0.6rem; }
  button:disabled { opacity: 0.6; cursor: progress; }
  .stats { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 0.6rem; margin: 0; }
  .stats div { padding: 0.75rem; border-radius: 12px; background: var(--bg); border: 1.5px solid var(--line); display: flex; flex-direction: column-reverse; }
  .stats div.over { border-color: var(--note); }
  .stats dt { font-size: 0.8125rem; color: var(--muted); }
  .stats dd { margin: 0; font-size: 1.5rem; font-weight: 600; }
  .verdict { margin: 0; font-weight: 500; }
  .log__h { margin: 0; padding: 0.9rem 1.25rem; border-bottom: 1px solid var(--line); font-size: 0.875rem; font-weight: 600; color: var(--muted); letter-spacing: 0; }
  .log__scroll { max-height: 28rem; overflow-y: auto; }
  .log__empty { margin: 0; padding: 1.25rem; }
  ol { margin: 0; padding: 0; list-style: none; }
  li { display: flex; gap: 0.9rem; padding: 0.6rem 1.25rem; border-bottom: 1px solid var(--line); font-family: 'JetBrains Mono Variable', ui-monospace, monospace; font-size: 0.875rem; }
  li > span:first-child { flex: 0 0 auto; }
  .tone--muted { color: var(--muted); }
  .tone--ink { color: var(--ink); }
  .tone--good { color: var(--green); }
  .tone--warn { color: var(--amber); }
  .tone--bad { color: var(--note); }
</style>
