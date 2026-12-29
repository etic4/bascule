<script>
  import { listMedias, uploadMedia } from '../lib/api.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';

  const { onSelect, onCancel } = $props();

  let medias = $state([]);
  let loading = $state(true);
  let error = $state('');
  let uploading = $state(false);
  let selected = $state(null);
  let altText = $state('');
  let fileInput;

  $effect(() => {
    loadMedias();
  });

  async function loadMedias() {
    loading = true;
    error = '';
    try {
      medias = await listMedias();
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
      medias = [];
    } finally {
      loading = false;
    }
  }

  function isImage(name) {
    return /\.(jpg|jpeg|png|gif|webp|svg|avif)$/i.test(name);
  }

  function selectMedia(media) {
    selected = media;
    // Pre-fill alt text with filename without extension
    const name = media.name;
    const dot = name.lastIndexOf('.');
    altText = dot > 0 ? name.substring(0, dot) : name;
  }

  async function handleUpload(e) {
    const files = e.target.files;
    if (!files || files.length === 0) return;
    uploading = true;
    error = '';
    try {
      let lastUploaded = null;
      for (const file of files) {
        lastUploaded = await uploadMedia(file);
      }
      await loadMedias();
      // Auto-select last uploaded
      if (lastUploaded) {
        const found = medias.find(m => m.name === lastUploaded.name);
        if (found) selectMedia(found);
      }
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
    } finally {
      uploading = false;
      if (fileInput) fileInput.value = '';
    }
  }

  function handleInsert() {
    if (!selected) return;
    onSelect('/medias/' + selected.name, altText);
  }

  function handleKeydown(e) {
    if (e.key === 'Escape') onCancel();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={onCancel}>
  <div class="dialog media-picker-dialog" onclick={(e) => e.stopPropagation()}>
    <h2>{t('media_insert')}</h2>

    <div class="media-picker-actions">
      <button class="btn btn-small" onclick={() => fileInput?.click()} disabled={uploading}>
        {uploading ? t('loading') : t('media_import')}
      </button>
      <input bind:this={fileInput} type="file" accept="image/*" multiple hidden onchange={handleUpload} />
    </div>

    {#if error}
      <div class="form-error">{error}</div>
    {/if}

    {#if loading}
      <p class="media-picker-empty">{t('loading')}</p>
    {:else if medias.filter(m => isImage(m.name)).length === 0}
      <p class="media-picker-empty">{t('media_empty')}</p>
    {:else}
      <div class="media-picker-grid">
        {#each medias.filter(m => isImage(m.name)) as media}
          <button
            class="media-picker-item"
            class:selected={selected?.name === media.name}
            onclick={() => selectMedia(media)}
          >
            <img src="/medias/{media.name}" alt={media.name} loading="lazy" />
            <span class="media-picker-name" title={media.name}>{media.name}</span>
          </button>
        {/each}
      </div>
    {/if}

    <div class="form-group">
      <label>{t('media_alt_text')}</label>
      <input type="text" bind:value={altText} placeholder={t('media_alt_text')} />
    </div>

    <div class="dialog-actions">
      <button class="btn" onclick={onCancel}>{t('cancel')}</button>
      <button class="btn btn-primary" onclick={handleInsert} disabled={!selected}>{t('media_insert_btn')}</button>
    </div>
  </div>
</div>

<style>
  .media-picker-dialog {
    max-width: 640px;
    width: 90vw;
    max-height: 80vh;
    display: flex;
    flex-direction: column;
  }

  .media-picker-actions {
    margin-bottom: 12px;
  }

  .media-picker-empty {
    padding: 24px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  .media-picker-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 8px;
    max-height: 300px;
    overflow-y: auto;
    margin-bottom: 16px;
    padding: 4px;
  }

  .media-picker-item {
    border: 2px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    cursor: pointer;
    background: var(--bg);
    padding: 0;
    transition: border-color var(--transition-fast);
    text-align: center;
  }

  .media-picker-item:hover {
    border-color: var(--border-hover);
  }

  .media-picker-item.selected {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px var(--accent);
  }

  .media-picker-item img {
    width: 100%;
    height: 72px;
    object-fit: cover;
    display: block;
  }

  .media-picker-name {
    display: block;
    font-size: var(--font-size-xs);
    padding: 4px 6px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-secondary);
  }

  .form-group {
    margin-bottom: 0;
  }

  .form-group label {
    display: block;
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    margin-bottom: 6px;
    color: var(--text-secondary);
  }

  .form-group input {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-base);
    font-family: inherit;
    background: var(--bg);
    transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  }

  .form-group input:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }
</style>
