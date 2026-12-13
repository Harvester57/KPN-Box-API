<script lang="ts">
  /** Brightness presets for a light, 0..255; -1 means unknown. */
  let {
    value,
    busy = false,
    label,
    onpick,
  }: {
    value: number
    busy?: boolean
    label: string
    onpick: (brightness: number, name: string) => void
  } = $props()

  const presets = [
    { name: 'Off', value: 0 },
    { name: 'Low', value: 25 },
    { name: 'Medium', value: 128 },
    { name: 'Full', value: 255 },
  ]
</script>

<div class="picker" role="group" aria-label={label} aria-busy={busy}>
  {#each presets as p (p.value)}
    <button class:on={value === p.value} disabled={busy || value === p.value} onclick={() => onpick(p.value, p.name)}>
      {p.name}
    </button>
  {/each}
</div>

<style>
  .picker {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 4px;
    padding: 3px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }
  button {
    height: 28px;
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--text-2);
    font-size: 12px;
    font-weight: 550;
    cursor: pointer;
  }
  button:hover:not(:disabled) {
    background: var(--surface-3);
    color: var(--text);
  }
  button.on {
    background: var(--accent-soft);
    color: var(--text);
  }
  button:disabled:not(.on) {
    opacity: 0.5;
    cursor: default;
  }
</style>
