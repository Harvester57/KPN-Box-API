<script lang="ts">
  /** RSSI in dBm; 0 means unknown. */
  let { dbm }: { dbm: number } = $props()

  const level = $derived(dbm === 0 ? 0 : dbm >= -55 ? 4 : dbm >= -65 ? 3 : dbm >= -75 ? 2 : 1)
  const tone = $derived(level >= 3 ? 'ok' : level === 2 ? 'warn' : 'bad')
  const label = $derived(
    ['Unknown', 'Weak', 'Fair', 'Good', 'Excellent'][level] + (dbm ? ` (${dbm} dBm)` : ''),
  )
</script>

<span class="bars {tone}" title={label} aria-label={label}>
  {#each [1, 2, 3, 4] as i (i)}
    <i class:on={i <= level} style:height="{3 + i * 3}px"></i>
  {/each}
</span>

<style>
  .bars {
    display: inline-flex;
    align-items: flex-end;
    gap: 2px;
    height: 15px;
  }
  i {
    width: 4px;
    border-radius: 1.5px;
    background: var(--surface-3);
  }
  .ok i.on {
    background: var(--ok);
  }
  .warn i.on {
    background: var(--warn);
  }
  .bad i.on {
    background: var(--bad);
  }
</style>
