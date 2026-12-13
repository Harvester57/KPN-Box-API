<script lang="ts">
  import uPlot from 'uplot'
  import type { main } from '../../wailsjs/go/models'
  import { bitrate, bitrateShort } from '../lib/format'
  import { ui } from '../lib/state.svelte'

  let { series }: { series: main.SeriesView } = $props()

  const WINDOW_S = 600

  let host: HTMLDivElement | undefined = $state()
  let plot: uPlot | undefined
  let hover = $state<{ t: number; rx: number | null; tx: number | null; left: number } | null>(null)

  function cssVar(name: string): string {
    return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  }

  function gradient(u: uPlot, color: string): CanvasGradient {
    const g = u.ctx.createLinearGradient(0, u.bbox.top, 0, u.bbox.top + u.bbox.height)
    g.addColorStop(0, color + '55')
    g.addColorStop(1, color + '00')
    return g
  }

  function columns(s: main.SeriesView): uPlot.AlignedData {
    return [s.t, s.rx as (number | null)[], s.tx as (number | null)[]]
  }

  function build(width: number, height: number) {
    plot?.destroy()
    if (!host) return
    const rx = cssVar('--rx')
    const tx = cssVar('--tx')
    const axisText = cssVar('--text-3')
    const grid = cssVar('--border')
    const font = '11px "Inter Variable", "Segoe UI", sans-serif'
    const opts: uPlot.Options = {
      width,
      height,
      padding: [10, 6, 0, 0],
      legend: { show: false },
      cursor: {
        points: { size: 7, width: 2 },
        y: false,
        drag: { x: false, y: false },
      },
      scales: {
        // Always show the full 10-minute window ending at the newest sample, so
        // a fresh history grows in from the right instead of being stretched.
        x: { time: true, range: (_u, _min, max) => [max - WINDOW_S, max] },
        y: { range: (_u, _min, max) => [0, Math.max(max * 1.15, 1e6)] },
      },
      axes: [
        {
          stroke: axisText,
          font,
          grid: { show: false },
          ticks: { show: false },
          space: 70,
          values: (_u, splits) =>
            splits.map((s) => new Date(s * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })),
        },
        {
          stroke: axisText,
          font,
          size: 46,
          gap: 6,
          grid: { stroke: grid, width: 1, dash: [3, 5] },
          ticks: { show: false },
          space: 38,
          values: (_u, splits) => splits.map((v) => bitrateShort(v)),
        },
      ],
      series: [
        {},
        {
          label: 'Download',
          stroke: rx,
          width: 2,
          fill: (u) => gradient(u, rx),
          paths: uPlot.paths.spline!(),
          points: { show: false },
          spanGaps: false,
        },
        {
          label: 'Upload',
          stroke: tx,
          width: 2,
          fill: (u) => gradient(u, tx),
          paths: uPlot.paths.spline!(),
          points: { show: false },
          spanGaps: false,
        },
      ],
      hooks: {
        setCursor: [
          (u) => {
            const i = u.cursor.idx
            if (i == null || u.cursor.left == null || u.cursor.left < 0) {
              hover = null
              return
            }
            hover = {
              t: u.data[0][i],
              rx: (u.data[1][i] as number | null) ?? null,
              tx: (u.data[2][i] as number | null) ?? null,
              left: u.cursor.left + u.bbox.left / devicePixelRatio,
            }
          },
        ],
      },
    }
    plot = new uPlot(opts, columns(series), host)
  }

  // Rebuild on size or theme change; update data in place otherwise.
  $effect(() => {
    if (!host) return
    void ui.theme
    const ro = new ResizeObserver(([e]) => {
      const { width, height } = e.contentRect
      if (width > 0 && height > 0) build(Math.floor(width), Math.floor(height))
    })
    ro.observe(host)
    return () => {
      ro.disconnect()
      plot?.destroy()
      plot = undefined
    }
  })

  $effect(() => {
    const d = columns(series)
    plot?.setData(d)
  })

  function fmt(v: number | null): string {
    if (v == null) return '-'
    const [n, u] = bitrate(v)
    return `${n} ${u}`
  }
</script>

<div class="wrap">
  <div class="plot" bind:this={host}></div>
  {#if hover}
    <div class="tip" style:left="{hover.left}px">
      <div class="tt">{new Date(hover.t * 1000).toLocaleTimeString()}</div>
      <div><i class="rx"></i>{fmt(hover.rx)}</div>
      <div><i class="tx"></i>{fmt(hover.tx)}</div>
    </div>
  {/if}
  {#if series.t.length < 2}
    <div class="empty">Collecting samples...</div>
  {/if}
</div>

<style>
  .wrap {
    position: relative;
    width: 100%;
    height: 100%;
  }
  .plot {
    position: absolute;
    inset: 0;
  }
  .plot :global(.u-over) {
    cursor: crosshair;
  }
  .plot :global(.u-cursor-x) {
    border-right: 1px dashed var(--border-strong);
  }
  .tip {
    position: absolute;
    top: 8px;
    transform: translateX(-50%);
    pointer-events: none;
    padding: 7px 10px;
    border-radius: 9px;
    background: var(--surface-3);
    border: 1px solid var(--border-strong);
    box-shadow: var(--shadow-pop);
    font-family: var(--font-mono);
    font-size: 11.5px;
    white-space: nowrap;
    z-index: 2;
  }
  .tip div {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .tt {
    color: var(--text-3);
    margin-bottom: 3px;
  }
  .tip i {
    width: 7px;
    height: 7px;
    border-radius: 2px;
  }
  .tip i.rx {
    background: var(--rx);
  }
  .tip i.tx {
    background: var(--tx);
  }
  .empty {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    color: var(--text-3);
    font-size: 12.5px;
  }
</style>
