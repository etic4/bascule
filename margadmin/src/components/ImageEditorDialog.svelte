<script>
  import { editMedia } from '../lib/api.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';
  import CropTool from './CropTool.svelte';

  const {
    mediaName, mediaWidth, mediaHeight, onSave, onCancel,
    inlineMode = false, currentCssAttrs = null, onCssSave = null,
  } = $props();

  // Parse initial CSS values from currentCssAttrs
  function parseFilter(filter) {
    if (!filter) return { brightness: 0, contrast: 0, saturation: 0 };
    const b = filter.match(/brightness\(([^)]+)\)/);
    const c = filter.match(/contrast\(([^)]+)\)/);
    const s = filter.match(/saturate?\(([^)]+)\)/);
    return {
      brightness: b ? Math.round((parseFloat(b[1]) - 1) * 100) : 0,
      contrast: c ? Math.round((parseFloat(c[1]) - 1) * 100) : 0,
      saturation: s ? Math.round((parseFloat(s[1]) - 1) * 100) : 0,
    };
  }

  function parseTransform(transform) {
    if (!transform) return { rotate: 0, flipH: false, flipV: false };
    const r = transform.match(/rotate\((\d+)deg\)/);
    return {
      rotate: r ? parseInt(r[1]) : 0,
      flipH: transform.includes('scaleX(-1)'),
      flipV: transform.includes('scaleY(-1)'),
    };
  }

  const initFilter = parseFilter(currentCssAttrs?.cssFilter);
  const initTransform = parseTransform(currentCssAttrs?.cssTransform);

  let tab = $state(inlineMode ? 'display' : 'image'); // 'display' | 'image'
  let mode = $state('view'); // 'view' | 'crop'
  let cropRect = $state(null);
  let resizeWidth = $state(mediaWidth);
  let resizeHeight = $state(mediaHeight);
  let keepRatio = $state(true);
  let rotate = $state(initTransform.rotate);
  let flipH = $state(initTransform.flipH);
  let flipV = $state(initTransform.flipV);
  let brightness = $state(initFilter.brightness);
  let contrast = $state(initFilter.contrast);
  let saturation = $state(initFilter.saturation);
  let displayWidth = $state(currentCssAttrs?.width || '');
  let saving = $state(false);
  let error = $state('');

  const aspectRatio = mediaWidth / mediaHeight;
  const mediaSrc = `/medias/${mediaName}`;

  function handleWidthChange(e) {
    resizeWidth = parseInt(e.target.value) || 0;
    if (keepRatio && resizeWidth > 0) {
      resizeHeight = Math.round(resizeWidth / aspectRatio);
    }
  }

  function handleHeightChange(e) {
    resizeHeight = parseInt(e.target.value) || 0;
    if (keepRatio && resizeHeight > 0) {
      resizeWidth = Math.round(resizeHeight * aspectRatio);
    }
  }

  function toggleCrop() {
    mode = mode === 'crop' ? 'view' : 'crop';
    if (mode === 'view') cropRect = null;
  }

  function addRotation() {
    rotate = (rotate + 90) % 360;
  }

  let previewFilter = $derived(
    `brightness(${1 + brightness / 100}) contrast(${1 + contrast / 100}) saturate(${1 + saturation / 100})`
  );

  let previewTransform = $derived(() => {
    const parts = [];
    if (rotate) parts.push(`rotate(${rotate}deg)`);
    if (flipH) parts.push('scaleX(-1)');
    if (flipV) parts.push('scaleY(-1)');
    return parts.join(' ') || 'none';
  });

  let hasFilterChanges = $derived(brightness !== 0 || contrast !== 0 || saturation !== 0);
  let hasTransformChanges = $derived(rotate !== 0 || flipH || flipV);

  function buildCssFilter() {
    if (!hasFilterChanges) return null;
    return `brightness(${1 + brightness / 100}) contrast(${1 + contrast / 100}) saturate(${1 + saturation / 100})`;
  }

  function buildCssTransform() {
    if (!hasTransformChanges) return null;
    const parts = [];
    if (rotate) parts.push(`rotate(${rotate}deg)`);
    if (flipH) parts.push('scaleX(-1)');
    if (flipV) parts.push('scaleY(-1)');
    return parts.join(' ');
  }

  function applyCss() {
    if (onCssSave) {
      onCssSave({
        width: displayWidth || null,
        cssFilter: buildCssFilter(),
        cssTransform: buildCssTransform(),
      });
    }
  }

  function resetCss() {
    displayWidth = '';
    brightness = 0;
    contrast = 0;
    saturation = 0;
    rotate = 0;
    flipH = false;
    flipV = false;
  }

  function buildRequest(saveAs) {
    const req = {};
    if (cropRect) req.crop = cropRect;
    if (resizeWidth !== mediaWidth || resizeHeight !== mediaHeight) {
      req.resize = { width: resizeWidth, height: resizeHeight };
    }
    if (rotate) req.rotate = rotate;
    if (flipH) req.flip_h = true;
    if (flipV) req.flip_v = true;
    if (brightness) req.brightness = brightness;
    if (contrast) req.contrast = contrast;
    if (saturation) req.saturation = saturation;
    if (saveAs) req.save_as = saveAs;
    return req;
  }

  async function saveCopy() {
    saving = true;
    error = '';
    try {
      const ext = mediaName.substring(mediaName.lastIndexOf('.'));
      const base = mediaName.substring(0, mediaName.lastIndexOf('.'));
      const req = buildRequest(`${base}-edit${ext}`);
      const info = await editMedia(mediaName, req);
      onSave(info);
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
    } finally {
      saving = false;
    }
  }

  async function replaceOriginal() {
    if (!confirm(t('media_replace_confirm'))) return;
    saving = true;
    error = '';
    try {
      const req = buildRequest('');
      const info = await editMedia(mediaName, req);
      onSave(info);
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
    } finally {
      saving = false;
    }
  }

  function handleKeydown(e) {
    if (e.key === 'Escape') onCancel();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={onCancel}>
  <div class="dialog image-editor-dialog" onclick={(e) => e.stopPropagation()}>
    <h2>{t('media_edit')}</h2>

    {#if inlineMode}
      <div class="editor-tabs">
        <button class="tab-btn" class:active={tab === 'display'} onclick={() => tab = 'display'}>
          {t('image_tab_display')}
        </button>
        <button class="tab-btn" class:active={tab === 'image'} onclick={() => tab = 'image'}>
          {t('image_tab_edit')}
        </button>
      </div>
    {/if}

    <div class="editor-preview">
      {#if mode === 'crop' && tab === 'image'}
        <CropTool src={mediaSrc} imageWidth={mediaWidth} imageHeight={mediaHeight} onCrop={(r) => cropRect = r} />
      {:else}
        <img
          src={mediaSrc}
          alt={mediaName}
          class="preview-image"
          style="filter: {previewFilter}; transform: {previewTransform()}; {displayWidth ? `width: ${displayWidth}` : ''}"
        />
      {/if}
    </div>

    {#if tab === 'display'}
      <!-- CSS display tab -->
      <div class="editor-display-width">
        <label>
          {t('image_display_width')}
          <input type="text" bind:value={displayWidth} placeholder="ex: 400px, 50%, auto" />
        </label>
      </div>

      <div class="editor-tools">
        <span class="tools-label">{t('media_tools')}</span>
        <button class="btn btn-small" onclick={addRotation} title={t('media_rotate')}>
          <Icon name="rotate-right" size={14} /> {rotate > 0 ? `${rotate}°` : ''}
        </button>
        <button class="btn btn-small" class:active={flipH} onclick={() => flipH = !flipH} title={t('media_flip_h')}>
          <Icon name="flip-horizontal" size={14} />
        </button>
        <button class="btn btn-small" class:active={flipV} onclick={() => flipV = !flipV} title={t('media_flip_v')}>
          <Icon name="flip-vertical" size={14} />
        </button>
      </div>

      <div class="editor-sliders">
        <span class="tools-label">{t('media_adjustments')}</span>
        <label>
          {t('media_brightness')}
          <input type="range" min="-100" max="100" step="1" bind:value={brightness} />
          <span class="slider-value">{brightness}</span>
        </label>
        <label>
          {t('media_contrast')}
          <input type="range" min="-100" max="100" step="1" bind:value={contrast} />
          <span class="slider-value">{contrast}</span>
        </label>
        <label>
          {t('media_saturation')}
          <input type="range" min="-100" max="100" step="1" bind:value={saturation} />
          <span class="slider-value">{saturation}</span>
        </label>
      </div>

      <div class="dialog-actions">
        <button class="btn" onclick={onCancel}>{t('cancel')}</button>
        <button class="btn" onclick={resetCss}>{t('image_reset_css')}</button>
        <button class="btn btn-primary" onclick={applyCss}>{t('image_apply_css')}</button>
      </div>
    {:else}
      <!-- Destructive image tab -->
      <div class="editor-tools">
        <span class="tools-label">{t('media_tools')}</span>
        <button class="btn btn-small" class:active={mode === 'crop'} onclick={toggleCrop} title={t('media_crop')}>
          <Icon name="crop-line" size={14} /> {t('media_crop')}
        </button>
        <button class="btn btn-small" onclick={addRotation} title={t('media_rotate')}>
          <Icon name="rotate-right" size={14} /> {rotate > 0 ? `${rotate}°` : ''}
        </button>
        <button class="btn btn-small" class:active={flipH} onclick={() => flipH = !flipH} title={t('media_flip_h')}>
          <Icon name="flip-horizontal" size={14} />
        </button>
        <button class="btn btn-small" class:active={flipV} onclick={() => flipV = !flipV} title={t('media_flip_v')}>
          <Icon name="flip-vertical" size={14} />
        </button>
      </div>

      <div class="editor-dimensions">
        <label>
          {t('media_width')}
          <input type="number" value={resizeWidth} oninput={handleWidthChange} min="1" />
        </label>
        <span class="dim-sep">&times;</span>
        <label>
          {t('media_height')}
          <input type="number" value={resizeHeight} oninput={handleHeightChange} min="1" />
        </label>
        <button class="btn btn-small ratio-btn" class:active={keepRatio} onclick={() => keepRatio = !keepRatio} title={t('media_keep_ratio')}>
          <Icon name="link" size={14} />
        </button>
      </div>

      <div class="editor-sliders">
        <span class="tools-label">{t('media_adjustments')}</span>
        <label>
          {t('media_brightness')}
          <input type="range" min="-100" max="100" step="1" bind:value={brightness} />
          <span class="slider-value">{brightness}</span>
        </label>
        <label>
          {t('media_contrast')}
          <input type="range" min="-100" max="100" step="1" bind:value={contrast} />
          <span class="slider-value">{contrast}</span>
        </label>
        <label>
          {t('media_saturation')}
          <input type="range" min="-100" max="100" step="1" bind:value={saturation} />
          <span class="slider-value">{saturation}</span>
        </label>
      </div>

      {#if error}
        <div class="form-error">{error}</div>
      {/if}

      <div class="dialog-actions">
        <button class="btn" onclick={onCancel}>{t('cancel')}</button>
        <button class="btn" onclick={saveCopy} disabled={saving}>{t('media_save_copy')}</button>
        {#if !inlineMode}
          <button class="btn btn-primary" onclick={replaceOriginal} disabled={saving}>{t('media_replace')}</button>
        {/if}
      </div>
    {/if}
  </div>
</div>

<style>
  .image-editor-dialog {
    max-width: 720px;
    width: 90vw;
    max-height: 90vh;
    overflow-y: auto;
  }

  .editor-tabs {
    display: flex;
    gap: 0;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--border);
  }

  .tab-btn {
    padding: 8px 16px;
    border: none;
    background: none;
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-semibold);
    color: var(--text-tertiary);
    cursor: pointer;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
  }

  .tab-btn.active {
    color: var(--accent);
    border-bottom-color: var(--accent);
  }

  .tab-btn:hover:not(.active) {
    color: var(--text-secondary);
  }

  .editor-preview {
    margin-bottom: 16px;
    text-align: center;
    background: var(--bg-hover);
    border-radius: var(--radius);
    padding: 8px;
    overflow: hidden;
  }

  .preview-image {
    max-width: 100%;
    max-height: 400px;
    height: auto;
    display: block;
    margin: 0 auto;
  }

  .editor-display-width {
    margin-bottom: 12px;
  }

  .editor-display-width label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
  }

  .editor-display-width input[type="text"] {
    width: 200px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-base);
    font-family: inherit;
    background: var(--bg);
  }

  .editor-display-width input[type="text"]:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }

  .editor-tools {
    display: flex;
    gap: 6px;
    align-items: center;
    margin-bottom: 12px;
    flex-wrap: wrap;
  }

  .editor-tools .btn.active {
    background: var(--accent-light);
    color: var(--accent);
    border-color: var(--accent);
  }

  .tools-label {
    font-size: var(--font-size-xs);
    font-weight: var(--font-weight-semibold);
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--text-tertiary);
    margin-right: 4px;
  }

  .editor-dimensions {
    display: flex;
    gap: 8px;
    align-items: end;
    margin-bottom: 12px;
  }

  .editor-dimensions label {
    display: flex;
    flex-direction: column;
    gap: 4px;
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
  }

  .editor-dimensions input[type="number"] {
    width: 90px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-base);
    font-family: inherit;
    background: var(--bg);
  }

  .editor-dimensions input[type="number"]:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }

  .dim-sep {
    font-size: 16px;
    color: var(--text-tertiary);
    padding-bottom: 6px;
  }

  .ratio-btn {
    padding: 6px !important;
    align-self: end;
  }

  .ratio-btn.active {
    background: var(--accent-light);
    color: var(--accent);
    border-color: var(--accent);
  }

  .editor-sliders {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-bottom: 16px;
  }

  .editor-sliders label {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
    min-width: 0;
  }

  .editor-sliders label:first-of-type {
    margin-top: 4px;
  }

  .editor-sliders input[type="range"] {
    flex: 1;
    min-width: 0;
    accent-color: var(--accent);
  }

  .slider-value {
    font-size: var(--font-size-xs);
    color: var(--text-tertiary);
    min-width: 32px;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
</style>
