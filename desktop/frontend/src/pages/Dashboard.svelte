<script lang="ts">
  import { fly } from 'svelte/transition'
  import Clock from '@lucide/svelte/icons/clock'
  import MemoryStick from '@lucide/svelte/icons/memory-stick'
  import Users from '@lucide/svelte/icons/users'
  import RadioTower from '@lucide/svelte/icons/radio-tower'
  import Lock from '@lucide/svelte/icons/lock'
  import Unplug from '@lucide/svelte/icons/unplug'
  import Globe from '@lucide/svelte/icons/globe'
  import RefreshCw from '@lucide/svelte/icons/refresh-cw'
  import TriangleAlert from '@lucide/svelte/icons/triangle-exclamation-point'

  import Card from '../components/Card.svelte'
  import KV from '../components/KV.svelte'
  import CopyButton from '../components/CopyButton.svelte'
  import LedPanel from '../components/LedPanel.svelte'
  import StatTile from '../components/StatTile.svelte'
  import GhostChart from '../components/GhostChart.svelte'
  import ThroughputChart from '../components/ThroughputChart.svelte'
  import Skeleton from '../components/Skeleton.svelte'
  import ArrowDown from '@lucide/svelte/icons/arrow-down'
  import ArrowUp from '@lucide/svelte/icons/arrow-up'
  import { data, openSignIn, refresh, signedIn, ui } from '../lib/state.svelte'
  import { ago, bitrate, bytes, date, duration, linkLabel } from '../lib/format'

  const t = $derived(data.tier1)
  const wan = $derived(t?.wan)
  const extenders = $derived(t?.extenders ?? [])
  const onlineExt = $derived(extenders.filter((e) => e.online).length)
  const meshTone = $derived(
    extenders.length === 0 ? 'default' : onlineExt === extenders.length ? 'ok' : 'warn',
  )

  const authed = $derived(signedIn())
  const checking = $derived(data.auth?.state === 'checking')
  const live = $derived(data.live)
  const inv = $derived(data.inventory)
  const mem = $derived(live?.memory)

  const uptimeNow = $derived(
    inv && inv.uptime > 0 ? inv.uptime + (ui.now - Date.parse(inv.updatedAt)) / 1000 : 0,
  )
  const bootDate = $derived(inv && inv.uptime > 0 ? date(new Date(Date.parse(inv.updatedAt) - inv.uptime * 1000).toISOString()) : '')
  const down = $derived(live?.hasRate ? bitrate(live.rxBps) : null)
  const up = $derived(live?.hasRate ? bitrate(live.txBps) : null)
</script>

<div class="grid" in:fly={{ y: 8, duration: 260 }}>
  {#if t && t.warnings.length > 0}
    <div class="notice span-12" role="alert">
      <TriangleAlert size={15} strokeWidth={2.2} />
      <span>{t.warnings.join(' / ')}</span>
    </div>
  {/if}

  <!-- Internet -->
  <Card class="span-8 hero {t && !t.reachable ? 'down' : wan?.connected ? 'up' : t ? 'down' : ''}">
    {#if !t}
      <div class="hero-body">
        <div class="hero-main">
          <Skeleton w="90px" h="11px" />
          <div style="height:18px"></div>
          <Skeleton w="150px" h="22px" />
          <div style="height:26px"></div>
          <Skeleton w="240px" h="34px" />
        </div>
        <div class="hero-side">
          {#each [1, 2, 3, 4] as i (i)}<div class="sk-row"><Skeleton h="13px" /></div>{/each}
        </div>
      </div>
    {:else if !t.reachable}
      <div class="unreachable">
        <div class="u-icon"><Unplug size={22} strokeWidth={2} /></div>
        <div>
          <h3>Cannot reach the KPN Box</h3>
          <p>
            No answer from <span class="mono">{t.host}</span>: {t.error}. Check that this PC is
            connected to the box's network.
          </p>
          <button class="btn" onclick={refresh} disabled={ui.refreshing}>
            <RefreshCw size={14} strokeWidth={2.2} /> Try again
          </button>
        </div>
      </div>
    {:else if wan}
      <div class="hero-body">
        <div class="hero-main">
          <div class="eyebrow">Internet</div>
          <div class="state">
            <span class="sdot" class:ok={wan.connected}></span>
            <span class="state-text">{wan.connected ? 'Connected' : wan.connectionState || 'Disconnected'}</span>
            <span class="chip">{linkLabel(wan.linkType, wan.protocol)}</span>
          </div>
          <div class="ip-label">Public IPv4</div>
          <div class="ip">
            <span class="mono selectable">{wan.ipv4 || 'none'}</span>
            {#if wan.ipv4}<CopyButton text={wan.ipv4} label="Copy public IPv4" />{/if}
          </div>
          {#if !wan.connected && wan.lastError}
            <div class="last-error">Last reported error: <span class="mono">{wan.lastError}</span></div>
          {/if}
        </div>
        <dl class="hero-side">
          <KV label="IPv6 address" value={wan.ipv6} mono copyable stacked />
          <div class="pair">
            <KV label="Delegated prefix" value={wan.prefix} mono copyable stacked />
            <KV label="Remote gateway" value={wan.gateway} mono stacked />
          </div>
          <KV label="DNS servers" stacked>
            <div class="chips">
              {#each [...wan.dnsv4, ...wan.dnsv6] as dns (dns)}
                <span class="chip mono">{dns}</span>
              {:else}
                <span class="muted">-</span>
              {/each}
            </div>
          </KV>
        </dl>
      </div>
      <div class="glow" aria-hidden="true"></div>
    {/if}
  </Card>

  <!-- Gateway -->
  <Card class="span-4" eyebrow="Gateway" title={t?.gateway.name || 'KPN Box'}>
    {#if t?.gateway.vendor}
      <div class="subtitle">{t.gateway.vendor} {t.gateway.productClass}</div>
    {/if}
    {#if t && t.leds.length > 0}
      <LedPanel leds={t.leds} />
    {:else}
      <Skeleton h="62px" r="12px" />
    {/if}
    <dl class="kvs">
      <KV label="Firmware" value={t?.gateway.firmware} mono />
      <KV label="Serial number" value={t?.gateway.serial} mono copyable />
      <KV label="MAC address" value={t?.gateway.mac} mono copyable />
    </dl>
  </Card>

  <!-- Stat tiles -->
  <div class="tiles span-12">
    <StatTile
      icon={Clock}
      label="Uptime"
      locked={!authed && !checking}
      loading={(authed || checking) && !inv}
      value={uptimeNow ? duration(uptimeNow) : '-'}
      hint={bootDate ? `Up since ${bootDate}` : inv ? 'Not available right now' : ''}
      onunlock={openSignIn}
    />
    <StatTile
      icon={MemoryStick}
      label="Memory"
      locked={!authed && !checking}
      loading={(authed || checking) && !live}
      value={mem?.available ? mem.usedPercent.toFixed(0) : '-'}
      unit={mem?.available ? '% used' : ''}
      meter={mem?.available ? mem.usedPercent : undefined}
      hint={mem?.available
        ? `${(mem.usedKB / 1024).toFixed(0)} of ${(mem.totalKB / 1024).toFixed(0)} MB, ${(mem.cacheKB / 1024).toFixed(0)} MB cache`
        : mem?.error || 'Not available right now'}
      onunlock={openSignIn}
    />
    <StatTile
      icon={Users}
      label="Connected devices"
      locked={!authed && !checking}
      loading={(authed || checking) && !inv}
      value={inv ? String(inv.summary.active) : ''}
      unit="online"
      hint={inv ? `${inv.summary.wireless} Wi-Fi, ${inv.summary.wired} wired, ${inv.summary.total - inv.summary.active} offline` : ''}
      tone={inv && inv.summary.active > 0 ? 'ok' : 'default'}
      onunlock={openSignIn}
    />
    <StatTile
      icon={RadioTower}
      label="Mesh extenders"
      value={t ? `${onlineExt}/${extenders.length}` : ''}
      unit={t ? 'online' : ''}
      hint={extenders.length === 0 ? (t ? 'None paired' : '') : onlineExt === extenders.length ? 'All synchronized' : 'Some are not synchronized'}
      tone={meshTone}
    />
  </div>

  <!-- Throughput -->
  <Card class="span-8 throughput" eyebrow="Throughput" title="Live WAN traffic">
    {#snippet actions()}
      {#if authed && live}
        <div class="now">
          <span class="rate rx" title="Download">
            <ArrowDown size={14} strokeWidth={2.4} />
            <span class="mono">{down ? down[0] : '-'}</span><span class="u">{down ? down[1] : ''}</span>
          </span>
          <span class="rate tx" title="Upload">
            <ArrowUp size={14} strokeWidth={2.4} />
            <span class="mono">{up ? up[0] : '-'}</span><span class="u">{up ? up[1] : ''}</span>
          </span>
        </div>
      {:else}
        <span class="legend"><i class="rx"></i>Download</span>
        <span class="legend"><i class="tx"></i>Upload</span>
      {/if}
    {/snippet}
    {#if authed && live}
      {#if live.error}
        <div class="chart-error" role="alert"><TriangleAlert size={14} strokeWidth={2.2} /> {live.error}</div>
      {/if}
      <div class="chart live">
        <ThroughputChart series={live.series} />
      </div>
      <div class="totals">
        <span>Since the WAN session started:</span>
        <span class="mono">{bytes(live.rxTotal)}</span> down
        <span class="dot-sep"></span>
        <span class="mono">{bytes(live.txTotal)}</span> up
        <span class="spacer"></span>
        <span>Last 10 minutes, every 5 s</span>
      </div>
    {:else if authed || checking}
      <div class="chart"><div class="overlay plain"><Skeleton w="70%" h="140px" r="12px" /></div></div>
    {:else}
      <div class="chart">
        <div class="ghost"><GhostChart /></div>
        <div class="overlay">
          <div class="lock"><Lock size={18} strokeWidth={2.2} /></div>
          <div class="o-title">Sign in to see live throughput</div>
          <div class="o-sub">
            Traffic counters need an admin session. The app keeps one open while its window is visible and
            closes it when you hide or quit.
          </div>
          <button class="btn primary" onclick={openSignIn}>Sign in</button>
        </div>
      </div>
    {/if}
  </Card>

  <!-- Mesh -->
  <Card class="span-4" eyebrow="Mesh" title="Extenders">
    {#if !t}
      <Skeleton h="44px" r="10px" />
    {:else if extenders.length === 0}
      <div class="empty">
        <Globe size={18} />
        <span>No SuperWifi extenders are paired with this box.</span>
      </div>
    {:else}
      {#each extenders as e (e.mac)}
        <div class="ext">
          <div class="ext-head">
            <div class="ext-icon" class:ok={e.online}><RadioTower size={17} strokeWidth={2} /></div>
            <div class="ext-name">
              <span class="n">{e.model}</span>
              <span class="mono m">{e.name}</span>
            </div>
            <span class="status" class:ok={e.online}>{e.online ? 'Synced' : e.state || 'Offline'}</span>
          </div>
          <dl class="kvs">
            <KV label="IP address" value={e.ip} mono copyable />
            <KV label="Uplink" value={[e.uplink, e.interface && `via ${e.interface}`].filter(Boolean).join(' ')} />
            <KV label="Bands" value={e.bands.replaceAll(',', ', ')} />
            <KV label="Firmware" value={e.firmware} mono />
            <KV label="Paired since" value={date(e.pairedSince)} />
            <KV label="Last check" value={ago(e.lastCheck, ui.now)} />
          </dl>
        </div>
      {/each}
    {/if}
  </Card>
</div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    gap: 16px;
    padding: 0 32px 32px;
  }
  .grid > :global(.span-12) {
    grid-column: span 12;
  }
  .grid > :global(.span-8) {
    grid-column: span 8;
  }
  .grid > :global(.span-4) {
    grid-column: span 4;
  }
  @media (max-width: 1180px) {
    .grid > :global(.span-8),
    .grid > :global(.span-4) {
      grid-column: span 12;
    }
  }

  .notice {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    border-radius: var(--radius);
    background: var(--warn-soft);
    color: var(--warn);
    font-size: 13px;
  }

  /* Hero */
  :global(.card.hero) {
    overflow: hidden;
    padding: 24px 26px;
  }
  .hero-body {
    position: relative;
    z-index: 1;
    display: grid;
    grid-template-columns: minmax(0, 0.95fr) minmax(0, 1.25fr);
    gap: 28px;
    align-items: center;
  }
  .hero-main {
    min-width: 0;
  }
  .hero-side {
    margin: 0;
    padding: 0 0 0 26px;
    border-left: 1px solid var(--border);
    min-width: 0;
  }
  .pair {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    gap: 22px;
    border-top: 1px solid var(--border);
  }
  .pair > :global(.kv) {
    border-top: 0;
  }
  .hero-side > :global(.kv + .pair),
  .hero-side > :global(.pair + .kv) {
    border-top: 1px solid var(--border);
  }
  .sk-row {
    padding: 10px 0;
  }
  .state {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-top: 10px;
  }
  .sdot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--bad);
    box-shadow: 0 0 0 4px var(--bad-soft);
  }
  .sdot.ok {
    background: var(--ok);
    box-shadow: 0 0 0 4px var(--ok-soft);
    animation: ring 2.6s var(--ease) infinite;
  }
  .state-text {
    font-size: 21px;
    font-weight: 650;
    letter-spacing: -0.02em;
  }
  .ip-label {
    margin-top: 24px;
    font-size: 12px;
    color: var(--text-3);
  }
  .ip {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 2px;
  }
  .ip .mono {
    font-size: 32px;
    font-weight: 600;
    letter-spacing: -0.04em;
    line-height: 1.15;
  }
  .last-error {
    margin-top: 10px;
    font-size: 12px;
    color: var(--text-3);
  }
  .glow {
    position: absolute;
    inset: -40% -10% auto auto;
    width: 60%;
    height: 160%;
    background: radial-gradient(closest-side, var(--bg-glow), transparent);
    pointer-events: none;
  }
  :global(.card.hero.down) .glow {
    background: radial-gradient(closest-side, var(--bad-soft), transparent);
  }

  .chip {
    display: inline-flex;
    align-items: center;
    height: 22px;
    padding: 0 8px;
    border-radius: 6px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    color: var(--text-2);
    font-size: 11.5px;
    font-weight: 500;
    white-space: nowrap;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 5px;
    padding: 3px 0;
  }
  .chips .chip {
    font-size: 11px;
  }
  .muted {
    color: var(--text-3);
  }

  .unreachable {
    display: flex;
    gap: 18px;
    align-items: flex-start;
    padding: 6px 0;
  }
  .u-icon {
    width: 46px;
    height: 46px;
    flex: none;
    border-radius: 12px;
    display: grid;
    place-items: center;
    background: var(--bad-soft);
    color: var(--bad);
  }
  .unreachable h3 {
    margin: 2px 0 6px;
    font-size: 18px;
    font-weight: 620;
    letter-spacing: -0.015em;
  }
  .unreachable p {
    margin: 0 0 14px;
    color: var(--text-2);
    max-width: 560px;
  }
  .btn {
    display: inline-flex;
    align-items: center;
    gap: 7px;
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

  /* Gateway */
  .subtitle {
    margin: -10px 0 16px;
    font-size: 12.5px;
    color: var(--text-3);
  }
  .kvs {
    margin: 12px 0 0;
  }

  /* Tiles */
  .tiles {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 16px;
  }

  /* Throughput */
  .legend {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--text-3);
    margin-left: 10px;
  }
  .legend i {
    width: 8px;
    height: 8px;
    border-radius: 2px;
  }
  .legend i.rx {
    background: var(--rx);
  }
  .legend i.tx {
    background: var(--tx);
  }
  .chart {
    position: relative;
    height: 236px;
    border-radius: 12px;
    overflow: hidden;
  }
  .ghost {
    position: absolute;
    inset: 0;
    opacity: 0.38;
    filter: saturate(0.7);
  }
  .overlay {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    gap: 6px;
    background: radial-gradient(
      ellipse 46% 62% at 50% 50%,
      var(--surface) 0%,
      color-mix(in srgb, var(--surface) 85%, transparent) 55%,
      transparent 100%
    );
  }
  .lock {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: grid;
    place-items: center;
    background: var(--surface-2);
    border: 1px solid var(--border-strong);
    color: var(--text-2);
    margin-bottom: 6px;
  }
  .o-title {
    font-weight: 600;
    font-size: 14.5px;
  }
  .o-sub {
    max-width: 400px;
    font-size: 12.5px;
    color: var(--text-3);
  }
  .overlay .btn {
    margin-top: 12px;
  }
  .overlay.plain {
    background: none;
  }
  .btn.primary {
    background: var(--accent);
    border-color: transparent;
    color: var(--accent-ink);
  }
  .btn.primary:hover {
    background: var(--accent-strong);
  }
  .chart.live {
    height: 250px;
    margin: 0 -6px 0 -4px;
  }
  .now {
    display: flex;
    gap: 18px;
    align-items: baseline;
  }
  .rate {
    display: inline-flex;
    align-items: baseline;
    gap: 5px;
  }
  .rate :global(svg) {
    align-self: center;
  }
  .rate.rx {
    color: var(--rx);
  }
  .rate.tx {
    color: var(--tx);
  }
  .rate .mono {
    font-size: 20px;
    font-weight: 600;
    letter-spacing: -0.03em;
    color: var(--text);
  }
  .rate .u {
    font-size: 12px;
    color: var(--text-3);
  }
  .totals {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
    font-size: 12px;
    color: var(--text-3);
  }
  .totals .mono {
    color: var(--text-2);
  }
  .totals .spacer {
    flex: 1;
  }
  .dot-sep {
    width: 3px;
    height: 3px;
    border-radius: 50%;
    background: var(--text-3);
    margin: 0 4px;
  }
  .chart-error {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;
    padding: 8px 12px;
    border-radius: 9px;
    background: var(--warn-soft);
    color: var(--warn);
    font-size: 12.5px;
  }

  /* Mesh */
  .ext + .ext {
    margin-top: 18px;
    padding-top: 18px;
    border-top: 1px solid var(--border);
  }
  .ext-head {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .ext-icon {
    width: 38px;
    height: 38px;
    border-radius: 11px;
    display: grid;
    place-items: center;
    background: var(--surface-2);
    color: var(--text-3);
  }
  .ext-icon.ok {
    background: var(--ok-soft);
    color: var(--ok);
  }
  .ext-name {
    flex: 1;
    display: flex;
    flex-direction: column;
    line-height: 1.25;
    min-width: 0;
  }
  .ext-name .n {
    font-weight: 600;
  }
  .ext-name .m {
    font-size: 11.5px;
    color: var(--text-3);
  }
  .status {
    font-size: 11.5px;
    font-weight: 600;
    padding: 3px 9px;
    border-radius: 999px;
    background: var(--bad-soft);
    color: var(--bad);
  }
  .status.ok {
    background: var(--ok-soft);
    color: var(--ok);
  }
  .empty {
    display: flex;
    gap: 10px;
    align-items: center;
    color: var(--text-3);
    font-size: 13px;
  }

  @keyframes ring {
    0% {
      box-shadow: 0 0 0 0 color-mix(in srgb, var(--ok) 50%, transparent);
    }
    70% {
      box-shadow: 0 0 0 9px transparent;
    }
    100% {
      box-shadow: 0 0 0 0 transparent;
    }
  }
</style>
