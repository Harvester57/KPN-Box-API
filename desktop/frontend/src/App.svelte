<script lang="ts">
  import { onMount } from 'svelte'
  import MonitorSmartphone from '@lucide/svelte/icons/monitor-smartphone'
  import Wifi from '@lucide/svelte/icons/wifi'
  import ShieldCheck from '@lucide/svelte/icons/shield-check'

  import Sidebar from './components/Sidebar.svelte'
  import Header from './components/Header.svelte'
  import SignInDialog from './components/SignInDialog.svelte'
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import Toasts from './components/Toasts.svelte'
  import Dashboard from './pages/Dashboard.svelte'
  import Devices from './pages/Devices.svelte'
  import WifiPage from './pages/WifiPage.svelte'
  import SecurityPage from './pages/SecurityPage.svelte'
  import LockedPage from './pages/LockedPage.svelte'
  import SettingsPage from './pages/SettingsPage.svelte'
  import { data, signedIn, start, ui } from './lib/state.svelte'

  onMount(start)

  const titles = {
    dashboard: { title: 'Dashboard', subtitle: '' },
    devices: { title: 'Devices', subtitle: 'Clients and DHCP' },
    wifi: { title: 'Wi-Fi & mesh', subtitle: 'Radios, networks and extenders' },
    security: { title: 'Security', subtitle: 'Firewall, DMZ and open ports' },
    settings: { title: 'Settings', subtitle: '' },
  } as const

  const head = $derived(titles[ui.route])
  const subtitle = $derived(
    ui.route === 'dashboard' && data.tier1?.gateway.firmware
      ? `${data.tier1.gateway.name} / ${data.tier1.gateway.firmware}`
      : head.subtitle,
  )
</script>

<div class="app">
  <Sidebar />
  <main>
    <div class="bg-glow" aria-hidden="true"></div>
    <Header title={head.title} {subtitle} />
    <div class="scroll">
      {#key ui.route}
        {#if ui.route === 'dashboard'}
          <Dashboard />
        {:else if ui.route === 'devices'}
          {#if signedIn()}
            <Devices />
          {:else}
            <LockedPage
              icon={MonitorSmartphone}
              title="Devices"
              description="Everything connected to your network, wired and wireless, with live signal and link speed."
              features={[
                'Active and inactive clients, filterable by Wi-Fi, wired, SuperWifi and offline',
                'Signal strength, negotiated link rate and IP address per client',
                'DHCP leases for the home and guest networks, plus reserved addresses',
              ]}
            />
          {/if}
        {:else if ui.route === 'wifi'}
          {#if signedIn()}
            <WifiPage />
          {:else}
            <LockedPage
              icon={Wifi}
              title="Wi-Fi & mesh"
              description="Your wireless networks and the SuperWifi extenders that carry them."
              features={[
                'Main and guest Wi-Fi: names, security, bands and clients',
                'Channel, width, standard, noise and load per radio',
                'Extender health: firmware, uptime, memory, clients and lights',
              ]}
            />
          {/if}
        {:else if ui.route === 'security'}
          {#if signedIn()}
            <SecurityPage />
          {:else}
            <LockedPage
              icon={ShieldCheck}
              title="Security"
              description="What the internet can reach on your network."
              features={[
                'Firewall level, DMZ, UPnP and whether the box answers pings',
                'IPv4 port forwards with the device each one points to',
                'Ports opened by devices through UPnP, and open IPv6 ports',
              ]}
            />
          {/if}
        {:else}
          <SettingsPage />
        {/if}
      {/key}
    </div>
  </main>
</div>
<SignInDialog />
<ConfirmDialog />
<Toasts />

<style>
  .app {
    display: flex;
    height: 100vh;
    overflow: hidden;
  }
  main {
    position: relative;
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  .bg-glow {
    position: absolute;
    top: -220px;
    left: 18%;
    width: 760px;
    height: 460px;
    background: radial-gradient(closest-side, var(--bg-glow), transparent);
    pointer-events: none;
  }
  main > :global(header) {
    position: relative;
  }
  .scroll {
    position: relative;
    flex: 1;
    overflow-y: auto;
    overflow-x: hidden;
  }
</style>
