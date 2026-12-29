<script>
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';
  import ColorPickerInline from './ColorPickerInline.svelte';
  import MediaPickerDialog from './MediaPickerDialog.svelte';

  const { attrs, onSave, onCancel, onRemove } = $props();

  let bgColor = $state(attrs.bgColor || "#f0f4f8");
  let textColor = $state(attrs.textColor || null);
  let borderColor = $state(attrs.borderColor || null);
  let bgImage = $state(attrs.bgImage || null);

  // Parse gradient from linear-gradient(to right, #aaa, #bbb)
  function parseGradient(g) {
    if (!g) return { enabled: false, dir: "to right", color1: "#667eea", color2: "#764ba2" };
    const m = g.match(/linear-gradient\(([^,]+),\s*([^,]+),\s*([^)]+)\)/);
    if (!m) return { enabled: false, dir: "to right", color1: "#667eea", color2: "#764ba2" };
    return { enabled: true, dir: m[1].trim(), color1: m[2].trim(), color2: m[3].trim() };
  }

  const initGrad = parseGradient(attrs.gradient);
  let gradientEnabled = $state(initGrad.enabled);
  let gradientDir = $state(initGrad.dir);
  let gradientColor1 = $state(initGrad.color1);
  let gradientColor2 = $state(initGrad.color2);

  let showMediaPicker = $state(false);

  const directions = [
    { value: "to right", label: "\u2192" },
    { value: "to bottom", label: "\u2193" },
    { value: "to bottom right", label: "\u2198" },
    { value: "to top right", label: "\u2197" },
  ];

  function buildGradient() {
    if (!gradientEnabled) return null;
    return `linear-gradient(${gradientDir}, ${gradientColor1}, ${gradientColor2})`;
  }

  function previewStyle() {
    const parts = [];
    if (bgColor) parts.push(`background-color: ${bgColor}`);
    if (textColor) parts.push(`color: ${textColor}`);
    if (borderColor) parts.push(`border-left: 3px solid ${borderColor}`);
    const bgImages = [];
    const grad = buildGradient();
    if (grad) bgImages.push(grad);
    if (bgImage) bgImages.push(`url(${bgImage})`);
    if (bgImages.length) {
      parts.push(`background-image: ${bgImages.join(", ")}`);
      if (bgImage) {
        parts.push("background-size: cover");
        parts.push("background-position: center");
      }
    }
    return parts.join("; ");
  }

  function handleSave() {
    onSave({
      bgColor,
      textColor,
      borderColor,
      bgImage,
      gradient: buildGradient(),
    });
  }

  function handleMediaSelect(src) {
    bgImage = src;
    showMediaPicker = false;
  }

  function handleKeydown(e) {
    if (e.key === 'Escape') onCancel();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={onCancel}>
  <div class="dialog callout-editor-dialog" onclick={(e) => e.stopPropagation()}>
    <h2>{t('callout_edit')}</h2>

    <!-- Preview -->
    <div class="callout-preview" style={previewStyle()}>
      <p>{t('callout')}</p>
    </div>

    <!-- Colors -->
    <div class="callout-editor-section">
      <div class="callout-color-row">
        <span class="callout-color-label">{t('callout_bg')}</span>
        <ColorPickerInline
          value={bgColor}
          presets={["#f0f4f8", "#fef3c7", "#dcfce7", "#dbeafe", "#fce7f3", "#f3e8ff"]}
          onSelect={(c) => { bgColor = c; }}
        />
      </div>
      <div class="callout-color-row">
        <span class="callout-color-label">{t('callout_text_color')}</span>
        <ColorPickerInline
          value={textColor}
          presets={["#1e293b", "#991b1b", "#166534", "#1e40af", "#7c2d12", "#6b21a8"]}
          onSelect={(c) => { textColor = c; }}
          onRemove={() => { textColor = null; }}
        />
      </div>
      <div class="callout-color-row">
        <span class="callout-color-label">{t('callout_border')}</span>
        <ColorPickerInline
          value={borderColor}
          presets={["#94a3b8", "#f59e0b", "#22c55e", "#3b82f6", "#ec4899", "#a855f7"]}
          onSelect={(c) => { borderColor = c; }}
          onRemove={() => { borderColor = null; }}
        />
      </div>
    </div>

    <!-- Background image -->
    <div class="callout-editor-section">
      <h3>{t('callout_bg_image')}</h3>
      {#if bgImage}
        <div class="callout-bgimage-preview">
          <img src={bgImage} alt="" />
          <button class="btn btn-small" onclick={() => { bgImage = null; }}>
            <Icon name="close" size={14} /> {t('delete')}
          </button>
        </div>
      {/if}
      <button class="btn btn-small" onclick={() => { showMediaPicker = true; }}>
        <Icon name="image" size={14} /> {t('callout_choose_image')}
      </button>
    </div>

    <!-- Gradient -->
    <div class="callout-editor-section">
      <h3>
        <label class="callout-toggle">
          <input type="checkbox" bind:checked={gradientEnabled} />
          {t('callout_gradient')}
        </label>
      </h3>
      {#if gradientEnabled}
        <div class="callout-gradient-controls">
          <div class="callout-color-row">
            <span class="callout-color-label">{t('callout_gradient_start')}</span>
            <input type="color" value={gradientColor1} oninput={(e) => { gradientColor1 = e.target.value; }} />
          </div>
          <div class="callout-color-row">
            <span class="callout-color-label">{t('callout_gradient_end')}</span>
            <input type="color" value={gradientColor2} oninput={(e) => { gradientColor2 = e.target.value; }} />
          </div>
          <div class="callout-color-row">
            <span class="callout-color-label">{t('callout_gradient_direction')}</span>
            <div class="callout-direction-btns">
              {#each directions as d}
                <button
                  type="button"
                  class="direction-btn"
                  class:active={gradientDir === d.value}
                  onclick={() => { gradientDir = d.value; }}
                  title={d.value}
                >{d.label}</button>
              {/each}
            </div>
          </div>
        </div>
      {/if}
    </div>

    <!-- Actions -->
    <div class="dialog-actions">
      {#if onRemove}
        <button class="btn btn-danger-ghost" onclick={onRemove}>
          <Icon name="close" size={14} /> {t('callout')}
        </button>
        <div style="flex: 1"></div>
      {/if}
      <button class="btn" onclick={onCancel}>{t('cancel')}</button>
      <button class="btn btn-primary" onclick={handleSave}>{t('save')}</button>
    </div>
  </div>
</div>

{#if showMediaPicker}
  <MediaPickerDialog
    onSelect={handleMediaSelect}
    onCancel={() => { showMediaPicker = false; }}
  />
{/if}

<style>
  .callout-editor-dialog {
    max-width: 520px;
    width: 90vw;
    max-height: 85vh;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }

  .callout-preview {
    padding: 16px 20px;
    border-radius: var(--radius-lg);
    margin-bottom: 16px;
    min-height: 3em;
    font-size: var(--font-size-sm);
  }

  .callout-preview p {
    margin: 0;
    opacity: 0.7;
  }

  .callout-editor-section {
    margin-bottom: 12px;
  }

  .callout-editor-section h3 {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    color: var(--text-secondary);
    margin: 0 0 8px;
  }

  .callout-color-row {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 0;
  }

  .callout-color-label {
    font-size: var(--font-size-xs);
    font-weight: var(--font-weight-medium);
    color: var(--text-secondary);
    min-width: 48px;
    flex-shrink: 0;
  }

  .callout-bgimage-preview {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 8px;
  }

  .callout-bgimage-preview img {
    width: 80px;
    height: 50px;
    object-fit: cover;
    border-radius: var(--radius);
    border: 1px solid var(--border);
  }

  .callout-toggle {
    display: flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
  }

  .callout-toggle input[type="checkbox"] {
    margin: 0;
  }

  .callout-gradient-controls {
    padding-left: 4px;
  }

  .callout-gradient-controls input[type="color"] {
    width: 32px;
    height: 28px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 2px;
    cursor: pointer;
    background: none;
  }

  .callout-direction-btns {
    display: flex;
    gap: 4px;
  }

  .direction-btn {
    width: 32px;
    height: 28px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg);
    cursor: pointer;
    font-size: 14px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all var(--transition-fast);
  }

  .direction-btn:hover {
    border-color: var(--border-hover);
  }

  .direction-btn.active {
    border-color: var(--accent);
    background: var(--accent-subtle, rgba(59, 130, 246, 0.08));
    color: var(--accent);
  }

  .btn-danger-ghost {
    color: var(--danger);
    border-color: var(--danger);
    background: none;
    gap: 4px;
  }

  .btn-danger-ghost:hover {
    background: var(--danger-subtle, rgba(229, 72, 77, 0.08));
  }
</style>
