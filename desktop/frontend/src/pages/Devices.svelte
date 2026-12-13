<script lang="ts">
  import type { Component } from 'svelte'
  import { fly } from 'svelte/transition'
  import Laptop from '@lucide/svelte/icons/laptop'
  import Smartphone from '@lucide/svelte/icons/smartphone'
  import Tablet from '@lucide/svelte/icons/tablet'
  import Tv from '@lucide/svelte/icons/tv'
  import TvMinimal from '@lucide/svelte/icons/tv-minimal'
  import Gamepad2 from '@lucide/svelte/icons/gamepad-2'
  import Printer from '@lucide/svelte/icons/printer'
  import Speaker from '@lucide/svelte/icons/speaker'
  import Cpu from '@lucide/svelte/icons/cpu'
  import Wifi from '@lucide/svelte/icons/wifi'
  import Cable from '@lucide/svelte/icons/cable'
  import Search from '@lucide/svelte/icons/search'
  import X from '@lucide/svelte/icons/x'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'

  import SignalBars from '../components/SignalBars.svelte'
  import Skeleton from '../components/Skeleton.svelte'
  import CopyButton from '../components/CopyButton.svelte'
  import type { main } from '../../wailsjs/go/models'
  import { data, ui } from '../lib/state.svelte'
  import { ago, duration, linkRate } from '../lib/format'

  type Tab = 'devices' | 'leases' | 'static'
  type Filter = 'all' | 'online' | 'wifi' | 'wired' | 'extender' | 'offline'

  let tab = $state<Tab>('devices')
  let filter = $state<Filter>('online')
  let query = $state('')

  const inv = $derived(data.inventory)
  const q = $derived(query.trim().toLowerCase())

  function matches(...fields: (string | undefined)[]): boolean {
    if (!q) return true
    return fields.some((f) => f && f.toLowerCase().includes(q))
  }

  const devices = $derived(
    (inv?.devices ?? []).filter((d) => {
      const pass =
        filter === 'all' ||
        (filter === 'online' && d.active) ||
        (filter === 'offline' && !d.active) ||
        (filter === 'wifi' && d.medium === 'wifi') ||
        (filter === 'wired' && d.medium === 'ethernet') ||
        (filter === 'extender' && d.via === 'extender')
      return pass && matches(d.name, d.mac, d.ipv4, d.vendor, d.type, ...d.ipv6)
    }),
  )
  const leases = $derived((inv?.leases ?? []).filter((l) => matches(l.name, l.mac, l.ip)))
  const statics = $derived((inv?.static ?? []).filter((s) => matches(s.name, s.mac, s.ip)))

  const counts = $derived.by(() => {
    const d = inv?.devices ?? []
    return {
      all: d.length,
      online: d.filter((x) => x.active).length,
      wifi: d.filter((x) => x.medium === 'wifi').length,
      wired: d.filter((x) => x.medium === 'ethernet').length,
      extender: d.filter((x) => x.via === 'extender').length,
      offline: d.filter((x) => !x.active).length,
    }
  })

  const filters: { id: Filter; label: string }[] = [
    { id: 'online', label: 'Online' },
    { id: 'all', label: 'All' },
    { id: 'wifi', label: 'Wi-Fi' },
    { id: 'wired', label: 'Wired' },
    { id: 'extender', label: 'Via SuperWifi' },
    { id: 'offline', label: 'Offline' },
  ]

  function typeIcon(d: main.DeviceView): Component<any> {
    const t = d.type.toLowerCase()
    // The box often types unknown clients as "Computer", so name hints go first.
    if (t.includes('game') || /^(ps[345]|xbox|nintendo|switch)/i.test(d.name)) return Gamepad2
    if (t.includes('set-top')) return TvMinimal
    if (t.includes('tv')) return Tv
    if (t.includes('mobile') || t.includes('phone')) return Smartphone
    if (t.includes('tablet')) return Tablet
    if (t.includes('computer') || t.includes('laptop')) return Laptop
    if (t.includes('printer')) return Printer
    if (t.includes('speaker') || t.includes('audio')) return Speaker
    return Cpu
  }

  function remaining(l: main.LeaseView): string {
    if (!inv) return ''
    const left = l.remaining - (ui.now - Date.parse(inv.updatedAt)) / 1000
    if (l.reserved && l.remaining < 0) return 'Reserved'
    if (left <= 0) return 'Expired'
    return duration(left)
  }
</script>

<div class="wrap" in:fly={{ y: 8, duration: 260 }}>
  <div class="toolbar">
    <div class="tabs" role="tablist">
      <button role="tab" class:on={tab === 'devices'} aria-selected={tab === 'devices'} onclick={() => (tab = 'devices')}>
        Devices <span class="n">{inv?.devices.length ?? '-'}</span>
      </button>
      <button role="tab" class:on={tab === 'leases'} aria-selected={tab === 'leases'} onclick={() => (tab = 'leases')}>
        DHCP leases <span class="n">{inv?.leases.length ?? '-'}</span>
      </button>
      <button role="tab" class:on={tab === 'static'} aria-selected={tab === 'static'} onclick={() => (tab = 'static')}>
        Reserved <span class="n">{inv?.static.length ?? '-'}</span>
      </button>
    </div>
    <label class="search">
      <Search size={14} />
      <input bind:value={query} placeholder="Search name, IP or MAC" spellcheck="false" />
      {#if query}<button class="clear" onclick={() => (query = '')} aria-label="Clear search"><X size={13} /></button>{/if}
    </label>
  </div>

  {#if inv && (inv.error || inv.warnings.length)}
    <div class="notice" role="alert">
      <TriangleAlert size={14} strokeWidth={2.2} />
      {[inv.error, ...inv.warnings].filter(Boolean).join(' / ')}
    </div>
  {/if}

  {#if tab === 'devices'}
    <div class="chips" role="group" aria-label="Filter devices">
      {#each filters as f (f.id)}
        <button class:on={filter === f.id} onclick={() => (filter = f.id)}>
          {f.label} <span>{counts[f.id]}</span>
        </button>
      {/each}
    </div>
  {/if}

  <div class="table-card">
    {#if !inv}
      <div class="loading">
        {#each [1, 2, 3, 4, 5, 6] as i (i)}<div class="sk-row"><Skeleton h="34px" r="8px" /></div>{/each}
      </div>
    {:else if tab === 'devices'}
      <table>
        <thead>
          <tr>
            <th class="c-name">Device</th>
            <th>Connection</th>
            <th>Signal</th>
            <th>Link rate</th>
            <th>IP address</th>
            <th class="c-seen">Seen</th>
          </tr>
        </thead>
        <tbody>
          {#each devices as d (d.mac)}
            {@const Icon = typeIcon(d)}
            <tr class:off={!d.active}>
              <td class="c-name">
                <div class="dev">
                  <span class="dev-icon" class:on={d.active}><Icon size={16} strokeWidth={1.9} /></span>
                  <div class="two">
                    <span class="primary">{d.name}</span>
                    <span class="secondary mono">{d.mac}</span>
                  </div>
                </div>
              </td>
              <td>
                <div class="conn">
                  {#if d.medium === 'wifi'}<Wifi size={14} />{:else if d.medium === 'ethernet'}<Cable size={14} />{/if}
                  <div class="two">
                    <span class="primary">
                      {#if d.medium === 'wifi'}{d.band || 'Wi-Fi'}{:else if d.medium === 'ethernet'}{d.port || 'Ethernet'}{:else}Unknown{/if}
                    </span>
                    <span class="secondary">{d.via === 'extender' ? `via ${d.viaName || 'extender'}` : 'KPN Box'}</span>
                  </div>
                </div>
              </td>
              <td>
                {#if d.signal}
                  <div class="sig"><SignalBars dbm={d.signal} /><span class="mono">{d.signal}</span></div>
                {:else}<span class="dim">-</span>{/if}
              </td>
              <td>
                {#if d.downKbps}
                  <div class="two">
                    <span class="mono primary">{linkRate(d.downKbps)}</span>
                    {#if d.upKbps}<span class="secondary mono">up {linkRate(d.upKbps)}</span>{/if}
                  </div>
                {:else}<span class="dim">-</span>{/if}
              </td>
              <td>
                {#if d.ipv4}
                  <div class="ip">
                    <span class="mono selectable">{d.ipv4}</span>
                    {#if d.reserved}<span class="badge">reserved</span>{/if}
                    <CopyButton text={d.ipv4} label="Copy IP address" />
                  </div>
                  {#if d.ipv6.length}<span class="secondary">+ {d.ipv6.length} IPv6</span>{/if}
                {:else}<span class="dim">-</span>{/if}
              </td>
              <td class="c-seen">
                {#if d.active}
                  <span class="online"><i></i>Online</span>
                {:else}
                  <span class="dim" title={d.lastSeen}>{ago(d.lastSeen, ui.now) || '-'}</span>
                {/if}
              </td>
            </tr>
          {:else}
            <tr><td colspan="6" class="empty">No devices match.</td></tr>
          {/each}
        </tbody>
      </table>
    {:else if tab === 'leases'}
      <table>
        <thead>
          <tr><th>IP address</th><th class="c-name">Device</th><th>MAC address</th><th>Network</th><th>State</th><th>Expires in</th></tr>
        </thead>
        <tbody>
          {#each leases as l (l.pool + l.mac + l.ip)}
            <tr class:off={!l.active}>
              <td class="mono selectable">{l.ip}</td>
              <td class="c-name">{l.name || '-'}</td>
              <td class="mono selectable">{l.mac}</td>
              <td><span class="badge" class:guest={l.pool === 'Guest'}>{l.pool}</span></td>
              <td>
                {#if l.active}<span class="online"><i></i>Active</span>{:else}<span class="dim">Inactive</span>{/if}
                {#if l.reserved}<span class="badge">reserved</span>{/if}
              </td>
              <td class="mono">{remaining(l)}</td>
            </tr>
          {:else}
            <tr><td colspan="6" class="empty">No leases match.</td></tr>
          {/each}
        </tbody>
      </table>
    {:else}
      <table>
        <thead><tr><th>IP address</th><th class="c-name">Device</th><th>MAC address</th></tr></thead>
        <tbody>
          {#each statics as s (s.mac)}
            <tr>
              <td class="mono selectable">{s.ip}</td>
              <td class="c-name">{s.name || '-'}</td>
              <td class="mono selectable">{s.mac}</td>
            </tr>
          {:else}
            <tr><td colspan="3" class="empty">No reserved addresses.</td></tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
  {#if inv}
    <div class="foot">Updated {ago(inv.updatedAt, ui.now)}. Refreshes every 30 s while this window is visible.</div>
  {/if}
</div>

<style>
  .wrap {
    padding: 0 32px 32px;
  }
  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    margin-bottom: 14px;
  }
  .tabs {
    display: inline-flex;
    padding: 3px;
    border-radius: 11px;
    background: var(--surface);
    border: 1px solid var(--border);
  }
  .tabs button {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 30px;
    padding: 0 13px;
    border: 0;
    border-radius: 8px;
    background: transparent;
    color: var(--text-2);
    font-size: 13px;
    font-weight: 550;
    cursor: pointer;
  }
  .tabs button.on {
    background: var(--surface-3);
    color: var(--text);
  }
  .tabs .n {
    font-size: 11px;
    color: var(--text-3);
    font-variant-numeric: tabular-nums;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 280px;
    height: 36px;
    padding: 0 10px 0 12px;
    border-radius: 10px;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text-3);
  }
  .search:focus-within {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--accent-soft);
  }
  .search input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    font-size: 13px;
    user-select: text;
  }
  .search input::placeholder {
    color: var(--text-3);
  }
  .clear {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border: 0;
    border-radius: 5px;
    background: transparent;
    color: var(--text-3);
    cursor: pointer;
  }
  .clear:hover {
    background: var(--surface-2);
    color: var(--text);
  }
  .notice {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    padding: 9px 13px;
    border-radius: 10px;
    background: var(--warn-soft);
    color: var(--warn);
    font-size: 12.5px;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 12px;
  }
  .chips button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 28px;
    padding: 0 11px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: transparent;
    color: var(--text-2);
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
  }
  .chips button span {
    font-size: 11px;
    color: var(--text-3);
    font-variant-numeric: tabular-nums;
  }
  .chips button:hover {
    border-color: var(--border-strong);
    color: var(--text);
  }
  .chips button.on {
    background: var(--accent-soft);
    border-color: transparent;
    color: var(--text);
  }
  .chips button.on span {
    color: var(--accent);
  }

  .table-card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-card);
    overflow: hidden;
  }
  table {
    width: 100%;
    border-collapse: collapse;
  }
  th {
    position: sticky;
    top: 0;
    padding: 11px 14px;
    text-align: left;
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-3);
    background: var(--surface);
    border-bottom: 1px solid var(--border);
  }
  td {
    padding: 10px 14px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
    vertical-align: middle;
  }
  tbody tr:last-child td {
    border-bottom: 0;
  }
  tbody tr {
    transition: background 0.12s;
  }
  tbody tr:hover {
    background: var(--surface-hover);
  }
  tr.off .primary,
  tr.off td.c-name,
  tr.off td.mono {
    color: var(--text-2);
  }
  td.mono {
    font-family: var(--font-mono);
    font-size: 12.5px;
  }
  .c-name {
    padding-left: 18px;
  }
  .c-seen {
    padding-right: 18px;
    white-space: nowrap;
  }
  .dev {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .dev-icon {
    width: 34px;
    height: 34px;
    flex: none;
    border-radius: 10px;
    display: grid;
    place-items: center;
    background: var(--surface-2);
    color: var(--text-3);
  }
  .dev-icon.on {
    background: var(--accent-soft);
    color: var(--accent);
  }
  .two {
    display: flex;
    flex-direction: column;
    line-height: 1.3;
    min-width: 0;
  }
  .primary {
    font-weight: 550;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .secondary {
    font-size: 11.5px;
    color: var(--text-3);
    white-space: nowrap;
  }
  .mono {
    font-family: var(--font-mono);
    font-variant-numeric: tabular-nums;
  }
  .secondary.mono {
    font-size: 11px;
  }
  .conn {
    display: flex;
    align-items: center;
    gap: 9px;
    color: var(--text-3);
  }
  .conn .primary {
    color: var(--text);
    font-weight: 500;
  }
  .sig {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .sig .mono {
    font-size: 12px;
    color: var(--text-2);
  }
  .ip {
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12.5px;
  }
  .badge {
    display: inline-block;
    padding: 1px 7px;
    border-radius: 5px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    color: var(--text-2);
    font-size: 10.5px;
    font-weight: 550;
    margin-left: 4px;
  }
  .badge.guest {
    background: var(--info-soft);
    color: var(--info);
    border-color: transparent;
  }
  .online {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: var(--ok);
    font-size: 12.5px;
    font-weight: 550;
  }
  .online i {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--ok);
    box-shadow: 0 0 0 3px var(--ok-soft);
  }
  .dim {
    color: var(--text-3);
    font-size: 12.5px;
  }
  .empty {
    padding: 36px;
    text-align: center;
    color: var(--text-3);
  }
  .loading {
    padding: 14px 18px;
  }
  .sk-row {
    padding: 6px 0;
  }
  .foot {
    margin-top: 10px;
    font-size: 12px;
    color: var(--text-3);
  }
</style>
