<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<script>
  import Icon from "./Icon.svelte";
  import { t } from "../lib/stores/i18n.svelte.js";

  const { href, title, coords, onEdit, onRemove, onClose } = $props();

  let tooltipEl = $state(null);

  const displayUrl = $derived(href.length > 40 ? href.slice(0, 37) + "\u2026" : href);

  // Close on click outside
  $effect(() => {
    if (!tooltipEl) return;
    function onClick(e) {
      if (!tooltipEl.contains(e.target)) onClose();
    }
    function onKeydown(e) {
      if (e.key === "Escape") onClose();
    }
    // Delay to avoid closing immediately from the same click that opened it
    const timer = setTimeout(() => {
      document.addEventListener("mousedown", onClick);
      document.addEventListener("keydown", onKeydown);
    }, 0);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("mousedown", onClick);
      document.removeEventListener("keydown", onKeydown);
    };
  });

  // Position adjustment to stay in viewport
  const style = $derived.by(() => {
    let top = coords.top + 4;
    let left = coords.left;
    // Clamp left to not overflow right edge (assume ~280px width)
    const maxLeft = window.innerWidth - 290;
    if (left > maxLeft) left = maxLeft;
    if (left < 4) left = 4;
    return `top: ${top}px; left: ${left}px;`;
  });
</script>

<div class="link-tooltip" bind:this={tooltipEl} style={style}>
  <a class="link-tooltip-url" href={href} target="_blank" rel="noopener noreferrer" title={href}>
    {displayUrl}
  </a>
  <button class="link-tooltip-btn" title={t('link_edit')} onclick={onEdit}>
    <Icon name="pencil-line" size={16} />
  </button>
  <button class="link-tooltip-btn" title={t('link_remove')} onclick={onRemove}>
    <Icon name="link-unlink" size={16} />
  </button>
</div>

<style>
  .link-tooltip {
    position: fixed;
    z-index: 1000;
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 8px;
    background: var(--bg-primary, #fff);
    border: 1px solid var(--border-color, #ddd);
    border-radius: 6px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
    font-size: 13px;
    max-width: 280px;
  }

  .link-tooltip-url {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--accent-color, #4a90d9);
    text-decoration: none;
    min-width: 0;
    flex: 1;
  }

  .link-tooltip-url:hover {
    text-decoration: underline;
  }

  .link-tooltip-btn {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border: none;
    background: none;
    border-radius: 4px;
    cursor: pointer;
    color: var(--text-secondary, #666);
  }

  .link-tooltip-btn:hover {
    background: var(--bg-hover, #f0f0f0);
    color: var(--text-primary, #333);
  }
</style>
