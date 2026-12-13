import type { main } from '../../wailsjs/go/models'

export type ConfirmRequest = {
  title: string
  body: string[]
  confirmLabel: string
  danger?: boolean
  /** A word the user must type before the confirm button works. */
  typeToConfirm?: string
}

type Pending = ConfirmRequest & { resolve: (ok: boolean) => void }

export type Toast = { id: number; ok: boolean; title: string; message: string }

export const changes = $state({
  pending: null as Pending | null,
  /** Keys of switches with a change in flight, so they show a spinner. */
  busy: {} as Record<string, boolean>,
  toasts: [] as Toast[],
})

/** Ask the user to confirm a change. Resolves false on cancel. */
export function confirm(req: ConfirmRequest): Promise<boolean> {
  return new Promise((resolve) => {
    changes.pending = { ...req, resolve }
  })
}

export function answer(ok: boolean): void {
  const p = changes.pending
  changes.pending = null
  p?.resolve(ok)
}

let nextId = 1

export function toast(ok: boolean, title: string, message: string): void {
  const id = nextId++
  changes.toasts = [...changes.toasts, { id, ok, title, message }]
  setTimeout(() => dismiss(id), ok ? 6000 : 12000)
}

export function dismiss(id: number): void {
  changes.toasts = changes.toasts.filter((t) => t.id !== id)
}

/**
 * Confirm, run a change and report it. key marks the control busy meanwhile.
 * Returns whether the box confirmed the new value.
 */
export async function applyChange(
  key: string,
  req: ConfirmRequest,
  run: () => Promise<main.WriteResult>,
  done: string,
): Promise<boolean> {
  if (changes.busy[key]) return false
  if (!(await confirm(req))) return false
  changes.busy = { ...changes.busy, [key]: true }
  try {
    const r = await run()
    const secs = r.seconds > 2 ? ` (${r.seconds} s)` : ''
    toast(r.ok, r.ok ? done : r.sent ? 'Not confirmed' : 'Not changed', r.ok ? r.message + secs : r.message)
    return r.ok
  } catch (e) {
    toast(false, 'Change failed', String(e))
    return false
  } finally {
    const b = { ...changes.busy }
    delete b[key]
    changes.busy = b
  }
}
