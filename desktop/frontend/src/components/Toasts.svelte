<script lang="ts">
  import { fly } from 'svelte/transition'
  import CircleCheck from '@lucide/svelte/icons/circle-check'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'
  import X from '@lucide/svelte/icons/x'
  import { changes, dismiss } from '../lib/changes.svelte'
</script>

<div class="toasts" aria-live="polite">
  {#each changes.toasts as t (t.id)}
    <div class="toast" class:bad={!t.ok} transition:fly={{ x: 24, duration: 200 }}>
      <span class="icon">{#if t.ok}<CircleCheck size={16} />{:else}<TriangleAlert size={16} />{/if}</span>
      <div class="text">
        <strong>{t.title}</strong>
        <span>{t.message}</span>
      </div>
      <button onclick={() => dismiss(t.id)} aria-label="Dismiss"><X size={14} /></button>
    </div>
  {/each}
</div>

<style>
  .toasts {
    position: fixed;
    right: 22px;
    bottom: 22px;
    z-index: 60;
    display: grid;
    gap: 10px;
    width: 360px;
  }
  .toast {
    display: flex;
    gap: 11px;
    align-items: flex-start;
    padding: 12px 12px 12px 14px;
    border-radius: 12px;
    background: var(--surface-3);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
  }
  .icon {
    color: var(--ok);
    margin-top: 1px;
  }
  .bad .icon {
    color: var(--warn);
  }
  .text {
    flex: 1;
    display: grid;
    gap: 2px;
    font-size: 12.5px;
    color: var(--text-2);
  }
  .text strong {
    color: var(--text);
    font-size: 13px;
  }
  button {
    border: 0;
    background: none;
    color: var(--text-3);
    cursor: pointer;
    padding: 2px;
  }
  button:hover {
    color: var(--text);
  }
</style>
