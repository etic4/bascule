<script>
  import { listMedias, uploadMedia, deleteMedia } from '../lib/api.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';
  import ImageEditorDialog from './ImageEditorDialog.svelte';

  let medias = $state([]);
  let loading = $state(true);
  let error = $state('');
  let uploading = $state(false);
  let statusMsg = $state('');
  let search = $state('');
  let editingMedia = $state(null);
  let previewMedia = $state(null);
  let fileInput;

  let filteredMedias = $derived(
    search
      ? medias.filter(m => m.name.toLowerCase().includes(search.toLowerCase()))
      : medias
  );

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

  async function handleUpload(e) {
    const files = e.target.files;
    if (!files || files.length === 0) return;
    uploading = true;
    error = '';
    try {
      for (const file of files) {
        await uploadMedia(file);
      }
      await loadMedias();
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
    } finally {
      uploading = false;
      if (fileInput) fileInput.value = '';
    }
  }

  async function handleDelete(name) {
    if (!confirm(t('media_delete_confirm', { name }))) return;
    error = '';
    try {
      await deleteMedia(name);
      await loadMedias();
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
    }
  }

  function copyPath(name) {
    navigator.clipboard.writeText(`/medias/${name}`);
    statusMsg = t('media_copied');
    setTimeout(() => { statusMsg = ''; }, 2000);
  }

  function isImage(name) {
    return /\.(jpg|jpeg|png|gif|webp|svg|avif)$/i.test(name);
  }

  function handleEdit(media) {
    if (isImage(media.name) && media.width > 0) {
      editingMedia = media;
    }
  }

  function handleEditorSave() {
    editingMedia = null;
    loadMedias();
  }
</script>

<div class="medias-toolbar">
  <button class="btn btn-small" onclick={() => fileInput?.click()} disabled={uploading}>
    {uploading ? t('loading') : t('media_upload')}
  </button>
  <input
    type="text"
    class="medias-search"
    placeholder={t('media_search')}
    bind:value={search}
  />
  {#if statusMsg}
    <span class="medias-status">{statusMsg}</span>
  {/if}
  <input bind:this={fileInput} type="file" multiple hidden onchange={handleUpload} />
</div>

{#if error}
  <div class="form-error">{error}</div>
{/if}

{#if loading}
  <p class="medias-empty">{t('loading')}</p>
{:else if filteredMedias.length === 0}
  <p class="medias-empty">{t('media_empty')}</p>
{:else}
  <div class="medias-grid">
    {#each filteredMedias as media}
      <div class="media-item">
        {#if isImage(media.name)}
          <button type="button" class="media-thumb-btn" onclick={() => previewMedia = media}>
            <img src="/medias/{media.name}" alt={media.name} class="media-thumb" loading="lazy" />
          </button>
        {:else}
          <div class="media-icon">
            <Icon name="folder-3" size={24} />
          </div>
        {/if}
        <div class="media-info">
          <span class="media-name" title={media.name}>{media.name}</span>
          {#if media.width > 0}
            <span class="media-dims">{media.width}&times;{media.height}</span>
          {/if}
          <div class="media-actions">
            {#if isImage(media.name)}
              <button class="btn btn-small" onclick={() => previewMedia = media} title={t('media_preview')}>
                <Icon name="eye" size={14} />
              </button>
            {/if}
            {#if isImage(media.name) && media.width > 0}
              <button class="btn btn-small" onclick={() => handleEdit(media)} title={t('media_edit')}>
                <Icon name="pencil-line" size={14} />
              </button>
            {/if}
            <button class="btn btn-small" onclick={() => copyPath(media.name)} title={t('media_copied')}>
              <Icon name="link" size={14} />
            </button>
            <button class="btn btn-danger btn-small" onclick={() => handleDelete(media.name)}>
              <Icon name="delete-bin" size={14} />
            </button>
          </div>
        </div>
      </div>
    {/each}
  </div>
{/if}

{#if previewMedia}
  <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <div class="media-lightbox" onclick={() => previewMedia = null}>
    <img src="/medias/{previewMedia.name}" alt={previewMedia.name} />
  </div>
{/if}

{#if editingMedia}
  <ImageEditorDialog
    mediaName={editingMedia.name}
    mediaWidth={editingMedia.width}
    mediaHeight={editingMedia.height}
    onSave={handleEditorSave}
    onCancel={() => editingMedia = null}
  />
{/if}

<style>
  .medias-toolbar {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 12px;
  }

  .medias-search {
    flex: 1;
    padding: 5px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-sm);
    font-family: inherit;
    background: var(--bg);
    transition: border-color var(--transition-fast);
  }

  .medias-search:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }

  .medias-status {
    font-size: var(--font-size-xs);
    color: var(--text-tertiary);
  }

  .medias-empty {
    padding: 16px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  .medias-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 10px;
  }

  .media-item {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
    background: var(--bg);
  }

  .media-thumb-btn {
    display: block;
    width: 100%;
    padding: 0;
    border: none;
    background: none;
    cursor: pointer;
  }

  .media-thumb {
    width: 100%;
    height: 130px;
    object-fit: cover;
    display: block;
  }

  .media-icon {
    width: 100%;
    height: 130px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-tertiary);
    background: var(--bg-hover);
  }

  .media-info {
    padding: 6px 8px;
  }

  .media-name {
    font-size: var(--font-size-xs);
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    margin-bottom: 2px;
  }

  .media-dims {
    font-size: 10px;
    color: var(--text-tertiary);
    display: block;
    margin-bottom: 4px;
  }

  .media-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .media-lightbox {
    position: fixed;
    inset: 0;
    z-index: 1000;
    background: rgba(0, 0, 0, 0.85);
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .media-lightbox img {
    max-width: 90vw;
    max-height: 90vh;
    object-fit: contain;
    border-radius: var(--radius);
    box-shadow: 0 4px 24px rgba(0, 0, 0, 0.5);
  }
</style>
