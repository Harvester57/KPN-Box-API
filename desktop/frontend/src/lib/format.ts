/** "just now", "12s ago", "4 min ago", "2 h ago", "3 days ago". */
export function ago(iso: string | undefined, now: number): string {
  if (!iso) return ''
  const t = Date.parse(iso)
  if (Number.isNaN(t)) return ''
  const s = Math.max(0, Math.round((now - t) / 1000))
  if (s < 5) return 'just now'
  if (s < 60) return `${s}s ago`
  const m = Math.round(s / 60)
  if (m < 60) return `${m} min ago`
  const h = Math.round(m / 60)
  if (h < 48) return `${h} h ago`
  const d = Math.round(h / 24)
  if (d < 60) return `${d} days ago`
  const mo = Math.round(d / 30)
  return `${mo} months ago`
}

/** Calendar date such as "22 Nov 2026"; empty for missing or zero timestamps. */
export function date(iso: string | undefined): string {
  if (!iso || iso.startsWith('0001-')) return ''
  const t = new Date(iso)
  if (Number.isNaN(t.getTime())) return ''
  return t.toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
}

/** Bits per second as "84.2 Mbit/s". Returns [value, unit] for split rendering. */
export function bitrate(bps: number): [string, string] {
  const units: [number, string][] = [
    [1e9, 'Gbit/s'],
    [1e6, 'Mbit/s'],
    [1e3, 'kbit/s'],
  ]
  for (const [f, u] of units) {
    if (bps >= f) {
      const v = bps / f
      return [v >= 100 ? v.toFixed(0) : v >= 10 ? v.toFixed(1) : v.toFixed(2), u]
    }
  }
  return [bps.toFixed(0), 'bit/s']
}

/** Short axis label: "120M", "4.5k". */
export function bitrateShort(bps: number): string {
  if (bps >= 1e9) return `${+(bps / 1e9).toFixed(1)}G`
  if (bps >= 1e6) return `${+(bps / 1e6).toFixed(1)}M`
  if (bps >= 1e3) return `${+(bps / 1e3).toFixed(0)}k`
  return `${bps.toFixed(0)}`
}

/** Bytes as "1.96 TB". */
export function bytes(n: number): string {
  const units = ['B', 'kB', 'MB', 'GB', 'TB', 'PB']
  let i = 0
  while (n >= 1000 && i < units.length - 1) {
    n /= 1000
    i++
  }
  return `${n >= 100 || i === 0 ? n.toFixed(0) : n.toFixed(n >= 10 ? 1 : 2)} ${units[i]}`
}

/** Link rate in kbit/s as "130 Mbit/s". */
export function linkRate(kbps: number): string {
  if (!kbps) return ''
  const [v, u] = bitrate(kbps * 1000)
  return `${v} ${u}`
}

/** Seconds as "15d 4h", "4h 12m", "12m 5s". */
export function duration(s: number): string {
  s = Math.max(0, Math.floor(s))
  const d = Math.floor(s / 86400)
  const h = Math.floor((s % 86400) / 3600)
  const m = Math.floor((s % 3600) / 60)
  if (d > 0) return `${d}d ${h}h`
  if (h > 0) return `${h}h ${m}m`
  return `${m}m ${s % 60}s`
}

/** "ethernet" -> "Ethernet", "ppp" -> "PPPoE". */
export function linkLabel(linkType: string, protocol: string): string {
  const link = linkType ? linkType[0].toUpperCase() + linkType.slice(1) : ''
  const proto = protocol.toLowerCase() === 'ppp' ? 'PPPoE' : protocol.toUpperCase()
  return [link, proto].filter(Boolean).join(' / ')
}
