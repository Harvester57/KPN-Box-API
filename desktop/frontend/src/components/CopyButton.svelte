<script lang="ts">
  import Copy from '@lucide/svelte/icons/copy'
  import Check from '@lucide/svelte/icons/check'
  import { copy } from '../lib/state.svelte'

  let { text, label = 'Copy' }: { text: string; label?: string } = $props()
  let done = $state(false)

  async function onclick(e: MouseEvent) {
    e.stopPropagation()
    if (!text) return
    done = await copy(text)
    setTimeout(() => (done = false), 1300)
  }
</script>

<button class="copy" class:done {onclick} title={label} aria-label={label} disabled={!text}>
  {#if done}<Check size={13} strokeWidth={2.4} />{:else}<Copy size={13} strokeWidth={2} />{/if}
</button>

<style>
  .copy {
    width: 24px;
    height: 24px;
    flex: none;
    display: inline-grid;
    place-items: center;
    border-radius: 6px;
    border: 0;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
    opacity: 0.75;
    transition: opacity 0.15s, color 0.15s, background 0.15s;
  }
  .copy:hover {
    opacity: 1;
    color: var(--text);
    background: var(--surface-2);
  }
  .copy.done {
    opacity: 1;
    color: var(--ok);
  }
  .copy:disabled {
    visibility: hidden;
  }
</style>
