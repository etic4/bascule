<script>
  import { getActivity } from '../lib/api.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';

  const { limit = 0, onFileClick = null } = $props();

  let entries = $state([]);
  let loading = $state(true);
  let error = $state('');
  let showAll = $state(false);

  $effect(() => {
    loadActivity();
  });

  async function loadActivity() {
    loading = true;
    error = '';
    try {
      entries = await getActivity();
    } catch (e) {
      error = typeof e === 'string' ? e : 'error';
      entries = [];
    } finally {
      loading = false;
    }
  }

  function relativeDate(iso) {
    const date = new Date(iso);
    const now = new Date();
    const diff = Math.floor((now - date) / 1000);
    if (diff < 60) return '< 1 min';
    if (diff < 3600) return `${Math.floor(diff / 60)} min`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h`;
    const days = Math.floor(diff / 86400);
    if (days === 1) return '1j';
    if (days < 30) return `${days}j`;
    return date.toLocaleDateString();
  }

  let visibleEntries = $derived(limit > 0 ? entries.slice(0, limit) : (showAll ? entries : entries.slice(0, 10)));

  function formatFilePath(file) {
    return file.startsWith('content/') ? file.slice('content/'.length) : file;
  }
</script>

{#if loading}
  <p class="activity-empty">{t('loading')}</p>
{:else if error}
  <p class="activity-empty">{t('activity_unavailable')}</p>
{:else if entries.length === 0}
  <p class="activity-empty">{t('dashboard_no_activity')}</p>
{:else}
  <div class="activity-list">
    {#each visibleEntries as entry}
      <div class="activity-entry">
        <div class="activity-main">
          <span class="activity-message">{entry.message}</span>
          <span class="activity-meta">{entry.author ? `${t('activity_by')} ${entry.author} · ` : ''}{relativeDate(entry.date)}</span>
        </div>
        <div class="activity-files">
          {#each entry.files.slice(0, 3) as file}
            {#if onFileClick && file.startsWith('content/') && file.endsWith('.md')}
              <button class="activity-file activity-file-link" onclick={() => onFileClick(file)}>
                {formatFilePath(file)}
              </button>
            {:else}
              <span class="activity-file">{file}</span>
            {/if}
          {/each}
          {#if entry.files.length > 3}
            <span class="activity-file">+{entry.files.length - 3}</span>
          {/if}
        </div>
      </div>
    {/each}
  </div>
  {#if limit === 0 && entries.length > 10 && !showAll}
    <button class="btn btn-small activity-more" onclick={() => showAll = true}>
      {t('dashboard_show_more')}
    </button>
  {/if}
{/if}

<style>
  .activity-list {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .activity-entry {
    padding: 10px 14px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .activity-entry:last-child {
    border-bottom: none;
  }

  .activity-main {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
  }

  .activity-message {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    flex: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .activity-meta {
    font-size: var(--font-size-xs);
    color: var(--text-tertiary);
    white-space: nowrap;
  }

  .activity-files {
    display: flex;
    gap: 6px;
    margin-top: 4px;
    flex-wrap: wrap;
  }

  .activity-file {
    font-size: var(--font-size-xs);
    color: var(--text-secondary);
    background: var(--bg-hover);
    padding: 1px 6px;
    border-radius: var(--radius);
  }

  .activity-empty {
    padding: 16px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  .activity-file-link {
    cursor: pointer;
    font-family: inherit;
    font-size: inherit;
    color: var(--accent);
    text-decoration: underline;
    text-decoration-style: dotted;
    background: var(--bg-hover);
    padding: 1px 6px;
    border-radius: var(--radius);
    border: none;
  }

  .activity-file-link:hover {
    color: var(--accent-hover, var(--accent));
    text-decoration-style: solid;
  }

  .activity-more {
    margin-top: 8px;
  }
</style>
