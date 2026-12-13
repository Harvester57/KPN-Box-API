import {
  GetAppInfo,
  GetAuth,
  GetInventory,
  GetLive,
  GetSecurity,
  GetTier1,
  GetWifi,
  RefreshInventory,
  RefreshPage,
  RefreshTier1,
  SetRoute,
  SetVisible,
  SignIn,
  SignOut,
} from '../../wailsjs/go/main/App'
import type { main } from '../../wailsjs/go/models'
import { ClipboardSetText, EventsOn } from '../../wailsjs/runtime/runtime'

export type Route = 'dashboard' | 'devices' | 'wifi' | 'security' | 'settings'
export type Theme = 'dark' | 'light'

const THEME_KEY = 'kpnbox.theme'

export const ui = $state({
  route: 'dashboard' as Route,
  theme: ((localStorage.getItem(THEME_KEY) as Theme | null) ?? 'dark') as Theme,
  /** Ticks every second so relative times stay fresh. */
  now: Date.now(),
  refreshing: false,
  signInOpen: false,
})

export const data = $state({
  info: null as main.AppInfo | null,
  tier1: null as main.Tier1View | null,
  auth: null as main.AuthView | null,
  live: null as main.LiveView | null,
  inventory: null as main.InventoryView | null,
  wifi: null as main.WifiView | null,
  security: null as main.SecurityView | null,
})

/** True once a password is in use (stored or entered). */
export function signedIn(): boolean {
  return data.auth?.state === 'signedIn'
}

let started = false

export function start(): void {
  if (started) return
  started = true
  applyTheme(ui.theme)

  GetAppInfo().then((i) => {
    data.info = i
  })
  GetTier1().then((v) => {
    if (v && !data.tier1) data.tier1 = v
  })
  GetAuth().then((a) => {
    data.auth = a
  })
  GetLive().then((l) => {
    if (l && !data.live) data.live = l
  })
  GetInventory().then((v) => {
    if (v && !data.inventory) data.inventory = v
  })

  EventsOn('tier1:update', (v: main.Tier1View) => {
    data.tier1 = v
    ui.refreshing = false
  })
  GetWifi().then((v) => {
    if (v && !data.wifi) data.wifi = v
  })
  GetSecurity().then((v) => {
    if (v && !data.security) data.security = v
  })

  EventsOn('auth:update', (a: main.AuthView) => {
    data.auth = a
    if (a.state !== 'signedIn' && a.state !== 'checking') {
      clearAuthed()
    }
  })
  EventsOn('wifi:update', (v: main.WifiView) => {
    data.wifi = v
    ui.refreshing = false
  })
  EventsOn('security:update', (v: main.SecurityView) => {
    data.security = v
    ui.refreshing = false
  })
  SetRoute(ui.route)
  EventsOn('live:update', (l: main.LiveView) => {
    data.live = l
  })
  EventsOn('inventory:update', (v: main.InventoryView) => {
    data.inventory = v
    ui.refreshing = false
  })

  const report = () => SetVisible(document.visibilityState === 'visible')
  document.addEventListener('visibilitychange', report)
  report()

  setInterval(() => {
    ui.now = Date.now()
  }, 1000)
}

export async function refresh(): Promise<void> {
  if (ui.refreshing) return
  ui.refreshing = true
  await RefreshTier1()
  if (ui.route === 'devices' && signedIn()) await RefreshInventory()
  if ((ui.route === 'wifi' || ui.route === 'security') && signedIn()) await RefreshPage()
  // The events normally clear the flag; this is a safety net if the box never answers.
  setTimeout(() => {
    ui.refreshing = false
  }, 12000)
}

export async function signIn(password: string, remember: boolean): Promise<main.AuthView> {
  const a = await SignIn(password, remember)
  data.auth = a
  if (a.state === 'signedIn') ui.signInOpen = false
  return a
}

export async function signOut(forget: boolean): Promise<void> {
  data.auth = await SignOut(forget)
  clearAuthed()
}

function clearAuthed(): void {
  data.live = null
  data.inventory = null
  data.wifi = null
  data.security = null
}

export function openSignIn(): void {
  ui.signInOpen = true
}

export function navigate(route: Route): void {
  ui.route = route
  SetRoute(route)
  if (route === 'devices' && signedIn()) RefreshInventory()
}

export function toggleTheme(): void {
  ui.theme = ui.theme === 'dark' ? 'light' : 'dark'
  localStorage.setItem(THEME_KEY, ui.theme)
  applyTheme(ui.theme)
}

function applyTheme(t: Theme): void {
  document.documentElement.dataset.theme = t
}

export async function copy(text: string): Promise<boolean> {
  try {
    return await ClipboardSetText(text)
  } catch {
    await navigator.clipboard.writeText(text)
    return true
  }
}
