<script>
  import Icon from "./Icon.svelte";
  import { t } from "../lib/stores/i18n.svelte.js";

  const {
    value = null,
    presets = ["#fef08a", "#bbf7d0", "#bfdbfe", "#fecaca", "#fed7aa", "#e2e8f0"],
    onSelect,
    onRemove = null,
  } = $props();
</script>

<div class="color-picker-inline">
  {#each presets as preset}
    <button
      type="button"
      class="color-preset"
      class:active={value === preset}
      style="background: {preset}"
      onclick={() => onSelect(preset)}
      title={preset}
    ></button>
  {/each}
  <label class="color-custom" title={t('theme_accent_custom')}>
    <input type="color" value={value || "#fef08a"} oninput={(e) => onSelect(e.target.value)} />
    <Icon name="font-size" size={14} />
  </label>
  {#if onRemove}
    <button type="button" class="color-remove" onclick={onRemove} title={t('highlight_remove')}>
      <Icon name="close" size={14} />
    </button>
  {/if}
</div>

<style>
  .color-picker-inline {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 6px 8px;
  }

  .color-preset {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    border: 2px solid transparent;
    cursor: pointer;
    padding: 0;
    transition: all var(--transition-fast);
    flex-shrink: 0;
  }

  .color-preset:hover {
    transform: scale(1.15);
  }

  .color-preset.active {
    border-color: var(--text);
    box-shadow: 0 0 0 2px var(--bg), 0 0 0 4px var(--text);
  }

  .color-custom {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    border: 1px solid var(--border);
    cursor: pointer;
    position: relative;
    overflow: hidden;
    color: var(--text-tertiary);
    transition: all var(--transition-fast);
    flex-shrink: 0;
  }

  .color-custom:hover {
    border-color: var(--border-hover);
    color: var(--text);
  }

  .color-custom input[type="color"] {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
    width: 100%;
    height: 100%;
  }

  .color-remove {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    border: 1px solid var(--border);
    background: none;
    cursor: pointer;
    color: var(--text-tertiary);
    padding: 0;
    flex-shrink: 0;
    transition: all var(--transition-fast);
  }

  .color-remove:hover {
    border-color: var(--danger);
    color: var(--danger);
    background: var(--danger-subtle, rgba(229, 72, 77, 0.08));
  }
</style>
