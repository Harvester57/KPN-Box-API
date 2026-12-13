<script lang="ts">
  import type { Snippet } from 'svelte'
  import CopyButton from './CopyButton.svelte'

  let {
    label,
    value = '',
    mono = false,
    copyable = false,
    stacked = false,
    children,
  }: {
    label: string
    value?: string
    mono?: boolean
    copyable?: boolean
    /** Label above the value, for long values such as IPv6 addresses. */
    stacked?: boolean
    children?: Snippet
  } = $props()
</script>

<div class="kv" class:stacked>
  <dt>{label}</dt>
  <dd class:mono>
    {#if children}
      {@render children()}
    {:else if value}
      <span class="val selectable" title={value}>{value}</span>
      {#if copyable}<CopyButton text={value} label="Copy {label}" />{/if}
    {:else}
      <span class="none">-</span>
    {/if}
  </dd>
</div>

<style>
  .kv {
    display: grid;
    grid-template-columns: 104px minmax(0, 1fr);
    align-items: center;
    gap: 12px;
    min-height: 34px;
    padding: 5px 0;
    border-top: 1px solid var(--border);
  }
  .kv:first-child {
    border-top: 0;
  }
  .kv.stacked {
    grid-template-columns: minmax(0, 1fr);
    gap: 1px;
    padding: 7px 0;
  }
  dt {
    color: var(--text-3);
    font-size: 12.5px;
  }
  .stacked dt {
    font-size: 11.5px;
  }
  dd {
    margin: 0;
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    color: var(--text);
    font-size: 13px;
  }
  dd.mono {
    font-family: var(--font-mono);
    font-size: 12.5px;
    font-variant-numeric: tabular-nums;
  }
  .val {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .none {
    color: var(--text-3);
  }
</style>
