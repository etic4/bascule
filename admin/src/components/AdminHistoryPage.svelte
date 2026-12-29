<script>
  import { getSnapshotChanges, listSnapshots, restoreSite } from '../lib/api.js';
  import { getAuthState } from '../lib/stores/auth.svelte.js';
  import { snapshotStatus } from '../lib/stores/snapshotStatus.svelte.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import { formatDateTime } from '../lib/utils/format.js';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import Icon from './Icon.svelte';
  import PageHistoryDialog from './PageHistoryDialog.svelte';

  const PAGE_SIZE = 100;
  const MAX = 1000; // limite de l'API

  // Appelé après une restauration : le contenu affiché ailleurs a pu changer.
  const { onRestored = null } = $props();

  const auth = getAuthState();

  let snapshots = $state(null);
  let limit = $state(PAGE_SIZE);
  let changes = $state({}); // par identifiant de snapshot, une fois déplié
  let message = $state('');
  let error = $state('');
  let name = $state('');
  let busy = $state(false);
  let viewed = $state(null);   // { path, snapshotId }
  let toRestore = $state(null);

  // Recharge aussi quand un snapshot est pris depuis la barre latérale.
  $effect(() => {
    snapshotStatus.last?.id;
    load(limit);
  });

  async function load(count) {
    try {
      snapshots = await listSnapshots(count);
    } catch (e) {
      snapshots ??= [];
      error = String(e);
    }
  }

  async function run(action) {
    busy = true;
    message = '';
    error = '';
    try {
      message = await action();
    } catch (e) {
      error = String(e);
    } finally {
      busy = false;
    }
  }

  function takeSnapshot(e) {
    e.preventDefault();
    run(async () => {
      const created = await snapshotStatus.take(name.trim());
      name = '';
      return t(created ? 'snapshot_taken' : 'snapshot_nothing_new');
    });
  }

  function confirmRestoreSite() {
    const snapshot = toRestore;
    toRestore = null;
    run(async () => {
      await restoreSite(snapshot.id);
      await snapshotStatus.refresh();
      await onRestored?.();
      return t('history_site_restored', { date: formatDateTime(snapshot.created_at) });
    });
  }

  async function handleFileRestored(path) {
    viewed = null;
    error = '';
    await onRestored?.();
    message = t('history_file_restored', { path });
  }

  async function toggleChanges(id) {
    if (changes[id]) {
      delete changes[id];
      return;
    }
    try {
      changes[id] = await getSnapshotChanges(id);
    } catch (e) {
      error = String(e);
    }
  }
</script>

<div class="admin-page">
  <h1 class="admin-page-title">
    <Icon name="history" size={20} />
    {t('admin_history')}
  </h1>
  <p class="history-help">{t('history_help')}</p>

  <form class="snapshot-form" onsubmit={takeSnapshot}>
    <input type="text" bind:value={name} placeholder={t('snapshot_name_placeholder')} aria-label={t('snapshot_name_placeholder')} />
    <button type="submit" class="btn btn-primary" disabled={busy}>{t('snapshot_take')}</button>
  </form>

  {#if error}
    <div class="form-error">{error}</div>
  {/if}
  {#if message}
    <p class="snapshot-message" role="status">{message}</p>
  {/if}

  {#if snapshots === null}
    <p class="snapshot-empty">{t('loading')}</p>
  {:else if snapshots.length === 0}
    <p class="snapshot-empty">{t('snapshot_none')}</p>
  {:else}
    <div class="snapshot-list">
      {#each snapshots as snapshot (snapshot.id)}
        <div class="snapshot-entry">
          <div class="snapshot-row">
            <button type="button" class="snapshot-toggle" aria-expanded={!!changes[snapshot.id]} onclick={() => toggleChanges(snapshot.id)}>
              <span class="section-chevron" class:open={!!changes[snapshot.id]}>›</span>
              <span class="snapshot-date">{formatDateTime(snapshot.created_at)}</span>
              <span class="snapshot-label" class:named={snapshot.name}>{snapshot.name || t(`snapshot_kind_${snapshot.kind}`)}</span>
              <span class="snapshot-author">{snapshot.author}</span>
            </button>
            {#if auth.isAdmin}
              <button type="button" class="btn btn-small snapshot-restore" disabled={busy} onclick={() => toRestore = snapshot}>
                {t('history_restore_site')}
              </button>
            {/if}
          </div>
          {#if changes[snapshot.id]}
            <ul class="snapshot-changes">
              {#each changes[snapshot.id] as change (change.path)}
                <li>
                  <span class="change-status">{t(`change_${change.status}`)}</span>
                  <button type="button" class="change-path" title={t('history_see_versions')} onclick={() => viewed = { path: change.path, snapshotId: snapshot.id }}>
                    {change.path}
                  </button>
                </li>
              {:else}
                <li>{t('history_no_change')}</li>
              {/each}
            </ul>
          {/if}
        </div>
      {/each}
    </div>
    {#if snapshots.length >= limit && limit < MAX}
      <button class="btn btn-small snapshot-more" onclick={() => limit += PAGE_SIZE}>
        {t('dashboard_show_more')}
      </button>
    {/if}
  {/if}
</div>

{#if viewed}
  <PageHistoryDialog
    path={viewed.path}
    snapshotId={viewed.snapshotId}
    onRestored={handleFileRestored}
    onClose={() => viewed = null}
  />
{/if}

{#if toRestore}
  <ConfirmDialog
    message={t('history_restore_site_confirm', { date: formatDateTime(toRestore.created_at) })}
    confirmLabel={t('restore')}
    onConfirm={confirmRestoreSite}
    onCancel={() => toRestore = null}
  />
{/if}

<style>
  .history-help,
  .snapshot-message {
    margin-bottom: 16px;
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
  }

  .snapshot-form {
    display: flex;
    gap: 8px;
    margin-bottom: 16px;
  }

  .snapshot-form input {
    flex: 1;
    min-width: 0;
    padding: 8px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg-card);
    color: var(--text);
    font-family: inherit;
    font-size: var(--font-size-sm);
  }

  .snapshot-list {
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .snapshot-entry {
    border-bottom: 1px solid var(--border-subtle);
  }

  .snapshot-entry:last-child {
    border-bottom: none;
  }

  .snapshot-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding-right: 14px;
  }

  .snapshot-toggle {
    display: flex;
    align-items: baseline;
    gap: 12px;
    flex: 1;
    min-width: 0;
    padding: 10px 14px;
    border: none;
    background: none;
    color: var(--text);
    font-family: inherit;
    font-size: var(--font-size-sm);
    text-align: left;
    cursor: pointer;
  }

  .snapshot-toggle .section-chevron {
    margin-left: 0;
  }

  .snapshot-date {
    white-space: nowrap;
  }

  .snapshot-label {
    color: var(--text-secondary);
    overflow-wrap: anywhere;
  }

  .snapshot-label.named {
    color: var(--text);
    font-weight: var(--font-weight-medium);
  }

  .snapshot-author {
    margin-left: auto;
    font-size: var(--font-size-xs);
    color: var(--text-tertiary);
  }

  .snapshot-restore {
    flex-shrink: 0;
  }

  .snapshot-changes {
    margin: 0;
    padding: 0 14px 10px 36px;
    list-style: none;
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
  }

  .snapshot-changes li {
    display: flex;
    gap: 10px;
    padding: 2px 0;
  }

  .change-status {
    flex: 0 0 70px;
    color: var(--text-tertiary);
  }

  .change-path {
    padding: 0;
    border: none;
    background: none;
    color: var(--accent);
    font: inherit;
    text-align: left;
    text-decoration: underline;
    text-decoration-style: dotted;
    overflow-wrap: anywhere;
    cursor: pointer;
  }

  .change-path:hover {
    text-decoration-style: solid;
  }

  .snapshot-empty {
    padding: 16px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  .snapshot-more {
    margin-top: 8px;
  }
</style>
