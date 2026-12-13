<script lang="ts">
  let {
    checked,
    busy = false,
    disabled = false,
    label,
    onchange,
  }: {
    checked: boolean
    busy?: boolean
    disabled?: boolean
    /** Accessible name, e.g. "Main Wi-Fi". */
    label: string
    onchange: (next: boolean) => void
  } = $props()
</script>

<button
  type="button"
  role="switch"
  class="switch"
  class:on={checked}
  class:busy
  aria-checked={checked}
  aria-label={label}
  aria-busy={busy}
  disabled={disabled || busy}
  onclick={() => onchange(!checked)}
>
  <span class="knob">{#if busy}<span class="spin"></span>{/if}</span>
</button>

<style>
  .switch {
    position: relative;
    width: 40px;
    height: 23px;
    flex: none;
    padding: 0;
    border: 0;
    border-radius: 999px;
    background: var(--surface-3);
    box-shadow: inset 0 0 0 1px var(--border-strong);
    cursor: pointer;
    transition: background 0.18s var(--ease);
  }
  .switch.on {
    background: var(--accent);
    box-shadow: none;
  }
  .switch:disabled {
    cursor: default;
    opacity: 0.6;
  }
  .switch.busy {
    opacity: 1;
  }
  .switch:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .knob {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 17px;
    height: 17px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
    display: grid;
    place-items: center;
    transition: transform 0.18s var(--ease);
  }
  .on .knob {
    transform: translateX(17px);
  }
  .spin {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    border: 2px solid var(--surface-3);
    border-top-color: var(--accent-strong);
    animation: spin 0.8s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
