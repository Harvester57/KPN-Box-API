<script lang="ts">
  // Decorative placeholder for the live throughput chart while it is locked.
  const W = 800
  const H = 220

  function wave(seed: number, base: number, amp: number): string {
    const pts: [number, number][] = []
    for (let i = 0; i <= 40; i++) {
      const x = (i / 40) * W
      const y =
        base +
        Math.sin(i * 0.55 + seed) * amp * 0.55 +
        Math.sin(i * 1.7 + seed * 2.1) * amp * 0.3 +
        Math.sin(i * 0.21 + seed * 0.4) * amp * 0.45
      pts.push([x, y])
    }
    let d = `M ${pts[0][0]} ${pts[0][1]}`
    for (let i = 1; i < pts.length; i++) {
      const [px, py] = pts[i - 1]
      const [x, y] = pts[i]
      const cx = (px + x) / 2
      d += ` C ${cx} ${py}, ${cx} ${y}, ${x} ${y}`
    }
    return d
  }

  const rx = wave(1.3, 112, 52)
  const tx = wave(4.1, 168, 22)
</script>

<svg viewBox="0 0 {W} {H}" preserveAspectRatio="none" aria-hidden="true">
  <defs>
    <linearGradient id="g-rx" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="var(--rx)" stop-opacity="0.35" />
      <stop offset="1" stop-color="var(--rx)" stop-opacity="0" />
    </linearGradient>
    <linearGradient id="g-tx" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0" stop-color="var(--tx)" stop-opacity="0.3" />
      <stop offset="1" stop-color="var(--tx)" stop-opacity="0" />
    </linearGradient>
  </defs>
  {#each [0.25, 0.5, 0.75] as f (f)}
    <line x1="0" x2={W} y1={H * f} y2={H * f} class="grid" />
  {/each}
  <path d="{rx} L {W} {H} L 0 {H} Z" fill="url(#g-rx)" />
  <path d={rx} class="line rx" />
  <path d="{tx} L {W} {H} L 0 {H} Z" fill="url(#g-tx)" />
  <path d={tx} class="line tx" />
</svg>

<style>
  svg {
    width: 100%;
    height: 100%;
    display: block;
  }
  .grid {
    stroke: var(--border);
    stroke-dasharray: 3 5;
  }
  .line {
    fill: none;
    stroke-width: 2;
    vector-effect: non-scaling-stroke;
  }
  .rx {
    stroke: var(--rx);
  }
  .tx {
    stroke: var(--tx);
  }
</style>
