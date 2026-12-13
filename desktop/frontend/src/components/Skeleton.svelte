<script lang="ts">
  let { w = '100%', h = '14px', r = '6px' }: { w?: string; h?: string; r?: string } = $props()
</script>

<span class="sk" style:width={w} style:height={h} style:border-radius={r}></span>

<style>
  .sk {
    display: block;
    background: linear-gradient(90deg, var(--surface-2) 0%, var(--surface-3) 45%, var(--surface-2) 90%);
    background-size: 200% 100%;
    animation: shimmer 1.4s ease-in-out infinite;
  }
  @keyframes shimmer {
    from {
      background-position: 120% 0;
    }
    to {
      background-position: -80% 0;
    }
  }
</style>
