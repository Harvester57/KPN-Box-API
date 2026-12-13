<script lang="ts">
  import type { Component } from 'svelte'
  import Lock from '@lucide/svelte/icons/lock'
  import Skeleton from './Skeleton.svelte'

  let {
    icon: Icon,
    label,
    value = '',
    unit = '',
    hint = '',
    locked = false,
    loading = false,
    meter,
    tone = 'default',
    onunlock,
  }: {
    icon: Component<any>
    label: string
    value?: string
    unit?: string
    hint?: string
    locked?: boolean
    loading?: boolean
    /** 0..100 draws a thin usage bar under the value. */
    meter?: number
    tone?: 'default' | 'ok' | 'warn' | 'bad'
    onunlock?: () => void
  } = $props()

  const meterTone = $derived(meter == null ? '' : meter >= 90 ? 'bad' : meter >= 75 ? 'warn' : 'ok')
</script>

<div class="tile {tone}" class:locked>
  <div class="top">
    <span class="icon"><Icon size={15} strokeWidth={2} /></span>
    <span class="label">{label}</span>
  </div>
  {#if locked}
    <div class="value muted">--</div>
    <div class="hint">
      {#if onunlock}
        <button class="unlock" onclick={onunlock}><Lock size={11} strokeWidth={2.4} /> Sign in to see this</button>
      {:else}
        <Lock size={11} strokeWidth={2.4} /> Needs sign-in
      {/if}
    </div>
  {:else if loading}
    <div class="value"><Skeleton w="90px" h="24px" /></div>
    <div class="hint"><Skeleton w="120px" h="11px" /></div>
  {:else}
    <div class="value">
      <span class="mono">{value || '-'}</span>{#if unit}<span class="unit">{unit}</span>{/if}
    </div>
    {#if meter != null}
      <div class="meter"><span class={meterTone} style:width="{Math.min(100, Math.max(0, meter))}%"></span></div>
    {/if}
    <div class="hint">{hint}</div>
  {/if}
</div>

<style>
  .tile {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: var(--shadow-card);
    padding: 15px 17px 14px;
    min-width: 0;
  }
  .top {
    display: flex;
    align-items: center;
    gap: 9px;
  }
  .icon {
    width: 26px;
    height: 26px;
    border-radius: 8px;
    display: grid;
    place-items: center;
    background: var(--surface-2);
    color: var(--text-2);
  }
  .tile.ok .icon {
    background: var(--ok-soft);
    color: var(--ok);
  }
  .tile.warn .icon {
    background: var(--warn-soft);
    color: var(--warn);
  }
  .tile.bad .icon {
    background: var(--bad-soft);
    color: var(--bad);
  }
  .label {
    font-size: 12.5px;
    color: var(--text-2);
    font-weight: 500;
  }
  .value {
    margin-top: 12px;
    font-size: 24px;
    font-weight: 600;
    letter-spacing: -0.02em;
    line-height: 1.1;
    white-space: nowrap;
    min-height: 26px;
  }
  .value .mono {
    letter-spacing: -0.03em;
  }
  .value.muted {
    color: var(--text-3);
  }
  .unit {
    margin-left: 4px;
    font-size: 13px;
    font-weight: 500;
    color: var(--text-3);
  }
  .meter {
    margin-top: 9px;
    height: 4px;
    border-radius: 4px;
    background: var(--surface-3);
    overflow: hidden;
  }
  .meter span {
    display: block;
    height: 100%;
    border-radius: 4px;
    background: var(--ok);
    transition: width 0.6s var(--ease);
  }
  .meter span.warn {
    background: var(--warn);
  }
  .meter span.bad {
    background: var(--bad);
  }
  .hint {
    margin-top: 6px;
    min-height: 17px;
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    color: var(--text-3);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .locked .icon {
    opacity: 0.6;
  }
  .unlock {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--accent);
    font-size: 12px;
    font-weight: 550;
    cursor: pointer;
  }
  .unlock:hover {
    text-decoration: underline;
  }
</style>
