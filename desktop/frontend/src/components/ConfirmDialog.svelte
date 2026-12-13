<script lang="ts">
  import { fade, scale } from 'svelte/transition'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'
  import { answer, changes } from '../lib/changes.svelte'

  let dialog: HTMLDivElement | undefined = $state()
  let cancelBtn: HTMLButtonElement | undefined = $state()
  let typed = $state('')

  const p = $derived(changes.pending)
  const ready = $derived(!p?.typeToConfirm || typed.trim() === p.typeToConfirm)

  // Focus Cancel (never the confirm button), so a held or repeated Enter
  // from the control that opened the dialog cannot confirm it.
  $effect(() => {
    if (changes.pending) {
      typed = ''
      queueMicrotask(() => cancelBtn?.focus())
    }
  })

  function onkeydown(e: KeyboardEvent) {
    if (!changes.pending) return
    if (e.key === 'Escape') {
      e.preventDefault()
      answer(false)
    } else if (e.key === 'Tab' && dialog) {
      // Keep focus inside the dialog.
      const items = [...dialog.querySelectorAll<HTMLElement>('button:not(:disabled), input')]
      if (!items.length) return
      const first = items[0]
      const last = items[items.length - 1]
      const at = document.activeElement
      if (e.shiftKey && (at === first || !dialog.contains(at))) {
        e.preventDefault()
        last.focus()
      } else if (!e.shiftKey && (at === last || !dialog.contains(at))) {
        e.preventDefault()
        first.focus()
      }
    }
  }
</script>

<svelte:window {onkeydown} />

{#if p}
  <div class="backdrop" transition:fade={{ duration: 120 }} onclick={() => answer(false)} role="presentation"></div>
  <div
    class="dialog"
    role="alertdialog"
    aria-modal="true"
    aria-labelledby="confirm-title"
    bind:this={dialog}
    transition:scale={{ start: 0.96, duration: 160 }}
  >
    {#if p.danger}<div class="badge"><TriangleAlert size={18} /></div>{/if}
    <h2 id="confirm-title">{p.title}</h2>
    {#each p.body as line, i (i)}<p>{line}</p>{/each}
    {#if p.typeToConfirm}
      <label class="typed">
        <span>Type <strong class="mono">{p.typeToConfirm}</strong> to confirm</span>
        <input
          class="mono"
          bind:value={typed}
          autocomplete="off"
          spellcheck="false"
          onkeydown={(e) => e.key === 'Enter' && ready && answer(true)}
        />
      </label>
    {/if}
    <div class="actions">
      <button class="btn ghost" bind:this={cancelBtn} onclick={() => answer(false)}>Cancel</button>
      <button class="btn" class:danger={p.danger} disabled={!ready} onclick={() => answer(true)}>{p.confirmLabel}</button>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 50;
    background: rgba(3, 6, 10, 0.55);
    backdrop-filter: blur(3px);
  }
  .dialog {
    position: fixed;
    z-index: 51;
    top: 50%;
    left: 50%;
    width: 470px;
    max-width: calc(100vw - 40px);
    transform: translate(-50%, -50%);
    padding: 24px 26px 18px;
    border-radius: var(--radius-lg);
    background: var(--surface);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
  }
  .badge {
    width: 38px;
    height: 38px;
    border-radius: 11px;
    display: grid;
    place-items: center;
    background: var(--warn-soft);
    color: var(--warn);
    margin-bottom: 12px;
  }
  h2 {
    margin: 0 0 10px;
    font-size: 17px;
    font-weight: 650;
    letter-spacing: -0.015em;
  }
  p {
    margin: 0 0 8px;
    color: var(--text-2);
    font-size: 13px;
    line-height: 1.5;
  }
  .mono {
    font-family: var(--font-mono);
  }
  .typed {
    display: grid;
    gap: 7px;
    margin-top: 14px;
    font-size: 12.5px;
    color: var(--text-2);
  }
  .typed strong {
    color: var(--text);
  }
  .typed input {
    height: 36px;
    padding: 0 12px;
    border-radius: 10px;
    border: 1px solid var(--border-strong);
    background: var(--surface-2);
    color: var(--text);
    font-size: 14px;
    letter-spacing: 0.08em;
    outline: none;
  }
  .typed input:focus {
    border-color: var(--warn);
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 18px;
  }
  .btn {
    height: 34px;
    padding: 0 15px;
    border-radius: 10px;
    border: 0;
    background: var(--accent);
    color: var(--accent-ink);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }
  .btn:hover:not(:disabled) {
    background: var(--accent-strong);
  }
  .btn:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .btn.danger {
    background: var(--warn);
    color: #1d1300;
  }
  .btn.danger:hover:not(:disabled) {
    background: var(--warn);
    filter: brightness(1.08);
  }
  .btn.ghost {
    background: transparent;
    border: 1px solid var(--border-strong);
    color: var(--text-2);
  }
  .btn.ghost:hover {
    background: var(--surface-2);
    color: var(--text);
  }
</style>
