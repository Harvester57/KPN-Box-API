<script lang="ts">
  import { fly } from 'svelte/transition'
  import Card from '../components/Card.svelte'
  import KV from '../components/KV.svelte'
  import { data, openSignIn, signOut, signedIn, toggleTheme, ui } from '../lib/state.svelte'
  import { applyChange, changes } from '../lib/changes.svelte'
  import { RebootBox } from '../../wailsjs/go/main/App'

  const auth = $derived(data.auth)
  const authed = $derived(signedIn())
  let confirmForget = $state(false)

  function reboot() {
    applyChange(
      'reboot',
      {
        title: 'Restart the KPN Box?',
        body: [
          'Internet, Wi-Fi, TV and phone stop until the box is back, which usually takes a few minutes.',
          'Only the box restarts. The SuperWifi stays on but has no internet until the box is back.',
        ],
        confirmLabel: 'Restart now',
        danger: true,
        typeToConfirm: 'REBOOT',
      },
      () => RebootBox('REBOOT'),
      'Restarting',
    )
  }

  async function forget() {
    if (!confirmForget) {
      confirmForget = true
      setTimeout(() => (confirmForget = false), 4000)
      return
    }
    confirmForget = false
    await signOut(true)
  }
</script>

<div class="wrap" in:fly={{ y: 8, duration: 260 }}>
  <Card eyebrow="Account" title="Admin access">
    <dl>
      <KV label="Status">
        {#if authed}<span class="ok">Signed in</span>
        {:else if auth?.state === 'rejected'}<span class="bad">Password rejected</span>
        {:else}<span class="muted">Signed out</span>{/if}
      </KV>
      <KV label="Account" value={auth?.account} mono />
      <KV
        label="Password"
        value={auth?.remembered ? 'Saved in Windows Credential Manager' : authed ? 'Kept in memory until you quit' : 'Not stored'}
      />
      <KV label="Session">
        {#if auth?.sessionOpen}<span class="ok">Open</span>{:else}<span class="muted">Closed</span>{/if}
        <span class="muted">/ {auth?.logins ?? 0} logins this run{#if auth?.recoveries}, {auth.recoveries} recovered{/if}</span>
        {#if auth?.unreleased}<span class="bad"> / {auth.unreleased} logout(s) not confirmed by the box</span>{/if}
      </KV>
    </dl>
    <p class="explain">
      While the window is visible and you are signed in, the app keeps one admin session open and reuses it
      for every poll. It logs out after 45 s without polling, as soon as the window is hidden or minimized, and
      when you quit.
    </p>
    <div class="row">
      {#if authed}
        <button class="btn" onclick={() => signOut(false)}>Sign out</button>
      {:else}
        <button class="btn primary" onclick={openSignIn}>Sign in</button>
      {/if}
      {#if auth?.remembered}
        <button class="btn danger" onclick={forget}>
          {confirmForget ? 'Click again to delete the saved password' : 'Forget saved password'}
        </button>
      {/if}
    </div>
  </Card>
  <Card eyebrow="Connection" title="KPN Box">
    <dl>
      <KV label="Address" value={data.info?.host} mono copyable />
      <KV label="Status poll" value="Every 10 s, no login" />
      <KV label="Live poll" value="Every 5 s while signed in and visible" />
      <KV label="Devices poll" value="Every 30 s while signed in and visible" />
    </dl>
  </Card>
  {#if authed}
    <Card eyebrow="Maintenance" title="Restart the box">
      <div class="row between">
        <span class="muted">Restarts the gateway only. You will be asked to type REBOOT.</span>
        <button class="btn danger" disabled={changes.busy['reboot']} onclick={reboot}>Restart box</button>
      </div>
    </Card>
  {/if}
  <Card eyebrow="Appearance" title="Theme">
    <div class="row between">
      <span class="muted">{ui.theme === 'dark' ? 'Dark' : 'Light'} theme</span>
      <button class="btn" onclick={toggleTheme}>Switch to {ui.theme === 'dark' ? 'light' : 'dark'}</button>
    </div>
  </Card>
  <Card eyebrow="About" title="KPN Box Desktop">
    <dl>
      <KV label="Version" value={data.info?.version} mono />
      <KV label="Box override" value="Set KPNBOX_HOST to use another address" />
    </dl>
  </Card>
</div>

<style>
  .wrap {
    display: grid;
    gap: 16px;
    max-width: 760px;
    padding: 0 32px 32px;
  }
  dl {
    margin: 0;
  }
  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 14px;
  }
  .row.between {
    justify-content: space-between;
    margin-top: 0;
  }
  .explain {
    margin: 12px 0 0;
    font-size: 12.5px;
    color: var(--text-3);
  }
  .ok {
    color: var(--ok);
    font-weight: 550;
  }
  .bad {
    color: var(--bad);
    font-weight: 550;
  }
  .muted {
    color: var(--text-3);
  }
  .btn {
    height: 32px;
    padding: 0 13px;
    border-radius: 9px;
    border: 1px solid var(--border-strong);
    background: var(--surface-2);
    font-size: 13px;
    font-weight: 550;
    cursor: pointer;
  }
  .btn:hover {
    background: var(--surface-3);
  }
  .btn.primary {
    background: var(--accent);
    border-color: transparent;
    color: var(--accent-ink);
  }
  .btn.danger {
    color: var(--bad);
  }
</style>
