<script lang="ts">
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import { ago } from '../lib/format'
  import { data, refresh, ui } from '../lib/state.svelte'

  let { title, subtitle = '' }: { title: string; subtitle?: string } = $props()

  const t1 = $derived(data.tier1)
  const status = $derived(
    !t1 ? 'loading' : !t1.reachable ? 'unreachable' : t1.wan.connected ? 'online' : 'offline',
  )
  const statusLabel = $derived(
    {
      loading: 'Connecting',
      unreachable: 'Box unreachable',
      online: 'Internet online',
      offline: 'Internet down',
    }[status],
  )
  const updated = $derived(t1 ? ago(t1.updatedAt, ui.now) : '')
</script>

<header>
  <div class="titles">
    <h1>{title}</h1>
    <p>
      {#if subtitle}{subtitle}{/if}
      {#if subtitle && updated}<span class="sep">/</span>{/if}
      {#if updated}Updated {updated}{/if}
    </p>
  </div>

  <div class="actions">
    <div class="pill {status}" role="status">
      <span class="pdot"></span>
      {statusLabel}
    </div>
    <button
      class="icon-btn"
      class:spinning={ui.refreshing}
      onclick={refresh}
      title="Refresh now"
      aria-label="Refresh now"
    >
      <RefreshCw size={16} strokeWidth={2} />
    </button>
  </div>
</header>

<style>
  header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 16px;
    padding: 26px 32px 18px;
  }
  h1 {
    margin: 0;
    font-size: 24px;
    font-weight: 650;
    letter-spacing: -0.025em;
  }
  p {
    margin: 4px 0 0;
    color: var(--text-3);
    font-size: 13px;
    min-height: 19px;
  }
  .sep {
    margin: 0 7px;
    opacity: 0.6;
  }
  .actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    padding: 0 13px 0 11px;
    border-radius: 999px;
    font-size: 12.5px;
    font-weight: 550;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-2);
  }
  .pdot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--text-3);
  }
  .pill.online {
    color: var(--ok);
    background: var(--ok-soft);
    border-color: transparent;
  }
  .pill.online .pdot {
    background: var(--ok);
    animation: pulse 2.4s var(--ease) infinite;
  }
  .pill.offline,
  .pill.unreachable {
    color: var(--bad);
    background: var(--bad-soft);
    border-color: transparent;
  }
  .pill.offline .pdot,
  .pill.unreachable .pdot {
    background: var(--bad);
  }
  .pill.loading .pdot {
    animation: blink 1s ease-in-out infinite;
  }
  .icon-btn {
    width: 32px;
    height: 32px;
    display: grid;
    place-items: center;
    border-radius: 9px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-2);
    cursor: pointer;
    transition: color 0.15s, border-color 0.15s, background 0.15s;
  }
  .icon-btn:hover {
    color: var(--text);
    border-color: var(--border-strong);
    background: var(--surface-hover);
  }
  .icon-btn.spinning :global(svg) {
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  @keyframes pulse {
    0% {
      box-shadow: 0 0 0 0 color-mix(in srgb, var(--ok) 55%, transparent);
    }
    70% {
      box-shadow: 0 0 0 7px transparent;
    }
    100% {
      box-shadow: 0 0 0 0 transparent;
    }
  }
  @keyframes blink {
    50% {
      opacity: 0.3;
    }
  }
</style>
