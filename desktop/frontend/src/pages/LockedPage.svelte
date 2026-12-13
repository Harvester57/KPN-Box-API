<script lang="ts">
  import type { Component } from 'svelte'
  import { fly } from 'svelte/transition'
  import Lock from '@lucide/svelte/icons/lock'
  import Clock from '@lucide/svelte/icons/clock'
  import { openSignIn } from '../lib/state.svelte'

  let {
    icon: Icon,
    title,
    description,
    features,
    mode = 'signin',
  }: {
    icon: Component<any>
    title: string
    description: string
    features: string[]
    /** signin: available after signing in. soon: not built yet. */
    mode?: 'signin' | 'soon'
  } = $props()
</script>

<div class="wrap" in:fly={{ y: 8, duration: 260 }}>
  <div class="panel">
    <div class="badge">
      <Icon size={22} strokeWidth={1.9} />
      <span class="lock">
        {#if mode === 'signin'}<Lock size={11} strokeWidth={2.6} />{:else}<Clock size={11} strokeWidth={2.6} />{/if}
      </span>
    </div>
    <h2>{title}</h2>
    <p>{description}</p>
    <ul>
      {#each features as f (f)}<li>{f}</li>{/each}
    </ul>
    <div class="foot">
      {#if mode === 'signin'}
        <span>Needs the admin password.</span>
        <button class="btn" onclick={openSignIn}>Sign in</button>
      {:else}
        <span>This page arrives in the next build.</span>
      {/if}
    </div>
  </div>
</div>

<style>
  .wrap {
    padding: 8px 32px 32px;
  }
  .panel {
    max-width: 620px;
    margin: 40px auto 0;
    padding: 34px 36px 28px;
    border-radius: var(--radius-lg);
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: var(--shadow-card);
  }
  .badge {
    position: relative;
    width: 50px;
    height: 50px;
    border-radius: 14px;
    display: grid;
    place-items: center;
    background: var(--accent-soft);
    color: var(--accent);
  }
  .lock {
    position: absolute;
    right: -6px;
    bottom: -6px;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    display: grid;
    place-items: center;
    background: var(--surface-3);
    color: var(--text-2);
    border: 3px solid var(--surface);
  }
  h2 {
    margin: 18px 0 6px;
    font-size: 20px;
    font-weight: 650;
    letter-spacing: -0.02em;
  }
  p {
    margin: 0;
    color: var(--text-2);
  }
  ul {
    margin: 18px 0 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: 9px;
  }
  li {
    position: relative;
    padding-left: 20px;
    color: var(--text-2);
    font-size: 13.5px;
  }
  li::before {
    content: '';
    position: absolute;
    left: 3px;
    top: 7px;
    width: 6px;
    height: 6px;
    border-radius: 2px;
    background: var(--accent);
    opacity: 0.8;
  }
  .foot {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-top: 24px;
    padding-top: 16px;
    border-top: 1px solid var(--border);
    font-size: 12.5px;
    color: var(--text-3);
  }
  .btn {
    height: 34px;
    padding: 0 16px;
    border-radius: 10px;
    border: 0;
    background: var(--accent);
    color: var(--accent-ink);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }
  .btn:hover {
    background: var(--accent-strong);
  }
</style>
