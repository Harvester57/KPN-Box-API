<script lang="ts">
  import type { main } from '../../wailsjs/go/models'

  let { leds }: { leds: main.LEDView[] } = $props()
</script>

<div class="panel" aria-label="Front-panel LEDs">
  {#each leds as led (led.name)}
    <div class="led" title="{led.name}: {led.color}{led.blinking ? ', blinking' : ''}">
      <span
        class="lamp {led.color}"
        class:blink={led.blinking}
        style:--level={Math.max(0.35, (led.brightness || 255) / 255)}
      ></span>
      <span class="name">{led.name}</span>
    </div>
  {/each}
</div>

<style>
  .panel {
    display: flex;
    justify-content: space-between;
    gap: 6px;
    padding: 14px 16px 11px;
    border-radius: 12px;
    background: linear-gradient(180deg, var(--surface-2), var(--surface));
    border: 1px solid var(--border);
    box-shadow: 0 1px 0 rgba(255, 255, 255, 0.03) inset;
  }
  .led {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
  }
  .lamp {
    --c: var(--led-off);
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--c);
    opacity: var(--level);
  }
  .lamp:not(.off) {
    box-shadow:
      0 0 0 2px color-mix(in srgb, var(--c) 18%, transparent),
      0 0 12px 1px color-mix(in srgb, var(--c) 70%, transparent);
  }
  .lamp.green {
    --c: var(--led-green);
  }
  .lamp.red {
    --c: var(--led-red);
  }
  .lamp.amber {
    --c: var(--led-amber);
  }
  .lamp.blue {
    --c: var(--led-blue);
  }
  .lamp.white {
    --c: var(--led-white);
  }
  .lamp.blink {
    animation: blink 1.1s steps(2, jump-none) infinite;
  }
  .name {
    font-size: 11px;
    color: var(--text-3);
    font-weight: 500;
  }
  @keyframes blink {
    50% {
      opacity: 0.15;
    }
  }
</style>
