<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    eyebrow = '',
    title = '',
    class: klass = '',
    actions,
    children,
  }: {
    eyebrow?: string
    title?: string
    class?: string
    actions?: Snippet
    children: Snippet
  } = $props()
</script>

<section class="card {klass}">
  {#if eyebrow || title || actions}
    <div class="head">
      <div>
        {#if eyebrow}<div class="eyebrow">{eyebrow}</div>{/if}
        {#if title}<h2>{title}</h2>{/if}
      </div>
      {#if actions}<div class="actions">{@render actions()}</div>{/if}
    </div>
  {/if}
  {@render children()}
</section>

<style>
  .card {
    position: relative;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-card);
    padding: 20px 22px;
    min-width: 0;
    transition: border-color 0.2s var(--ease);
  }
  .card:hover {
    border-color: var(--border-strong);
  }
  .head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 16px;
  }
  h2 {
    margin: 4px 0 0;
    font-size: 17px;
    font-weight: 620;
    letter-spacing: -0.015em;
  }
  .actions {
    display: flex;
    gap: 6px;
    align-items: center;
  }
</style>
