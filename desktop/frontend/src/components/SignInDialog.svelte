<script lang="ts">
  import { fade, scale } from 'svelte/transition'
  import KeyRound from '@lucide/svelte/icons/key-round'
  import Eye from '@lucide/svelte/icons/eye'
  import EyeOff from '@lucide/svelte/icons/eye-off'
  import X from '@lucide/svelte/icons/x'
  import LoaderCircle from '@lucide/svelte/icons/loader-circle'
  import { data, signIn, ui } from '../lib/state.svelte'

  let password = $state('')
  let remember = $state(true)
  let reveal = $state(false)
  let busy = $state(false)
  let error = $state('')
  let input: HTMLInputElement | undefined = $state()

  $effect(() => {
    if (ui.signInOpen) {
      error = data.auth?.state === 'rejected' ? data.auth.message : ''
      queueMicrotask(() => input?.focus())
    } else {
      password = ''
      reveal = false
    }
  })

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    if (!password || busy) return
    busy = true
    error = ''
    try {
      const a = await signIn(password, remember)
      if (a.state !== 'signedIn') {
        error = a.message || 'Sign-in failed.'
        password = ''
        input?.focus()
      }
    } finally {
      busy = false
    }
  }

  function close() {
    if (!busy) ui.signInOpen = false
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') close()
  }
</script>

<svelte:window {onkeydown} />

{#if ui.signInOpen}
  <div class="backdrop" transition:fade={{ duration: 140 }} onclick={close} role="presentation"></div>
  <div class="dialog" role="dialog" aria-modal="true" aria-labelledby="signin-title" transition:scale={{ start: 0.96, duration: 180 }}>
    <button class="close" onclick={close} aria-label="Close" disabled={busy}><X size={16} /></button>
    <div class="badge"><KeyRound size={20} strokeWidth={2} /></div>
    <h2 id="signin-title">Sign in to your KPN Box</h2>
    <p class="lead">
      Use the <strong>admin</strong> password, the same one the box's own web interface asks for.
      It unlocks throughput, memory, devices and DHCP.
    </p>

    <form onsubmit={submit}>
      <label class="field">
        <span>Password</span>
        <div class="input-wrap" class:invalid={!!error}>
          <input
            bind:this={input}
            bind:value={password}
            type={reveal ? 'text' : 'password'}
            autocomplete="current-password"
            spellcheck="false"
            disabled={busy}
            aria-invalid={!!error}
          />
          <button type="button" class="reveal" onclick={() => (reveal = !reveal)} aria-label={reveal ? 'Hide password' : 'Show password'}>
            {#if reveal}<EyeOff size={15} />{:else}<Eye size={15} />{/if}
          </button>
        </div>
      </label>

      {#if error}<div class="error" role="alert">{error}</div>{/if}

      <label class="check">
        <input type="checkbox" bind:checked={remember} disabled={busy} />
        <span>Remember on this PC <em>(saved in Windows Credential Manager)</em></span>
      </label>

      <div class="actions">
        <button type="button" class="btn ghost" onclick={close} disabled={busy}>Cancel</button>
        <button type="submit" class="btn primary" disabled={!password || busy}>
          {#if busy}<LoaderCircle size={15} class="spin" /> Checking{:else}Sign in{/if}
        </button>
      </div>
    </form>
    <div class="note">
      A wrong password is never retried automatically: each failed attempt counts against the box's login limit.
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 40;
    background: rgba(3, 6, 10, 0.55);
    backdrop-filter: blur(3px);
  }
  .dialog {
    position: fixed;
    z-index: 41;
    top: 50%;
    left: 50%;
    width: 440px;
    max-width: calc(100vw - 40px);
    transform: translate(-50%, -50%);
    padding: 28px 28px 20px;
    border-radius: var(--radius-lg);
    background: var(--surface);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
  }
  .close {
    position: absolute;
    top: 14px;
    right: 14px;
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border: 0;
    border-radius: 7px;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
  }
  .close:hover {
    background: var(--surface-2);
    color: var(--text);
  }
  .badge {
    width: 44px;
    height: 44px;
    border-radius: 12px;
    display: grid;
    place-items: center;
    background: var(--accent-soft);
    color: var(--accent);
  }
  h2 {
    margin: 16px 0 6px;
    font-size: 19px;
    font-weight: 650;
    letter-spacing: -0.02em;
  }
  .lead {
    margin: 0 0 20px;
    color: var(--text-2);
    font-size: 13px;
  }
  .lead strong {
    color: var(--text);
    font-weight: 600;
  }
  .field span {
    display: block;
    font-size: 12px;
    font-weight: 550;
    color: var(--text-2);
    margin-bottom: 6px;
  }
  .input-wrap {
    display: flex;
    align-items: center;
    height: 40px;
    border-radius: 10px;
    border: 1px solid var(--border-strong);
    background: var(--surface-2);
    transition: border-color 0.15s, box-shadow 0.15s;
  }
  .input-wrap:focus-within {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--accent-soft);
  }
  .input-wrap.invalid {
    border-color: var(--bad);
  }
  input[type='password'],
  input[type='text'] {
    flex: 1;
    min-width: 0;
    height: 100%;
    padding: 0 12px;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    font-family: var(--font-mono);
    font-size: 13.5px;
    user-select: text;
  }
  .reveal {
    width: 36px;
    height: 100%;
    display: grid;
    place-items: center;
    border: 0;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
  }
  .reveal:hover {
    color: var(--text);
  }
  .error {
    margin-top: 10px;
    padding: 8px 11px;
    border-radius: 8px;
    background: var(--bad-soft);
    color: var(--bad);
    font-size: 12.5px;
  }
  .check {
    display: flex;
    align-items: center;
    gap: 9px;
    margin-top: 16px;
    font-size: 13px;
    color: var(--text-2);
    cursor: pointer;
  }
  .check input {
    width: 15px;
    height: 15px;
    accent-color: var(--accent);
  }
  .check em {
    font-style: normal;
    color: var(--text-3);
  }
  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 22px;
  }
  .btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 36px;
    padding: 0 16px;
    border-radius: 10px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    border: 1px solid transparent;
  }
  .btn:disabled {
    opacity: 0.55;
    cursor: default;
  }
  .btn.ghost {
    background: transparent;
    border-color: var(--border-strong);
    color: var(--text-2);
  }
  .btn.ghost:hover:not(:disabled) {
    background: var(--surface-2);
    color: var(--text);
  }
  .btn.primary {
    background: var(--accent);
    color: var(--accent-ink);
  }
  .btn.primary:hover:not(:disabled) {
    background: var(--accent-strong);
  }
  .btn :global(.spin) {
    animation: spin 0.8s linear infinite;
  }
  .note {
    margin-top: 18px;
    padding-top: 14px;
    border-top: 1px solid var(--border);
    font-size: 11.5px;
    color: var(--text-3);
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
