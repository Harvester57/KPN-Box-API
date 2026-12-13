<script lang="ts">
  import { fly } from 'svelte/transition'
  import Wifi from '@lucide/svelte/icons/wifi'
  import WifiOff from '@lucide/svelte/icons/wifi-off'
  import Users from '@lucide/svelte/icons/users'
  import RadioTower from '@lucide/svelte/icons/radio-tower'
  import EyeOff from '@lucide/svelte/icons/eye-off'
  import Lightbulb from '@lucide/svelte/icons/lightbulb'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'

  import Card from '../components/Card.svelte'
  import KV from '../components/KV.svelte'
  import Skeleton from '../components/Skeleton.svelte'
  import Switch from '../components/Switch.svelte'
  import BrightnessPicker from '../components/BrightnessPicker.svelte'
  import type { main } from '../../wailsjs/go/models'
  import { SetExtenderLED, SetMainWifi, SetWifiLED } from '../../wailsjs/go/main/App'
  import { data, ui } from '../lib/state.svelte'
  import { applyChange, changes } from '../lib/changes.svelte'
  import { ago, duration } from '../lib/format'

  const w = $derived(data.wifi)

  function pct(b: number): string {
    return b < 0 ? '-' : `${Math.round((b / 255) * 100)}%`
  }

  function mainWifi(on: boolean) {
    if (!w) return
    const name = w.main.ssid || 'the main network'
    const mesh = w.extenders.length > 0
    applyChange(
      'main-wifi',
      on
        ? {
            title: 'Turn on main Wi-Fi?',
            body: [`${name} starts broadcasting again on both bands. On this box that takes about 30 seconds.`],
            confirmLabel: 'Turn on',
          }
        : {
            title: 'Turn off main Wi-Fi?',
            body: [
              `Every device on ${name} loses its connection, on both bands.`,
              ...(mesh ? ["The SuperWifi copies the box's Wi-Fi settings, so its devices will probably drop too."] : []),
              'If this PC reaches the box over Wi-Fi, this app loses the box as well, and you need a network cable to turn Wi-Fi back on.',
            ],
            confirmLabel: 'Turn off Wi-Fi',
            danger: true,
          },
      () => SetMainWifi(on),
      on ? 'Main Wi-Fi is on' : 'Main Wi-Fi is off',
    )
  }

  function lightBody(b: number, what: string): string[] {
    return [b === 0 ? `The ${what} goes dark. Everything keeps working.` : `The ${what} shines at ${pct(b)}.`]
  }

  function gatewayLight(b: number, name: string) {
    applyChange(
      'gateway-led',
      { title: `Set the box's light to ${name.toLowerCase()}?`, body: lightBody(b, "box's Wi-Fi light"), confirmLabel: 'Set light' },
      () => SetWifiLED(b),
      'Light changed',
    )
  }

  function extenderLight(x: main.ExtenderDetailView, b: number, name: string) {
    const who = x.name || 'SuperWifi'
    applyChange(
      `ext-led-${x.mac}`,
      { title: `Set the ${who} light to ${name.toLowerCase()}?`, body: lightBody(b, `${who} light`), confirmLabel: 'Set light' },
      () => SetExtenderLED(x.mac, b),
      'Light changed',
    )
  }
  function uptime(x: main.ExtenderDetailView): string {
    if (!x.uptime || !w) return '-'
    return duration(x.uptime + (ui.now - Date.parse(w.updatedAt)) / 1000)
  }
</script>

{#snippet network(n: main.NetworkView, label: string, guest: boolean, onswitch: ((on: boolean) => void) | null)}
  <div class="net" class:off={!n.on}>
    <div class="net-top">
      <span class="net-icon">{#if n.on}<Wifi size={18} />{:else}<WifiOff size={18} />{/if}</span>
      <div class="net-name">
        <span class="ssid mono">{n.ssid || 'Different names per band'}</span>
        <span class="chips">
          {#if n.security}<span class="chip">{n.security}</span>{/if}
          {#if n.hidden}<span class="chip"><EyeOff size={11} /> hidden</span>{/if}
        </span>
      </div>
      {#if onswitch}
        <Switch checked={n.enabled} busy={!!changes.busy['main-wifi']} label={label} onchange={onswitch} />
      {:else}
        <span class="state" class:on={n.on}>{n.on ? 'On' : 'Off'}</span>
      {/if}
    </div>
    <div class="bands">
      {#each n.bands as b (b.name)}
        <div class="band">
          <span class="dot" class:up={b.up}></span>
          <span class="b-name">{b.band}</span>
          <span class="b-clients"><Users size={12} /> {b.up ? b.clients : '-'}</span>
          <span class="b-bssid mono">{b.bssid}</span>
        </div>
      {/each}
    </div>
    {#if guest}
      <dl class="kvs">
        <KV label="Gateway" value={n.address} mono />
        <KV label="Addresses" value={n.dhcpRange} mono />
      </dl>
    {/if}
    {#if !n.on && n.enabled}
      <div class="hint">Switched on but not broadcasting yet.</div>
    {:else if !n.on}
      <div class="hint">{label} is off.</div>
    {/if}
  </div>
{/snippet}

{#snippet radios(list: main.RadioView[], compact: boolean)}
  <div class="radios" class:compact>
    {#each list as r (r.band)}
      <div class="radio">
        <div class="r-head">
          <span class="r-band">{r.band}</span>
          <span class="state" class:on={r.up}>{r.up ? 'Up' : 'Down'}</span>
        </div>
        <div class="r-channel">
          <span class="mono big">{r.channel || '-'}</span>
          <span class="r-sub">channel{#if r.autoChannel} <span class="chip">auto</span>{/if}</span>
        </div>
        <dl class="kvs">
          <KV label="Width" value={r.width + (r.widthSetting && r.widthSetting !== r.width ? ` (${r.widthSetting})` : '')} />
          <KV label="Standard" value={r.wifiGen ? `${r.wifiGen}, ${r.standards}` : r.standards} />
          {#if !compact}<KV label="Channels" value={r.channelsInUse} mono />{/if}
          <KV label="Noise" value={r.noise ? `${r.noise} dBm` : '-'} mono />
        </dl>
        <div class="meters">
          <div class="meter-row">
            <span>Load</span>
            <div class="meter"><span style:width="{Math.min(100, r.channelLoad)}%"></span></div>
            <span class="mono">{r.channelLoad}%</span>
          </div>
          <div class="meter-row">
            <span>Interference</span>
            <div class="meter warn"><span style:width="{Math.min(100, r.interference)}%"></span></div>
            <span class="mono">{r.interference}%</span>
          </div>
        </div>
      </div>
    {/each}
  </div>
{/snippet}

<div class="grid" in:fly={{ y: 8, duration: 260 }}>
  {#if w && (w.error || w.warnings.length)}
    <div class="notice span-12" role="alert">
      <TriangleAlert size={14} strokeWidth={2.2} />
      {[w.error, ...w.warnings].filter(Boolean).join(' / ')}
    </div>
  {/if}

  {#if !w}
    <div class="span-6"><Skeleton h="210px" r="16px" /></div>
    <div class="span-6"><Skeleton h="210px" r="16px" /></div>
    <div class="span-12"><Skeleton h="260px" r="16px" /></div>
  {:else}
    <Card class="span-6" eyebrow="Network" title="Main Wi-Fi">
      {@render network(w.main, 'Main Wi-Fi', false, mainWifi)}
    </Card>
    <Card class="span-6" eyebrow="Network" title="Guest Wi-Fi">
      {@render network(w.guest, 'Guest Wi-Fi', true, null)}
    </Card>

    <Card class="span-8" eyebrow="Gateway" title="Radios">
      {@render radios(w.radios, false)}
    </Card>

    <div class="span-4 stack">
      <Card eyebrow="Gateway" title="Wi-Fi light">
        <div class="led">
          <Lightbulb size={18} />
          <span class="mono big">{pct(w.gatewayLed)}</span>
          <span class="r-sub">brightness</span>
        </div>
        <div class="meter"><span style:width="{w.gatewayLed < 0 ? 0 : (w.gatewayLed / 255) * 100}%"></span></div>
        <div class="picker">
          <BrightnessPicker value={w.gatewayLed} busy={!!changes.busy['gateway-led']} label="Box light brightness" onpick={gatewayLight} />
        </div>
      </Card>
      {#if w.extra.length}
        <Card eyebrow="Optional" title="Extra networks">
          <div class="extra">
            {#each w.extra as b (b.name)}
              <div class="extra-row">
                <span class="dot" class:up={b.up}></span>
                <span class="mono ssid-sm">{b.ssid}</span>
                <span class="r-sub">{b.band}</span>
              </div>
            {/each}
          </div>
        </Card>
      {/if}
    </div>

    {#each w.extenders as x (x.mac)}
      <Card class="span-12" eyebrow="Mesh" title={x.name || x.model || x.mac}>
        {#snippet actions()}
          <span class="chip">{x.model}</span>
          <span class="chip mono">{x.firmware || '-'}</span>
        {/snippet}
        {#if x.errors.length}
          <div class="notice inline"><TriangleAlert size={13} /> {x.errors.join(' / ')}</div>
        {/if}
        <div class="ext">
          <div class="ext-stats">
            <div class="stat"><span class="s-label">IP address</span><span class="mono">{x.ip || '-'}</span></div>
            <div class="stat"><span class="s-label">Uptime</span><span class="mono">{uptime(x)}</span></div>
            <div class="stat">
              <span class="s-label">Clients</span>
              <span class="mono"><Users size={13} /> {x.clients}</span>
            </div>
            <div class="stat">
              <span class="s-label">Memory</span>
              <span class="mono">{x.memoryTotal ? `${x.memoryUsed.toFixed(0)}%` : '-'}</span>
              {#if x.memoryTotal}<div class="meter"><span style:width="{x.memoryUsed}%"></span></div>{/if}
            </div>
            <div class="stat">
              <span class="s-label">Light</span>
              <span class="mono"><Lightbulb size={13} /> {pct(x.led)}</span>
              {#if x.led >= 0}
                <div class="ext-picker">
                  <BrightnessPicker
                    value={x.led}
                    busy={!!changes.busy[`ext-led-${x.mac}`]}
                    label="SuperWifi light brightness"
                    onpick={(b, name) => extenderLight(x, b, name)}
                  />
                </div>
              {/if}
            </div>
          </div>
          <div class="ext-radios">
            {@render radios(x.radios, true)}
          </div>
        </div>
      </Card>
    {:else}
      <Card class="span-12" eyebrow="Mesh" title="Extenders">
        <div class="hint"><RadioTower size={14} /> No SuperWifi paired with this box.</div>
      </Card>
    {/each}

    <div class="foot span-12">
      Updated {ago(w.updatedAt, ui.now)}. Refreshes every 30 s while this page is open.
    </div>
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
  .grid :global(.span-8) {
    grid-column: span 8;
  }
  .grid :global(.span-6) {
    grid-column: span 6;
  }
  .grid :global(.span-4) {
    grid-column: span 4;
  }
  .stack {
    display: grid;
    gap: 16px;
    align-content: start;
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
  .notice.inline {
    margin-bottom: 14px;
  }
  .net-top {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .net-icon {
    width: 40px;
    height: 40px;
    flex: none;
    border-radius: 12px;
    display: grid;
    place-items: center;
    background: var(--accent-soft);
    color: var(--accent);
  }
  .net.off .net-icon {
    background: var(--surface-2);
    color: var(--text-3);
  }
  .net-name {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }
  .ssid {
    font-size: 17px;
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    user-select: text;
  }
  .chips {
    display: flex;
    gap: 6px;
    flex-wrap: wrap;
  }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 1px 8px;
    border-radius: 6px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-size: 11px;
    color: var(--text-2);
    font-weight: 500;
  }
  .state {
    padding: 3px 10px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    background: var(--surface-2);
    color: var(--text-3);
  }
  .state.on {
    background: var(--ok-soft);
    color: var(--ok);
  }
  .bands {
    margin-top: 16px;
    display: grid;
    gap: 2px;
  }
  .band {
    display: grid;
    grid-template-columns: 12px 70px 60px 1fr;
    align-items: center;
    gap: 10px;
    padding: 8px 0;
    border-top: 1px solid var(--border);
    font-size: 13px;
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--text-3);
    opacity: 0.6;
  }
  .dot.up {
    background: var(--ok);
    opacity: 1;
    box-shadow: 0 0 0 3px var(--ok-soft);
  }
  .b-name {
    font-weight: 550;
  }
  .b-clients {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    color: var(--text-2);
  }
  .b-bssid {
    justify-self: end;
    font-size: 11.5px;
    color: var(--text-3);
  }
  .kvs {
    margin: 10px 0 0;
  }
  .hint {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
    font-size: 12.5px;
    color: var(--text-3);
  }
  .radios {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
    gap: 16px;
  }
  .radio {
    padding: 14px 16px;
    border-radius: var(--radius);
    background: var(--surface-2);
    border: 1px solid var(--border);
  }
  .r-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .r-band {
    font-weight: 600;
  }
  .r-channel {
    display: flex;
    align-items: baseline;
    gap: 8px;
    margin: 10px 0 4px;
  }
  .big {
    font-size: 26px;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .r-sub {
    font-size: 12px;
    color: var(--text-3);
  }
  .meters {
    display: grid;
    gap: 6px;
    margin-top: 10px;
  }
  .meter-row {
    display: grid;
    grid-template-columns: 82px 1fr 40px;
    align-items: center;
    gap: 8px;
    font-size: 12px;
    color: var(--text-3);
  }
  .meter-row .mono {
    text-align: right;
    color: var(--text-2);
  }
  .meter {
    height: 5px;
    border-radius: 5px;
    background: var(--surface-3);
    overflow: hidden;
  }
  .meter span {
    display: block;
    height: 100%;
    border-radius: 5px;
    background: var(--accent);
    transition: width 0.6s var(--ease);
  }
  .meter.warn span {
    background: var(--warn);
  }
  .led {
    display: flex;
    align-items: baseline;
    gap: 10px;
    margin-bottom: 10px;
    color: var(--text-2);
  }
  .led :global(svg) {
    align-self: center;
  }
  .picker {
    margin-top: 14px;
  }
  .ext-picker {
    margin-top: 8px;
  }
  .extra {
    display: grid;
    gap: 8px;
  }
  .extra-row {
    display: grid;
    grid-template-columns: 12px 1fr auto;
    align-items: center;
    gap: 10px;
  }
  .ssid-sm {
    font-size: 12.5px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .ext {
    display: grid;
    grid-template-columns: 220px 1fr;
    gap: 20px;
  }
  .ext-stats {
    display: grid;
    gap: 12px;
    align-content: start;
  }
  .stat {
    display: grid;
    gap: 3px;
  }
  .stat .mono {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 14px;
  }
  .s-label {
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--text-3);
  }
  .foot {
    font-size: 12px;
    color: var(--text-3);
  }
  @media (max-width: 1180px) {
    .grid :global(.span-8),
    .grid :global(.span-4),
    .grid :global(.span-6) {
      grid-column: span 12;
    }
  }
</style>
