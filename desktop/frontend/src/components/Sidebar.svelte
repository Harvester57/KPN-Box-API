<script lang="ts">
  import LayoutDashboard from '@lucide/svelte/icons/layout-dashboard'
  import MonitorSmartphone from '@lucide/svelte/icons/monitor-smartphone'
  import Wifi from '@lucide/svelte/icons/wifi'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import Settings from '@lucide/svelte/icons/settings'
  import Lock from '@lucide/svelte/icons/lock'
  import Sun from '@lucide/svelte/icons/sun'
  import Moon from '@lucide/svelte/icons/moon'
  import Router from '@lucide/svelte/icons/router'
  import KeyRound from '@lucide/svelte/icons/key-round'
  import { data, navigate, openSignIn, signedIn, toggleTheme, ui, type Route } from '../lib/state.svelte'

  type Item = { route: Route; label: string; icon: typeof Wifi; auth?: boolean; soon?: boolean }

  const sections: { title: string; items: Item[] }[] = [
    { title: 'Overview', items: [{ route: 'dashboard', label: 'Dashboard', icon: LayoutDashboard }] },
    {
      title: 'Network',
      items: [
        { route: 'devices', label: 'Devices', icon: MonitorSmartphone, auth: true },
        { route: 'wifi', label: 'Wi-Fi & mesh', icon: Wifi, auth: true },
      ],
    },
    { title: 'Protection', items: [{ route: 'security', label: 'Security', icon: ShieldCheck, auth: true }] },
  ]

  const host = $derived((data.info?.host ?? '').replace(/^https?:\/\//, ''))
  const reachable = $derived(data.tier1?.reachable ?? null)
  const authed = $derived(signedIn())
  const sessionOpen = $derived(!!data.auth?.sessionOpen)
  const rejected = $derived(data.auth?.state === 'rejected')
</script>

<aside class="sidebar">
  <div class="brand">
    <div class="mark"><Router size={18} strokeWidth={2.2} /></div>
    <div class="brand-text">
      <span class="name">KPN Box</span>
      <span class="sub">Desktop</span>
    </div>
  </div>

  <nav>
    {#each sections as section (section.title)}
      <div class="section">
        <div class="section-title">{section.title}</div>
        {#each section.items as item (item.route)}
          {@const Icon = item.icon}
          <button
            class="item"
            class:active={ui.route === item.route}
            aria-current={ui.route === item.route ? 'page' : undefined}
            onclick={() => navigate(item.route)}
          >
            <Icon size={17} strokeWidth={1.9} />
            <span class="label">{item.label}</span>
            {#if item.auth && !authed}<Lock size={12} class="lock" strokeWidth={2.2} />{/if}
            {#if item.soon}<span class="soon">soon</span>{/if}
          </button>
        {/each}
      </div>
    {/each}
  </nav>

  <div class="spacer"></div>

  <button class="item" class:active={ui.route === 'settings'} onclick={() => navigate('settings')}>
    <Settings size={17} strokeWidth={1.9} />
    <span class="label">Settings</span>
  </button>

  <div class="account">
    {#if authed}
      <span class="sdot" class:open={sessionOpen}></span>
      <div class="acc-text">
        <span class="acc-main">Admin signed in</span>
        <span class="acc-sub">{sessionOpen ? 'Session open' : 'Session closed while idle'}</span>
      </div>
    {:else}
      <button class="signin" class:warn={rejected} onclick={openSignIn}>
        <KeyRound size={14} strokeWidth={2.2} />
        {rejected ? 'Password rejected: sign in' : 'Sign in as admin'}
      </button>
    {/if}
  </div>

  <div class="footer">
    <div class="conn">
      <span class="dot" class:ok={reachable === true} class:bad={reachable === false}></span>
      <div class="conn-text">
        <span class="mono host">{host || '...'}</span>
        <span class="poll">Polling every 10 s</span>
      </div>
    </div>
    <button class="theme" onclick={toggleTheme} title="Switch theme" aria-label="Switch theme">
      {#if ui.theme === 'dark'}<Sun size={15} />{:else}<Moon size={15} />{/if}
    </button>
  </div>
</aside>

<style>
  .sidebar {
    width: var(--sidebar-w);
    flex: none;
    display: flex;
    flex-direction: column;
    padding: 18px 14px 14px;
    background: var(--sidebar);
    border-right: 1px solid var(--border);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 2px 8px 20px;
  }
  .mark {
    width: 34px;
    height: 34px;
    border-radius: 10px;
    display: grid;
    place-items: center;
    color: var(--accent-ink);
    background: linear-gradient(140deg, var(--accent-strong), var(--accent) 55%, #1aa7a0);
    box-shadow: 0 6px 18px -6px var(--accent), 0 1px 0 rgba(255, 255, 255, 0.35) inset;
  }
  .brand-text {
    display: flex;
    flex-direction: column;
    line-height: 1.1;
  }
  .name {
    font-weight: 650;
    font-size: 15px;
    letter-spacing: -0.01em;
  }
  .sub {
    font-size: 12px;
    color: var(--text-3);
  }

  .section {
    margin-bottom: 14px;
  }
  .section-title {
    font-size: 10.5px;
    font-weight: 600;
    letter-spacing: 0.09em;
    text-transform: uppercase;
    color: var(--text-3);
    padding: 0 10px 6px;
  }

  .item {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 11px;
    padding: 8px 10px;
    margin-bottom: 2px;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-2);
    font-size: 13.5px;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
    transition: background 0.15s var(--ease), color 0.15s var(--ease);
  }
  .item:hover {
    background: var(--surface);
    color: var(--text);
  }
  .item.active {
    background: var(--accent-soft);
    color: var(--text);
  }
  .item.active :global(svg:first-child) {
    color: var(--accent);
  }
  .label {
    flex: 1;
  }
  .item :global(.lock) {
    color: var(--text-3);
  }

  .spacer {
    flex: 1;
  }
  .soon {
    font-size: 10px;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-3);
    padding: 1px 6px;
    border-radius: 5px;
    border: 1px solid var(--border);
  }
  .account {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 8px;
    padding: 10px;
    border-radius: var(--radius-sm);
    background: var(--surface);
    border: 1px solid var(--border);
    min-height: 50px;
  }
  .sdot {
    width: 8px;
    height: 8px;
    flex: none;
    border-radius: 50%;
    background: var(--text-3);
  }
  .sdot.open {
    background: var(--accent);
    box-shadow: 0 0 0 3px var(--accent-soft);
  }
  .acc-text {
    display: flex;
    flex-direction: column;
    line-height: 1.25;
  }
  .acc-main {
    font-size: 12.5px;
    font-weight: 550;
  }
  .acc-sub {
    font-size: 11px;
    color: var(--text-3);
  }
  .signin {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    height: 30px;
    border: 0;
    border-radius: 8px;
    background: var(--accent);
    color: var(--accent-ink);
    font-size: 12.5px;
    font-weight: 600;
    cursor: pointer;
  }
  .signin:hover {
    background: var(--accent-strong);
  }
  .signin.warn {
    background: var(--warn);
    color: #1d1300;
  }

  .footer {
    margin-top: 10px;
    padding: 12px 10px 4px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .conn {
    flex: 1;
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }
  .conn-text {
    display: flex;
    flex-direction: column;
    line-height: 1.25;
    min-width: 0;
  }
  .host {
    font-size: 12px;
    color: var(--text-2);
  }
  .poll {
    font-size: 11px;
    color: var(--text-3);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--text-3);
    flex: none;
  }
  .dot.ok {
    background: var(--ok);
    box-shadow: 0 0 0 3px var(--ok-soft);
  }
  .dot.bad {
    background: var(--bad);
    box-shadow: 0 0 0 3px var(--bad-soft);
  }
  .theme {
    width: 30px;
    height: 30px;
    display: grid;
    place-items: center;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text-2);
    cursor: pointer;
    transition: color 0.15s, border-color 0.15s;
  }
  .theme:hover {
    color: var(--text);
    border-color: var(--border-strong);
  }
</style>
