<script lang="ts">
  import { fly } from 'svelte/transition'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'
  import ShieldOff from '@lucide/svelte/icons/shield-off'
  import Target from '@lucide/svelte/icons/target'
  import PlugZap from '@lucide/svelte/icons/plug-zap'
  import Activity from '@lucide/svelte/icons/activity'
  import ArrowRight from '@lucide/svelte/icons/arrow-right'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'

  import Card from '../components/Card.svelte'
  import Skeleton from '../components/Skeleton.svelte'
  import Switch from '../components/Switch.svelte'
  import type { main } from '../../wailsjs/go/models'
  import { SetPing, SetPortForward, SetUPnP } from '../../wailsjs/go/main/App'
  import { data, ui } from '../lib/state.svelte'
  import { applyChange, changes } from '../lib/changes.svelte'
  import { ago, duration } from '../lib/format'

  const s = $derived(data.security)
  const dmz = $derived(s?.dmz.find((d) => d.enabled))

  type Toggle = { checked: boolean; key: string; label: string; disabled?: boolean; onchange: (on: boolean) => void }

  function upnp(on: boolean) {
    if (!s) return
    const rules = s.upnpRules
    const list = rules.map((r) => `:${r.externalPort} ${r.protocol} for ${r.deviceName || r.destination}`).join(', ')
    applyChange(
      'upnp',
      on
        ? {
            title: 'Turn on UPnP?',
            body: ['Devices on your network may again open ports to the internet on their own, for example games consoles.'],
            confirmLabel: 'Turn on',
          }
        : {
            title: 'Turn off UPnP?',
            body: [
              'Devices on your network can no longer open ports to the internet on their own.',
              rules.length
                ? `The box deletes the ${rules.length === 1 ? 'port' : `${rules.length} ports`} devices opened: ${list}. ` +
                  'Turning UPnP back on does not restore them: a device opens its port again only when it next asks, which can take until it restarts.'
                : 'No device has a port open right now.',
            ],
            confirmLabel: 'Turn off UPnP',
            danger: rules.length > 0,
          },
      () => SetUPnP(on),
      on ? 'UPnP is on' : 'UPnP is off',
    )
  }

  function ping(on: boolean) {
    applyChange(
      'ping',
      on
        ? {
            title: 'Answer pings from the internet?',
            body: ['The box answers ping requests from outside again, over IPv4 and IPv6 together.'],
            confirmLabel: 'Answer pings',
          }
        : {
            title: 'Ignore pings from the internet?',
            body: ['The box stops answering ping requests from outside, over IPv4 and IPv6 together. Everything else keeps working.'],
            confirmLabel: 'Ignore pings',
          },
      () => SetPing(on),
      on ? 'Pings are answered' : 'Pings are ignored',
    )
  }

  function forward(r: main.RuleView, on: boolean) {
    const target = `${r.destination}:${r.internalPort}${r.deviceName ? ` (${r.deviceName})` : ''}`
    const viaDMZ = !!dmz && dmz.destination === r.destination
    applyChange(
      `fw-${r.id}`,
      on
        ? {
            title: `Turn on the ${r.name} port forward?`,
            body: [`Traffic from the internet to port ${r.externalPort} (${r.protocol}) goes to ${target} again.`],
            confirmLabel: 'Turn on',
          }
        : {
            title: `Turn off the ${r.name} port forward?`,
            body: [
              `Traffic from the internet to port ${r.externalPort} (${r.protocol}) is no longer forwarded to ${target}.`,
              ...(viaDMZ ? ['The DMZ also points at this device, so that traffic probably still reaches it through the DMZ.'] : []),
            ],
            confirmLabel: 'Turn off',
          },
      () => SetPortForward(r.id, on),
      on ? `${r.name} is on` : `${r.name} is off`,
    )
  }
</script>

{#snippet tile(Icon: any, label: string, value: string, hint: string, tone: string, sw: Toggle | null)}
  <div class="tile {tone}">
    <div class="t-top">
      <span class="t-icon"><Icon size={15} strokeWidth={2} /></span>{label}
      {#if sw}
        <span class="t-switch">
          <Switch checked={sw.checked} busy={!!changes.busy[sw.key]} disabled={sw.disabled} label={sw.label} onchange={sw.onchange} />
        </span>
      {/if}
    </div>
    <div class="t-value">{value}</div>
    <div class="t-hint">{hint}</div>
  </div>
{/snippet}

<div class="grid" in:fly={{ y: 8, duration: 260 }}>
  {#if s && (s.error || s.warnings.length)}
    <div class="notice span-12" role="alert">
      <TriangleAlert size={14} strokeWidth={2.2} />
      {[s.error, ...s.warnings].filter(Boolean).join(' / ')}
    </div>
  {/if}

  {#if !s}
    <div class="span-12"><Skeleton h="112px" r="16px" /></div>
    <div class="span-12"><Skeleton h="260px" r="16px" /></div>
  {:else}
    <div class="tiles span-12">
      {@render tile(
        s.firewall === 'Enabled' ? ShieldCheck : ShieldOff,
        'Firewall',
        s.level || '-',
        `IPv6: ${s.ipv6Level || '-'} / ${s.firewall || 'unknown'}`,
        s.firewall === 'Enabled' ? 'ok' : 'bad',
        null,
      )}
      {@render tile(
        Target,
        'DMZ',
        dmz ? 'On' : 'Off',
        dmz ? `Exposes ${dmz.deviceName || dmz.destination}` : 'No exposed host',
        dmz ? 'warn' : 'ok',
        null,
      )}
      {@render tile(
        PlugZap,
        'UPnP',
        s.upnp ? 'On' : 'Off',
        s.upnp ? `${s.upnpRules.length} port${s.upnpRules.length === 1 ? '' : 's'} opened by devices` : 'Devices cannot open ports',
        s.upnp ? 'default' : 'ok',
        { checked: s.upnp, key: 'upnp', label: 'UPnP', onchange: upnp },
      )}
      {@render tile(
        Activity,
        'Ping from internet',
        !s.pingKnown ? '-' : s.pingIPv4 || s.pingIPv6 ? 'Answered' : 'Ignored',
        s.pingKnown ? `IPv4 ${s.pingIPv4 ? 'on' : 'off'} / IPv6 ${s.pingIPv6 ? 'on' : 'off'}` : '',
        'default',
        {
          checked: s.pingIPv4 || s.pingIPv6,
          key: 'ping',
          label: 'Answer pings from the internet',
          disabled: !s.pingKnown,
          onchange: ping,
        },
      )}
    </div>

    {#if dmz}
      <div class="dmz span-12">
        <Target size={16} />
        <div>
          <strong>DMZ is on.</strong>
          Any inbound IPv4 connection that no port forward claims is sent to
          <span class="mono">{dmz.destination}</span>{dmz.deviceName ? ` (${dmz.deviceName})` : ''}, so that device
          must run its own firewall. This app shows the DMZ but does not change it.
        </div>
      </div>
    {/if}

    <Card class="span-12" eyebrow="IPv4" title="Port forwards">
      {#snippet actions()}<span class="count">{s.forwards.length}</span>{/snippet}
      {#if s.forwards.length}
        <table>
          <thead>
            <tr><th>Name</th><th>Protocol</th><th>From internet</th><th></th><th>To device</th><th class="right">On</th></tr>
          </thead>
          <tbody>
            {#each s.forwards as r (r.id)}
              <tr class:off={!r.enabled}>
                <td class="name">{r.name}</td>
                <td><span class="chip">{r.protocol}</span></td>
                <td class="mono">:{r.externalPort}{#if r.sourcePrefix}<span class="dim"> from {r.sourcePrefix}</span>{/if}</td>
                <td class="arrow"><ArrowRight size={14} /></td>
                <td>
                  <span class="mono">{r.destination}:{r.internalPort}</span>
                  {#if r.deviceName}<span class="dim devname">{r.deviceName}</span>{/if}
                </td>
                <td class="right">
                  <Switch
                    checked={r.enabled}
                    busy={!!changes.busy[`fw-${r.id}`]}
                    label={`${r.name} port forward`}
                    onchange={(on) => forward(r, on)}
                  />
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      {:else}
        <div class="empty">No port forwards.</div>
      {/if}
    </Card>

    <Card class="span-6" eyebrow="Opened by devices" title="UPnP rules">
      {#snippet actions()}<span class="count">{s.upnpRules.length}</span>{/snippet}
      {#if s.upnpRules.length}
        <table>
          <thead><tr><th>Port</th><th>Protocol</th><th>Device</th><th>Lease</th></tr></thead>
          <tbody>
            {#each s.upnpRules as r (r.id)}
              <tr>
                <td class="mono">:{r.externalPort}</td>
                <td><span class="chip">{r.protocol}</span></td>
                <td><span class="mono">{r.destination}</span>{#if r.deviceName}<span class="dim devname">{r.deviceName}</span>{/if}</td>
                <td class="dim">{r.leaseSeconds ? duration(r.leaseSeconds) : 'permanent'}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {:else}
        <div class="empty">{s.upnp ? 'No device has opened a port.' : 'UPnP is off.'}</div>
      {/if}
    </Card>

    <Card class="span-6" eyebrow="IPv6" title="Open ports">
      {#snippet actions()}<span class="count">{s.pinholes.length}</span>{/snippet}
      {#if s.pinholes.length}
        <table>
          <thead><tr><th>Name</th><th>Port</th><th>Device</th><th>State</th></tr></thead>
          <tbody>
            {#each s.pinholes as p (p.id)}
              <tr class:off={!p.enabled}>
                <td class="name">{p.name} <span class="chip">{p.protocol}</span></td>
                <td class="mono">{p.port}</td>
                <td>
                  {#if p.deviceName}{p.deviceName}{/if}
                  <div class="mono v6">{p.destination}</div>
                </td>
                <td>{#if p.enabled}<span class="on-badge">Enabled</span>{:else}<span class="dim">Disabled</span>{/if}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      {:else}
        <div class="empty">No IPv6 ports are open.</div>
      {/if}
    </Card>

    <div class="foot span-12">Updated {ago(s.updatedAt, ui.now)}. Refreshes every 30 s while this page is open.</div>
  {/if}
</div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 16px;
    padding: 0 32px 32px;
  }
  .grid :global(.span-12) {
    grid-column: span 12;
  }
  .grid :global(.span-6) {
    grid-column: span 6;
  }
  .notice {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 9px 13px;
    border-radius: 10px;
    background: var(--warn-soft);
    color: var(--warn);
    font-size: 12.5px;
  }
  .tiles {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 16px;
  }
  .tile {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: var(--shadow-card);
    padding: 15px 17px 14px;
    min-width: 0;
  }
  .t-top {
    display: flex;
    align-items: center;
    gap: 9px;
    font-size: 12.5px;
    color: var(--text-2);
    font-weight: 500;
  }
  .t-switch {
    margin-left: auto;
    display: flex;
  }
  th.right,
  td.right {
    text-align: right;
    padding-right: 0;
  }
  td.right :global(.switch) {
    vertical-align: middle;
  }
  .t-icon {
    width: 26px;
    height: 26px;
    border-radius: 8px;
    display: grid;
    place-items: center;
    background: var(--surface-2);
    color: var(--text-2);
  }
  .tile.ok .t-icon {
    background: var(--ok-soft);
    color: var(--ok);
  }
  .tile.warn .t-icon {
    background: var(--warn-soft);
    color: var(--warn);
  }
  .tile.bad .t-icon {
    background: var(--bad-soft);
    color: var(--bad);
  }
  .t-value {
    margin-top: 12px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.02em;
  }
  .t-hint {
    margin-top: 6px;
    font-size: 12px;
    color: var(--text-3);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .dmz {
    display: flex;
    gap: 12px;
    align-items: flex-start;
    padding: 13px 16px;
    border-radius: var(--radius);
    background: var(--warn-soft);
    color: var(--text-2);
    font-size: 13px;
    line-height: 1.5;
  }
  .dmz :global(svg) {
    color: var(--warn);
    flex: none;
    margin-top: 2px;
  }
  .dmz strong {
    color: var(--text);
  }
  .count {
    min-width: 24px;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface-2);
    color: var(--text-2);
    font-size: 12px;
    text-align: center;
  }
  table {
    width: 100%;
    border-collapse: collapse;
  }
  th {
    padding: 0 10px 9px;
    text-align: left;
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-3);
    border-bottom: 1px solid var(--border);
  }
  td {
    padding: 10px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
    vertical-align: middle;
  }
  tbody tr:last-child td {
    border-bottom: 0;
  }
  th:first-child,
  td:first-child {
    padding-left: 0;
  }
  tr.off td {
    color: var(--text-3);
  }
  .name {
    font-weight: 550;
  }
  .mono {
    font-family: var(--font-mono);
    font-size: 12.5px;
    user-select: text;
  }
  .v6 {
    font-size: 11px;
    color: var(--text-3);
    word-break: break-all;
  }
  .arrow {
    width: 20px;
    color: var(--text-3);
  }
  .dim {
    color: var(--text-3);
    font-size: 12px;
  }
  .devname {
    margin-left: 7px;
  }
  .chip {
    display: inline-block;
    padding: 1px 7px;
    border-radius: 5px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-size: 10.5px;
    color: var(--text-2);
    font-weight: 550;
  }
  .on-badge {
    color: var(--ok);
    font-weight: 550;
    font-size: 12.5px;
  }
  .empty {
    padding: 18px 0 6px;
    color: var(--text-3);
    font-size: 13px;
  }
  .foot {
    font-size: 12px;
    color: var(--text-3);
  }
  @media (max-width: 1180px) {
    .tiles {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .grid :global(.span-6) {
      grid-column: span 12;
    }
  }
</style>
