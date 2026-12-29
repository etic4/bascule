<!-- Versions d'un fichier : consultation d'une ancienne version, puis restauration. -->
<script>
  import { listFileSnapshots, readSnapshotPage, restoreFile } from "../lib/api.js";
  import { getAuthState } from "../lib/stores/auth.svelte.js";
  import { snapshotStatus } from "../lib/stores/snapshotStatus.svelte.js";
  import { fieldLabel, t } from "../lib/stores/i18n.svelte.js";
  import { formatDateTime } from "../lib/utils/format.js";
  import ConfirmDialog from "./ConfirmDialog.svelte";
  import Icon from "./Icon.svelte";
  import ReadOnlyEditor from "./ReadOnlyEditor.svelte";

  // path : chemin depuis la racine du site (content/…)
  // snapshotId : version à montrer d'abord, la plus récente par défaut
  const { path, snapshotId = null, dirty = false, onRestored, onClose } = $props();

  const auth = getAuthState();
  let isPage = $derived(path.startsWith("content/") && path.endsWith(".md"));
  let canRestore = $derived(auth.isAdmin || path.startsWith("content/") || path.startsWith("medias/"));

  let versions = $state(null);
  let selected = $state(null);
  let page = $state(null);
  let error = $state("");
  let confirming = $state(false);
  let restoring = $state(false);

  $effect(() => {
    let cancelled = false;
    listFileSnapshots(path).then((list) => {
      if (cancelled) return;
      versions = list;
      selected = list.find((v) => v.id === snapshotId) ?? list[0] ?? null;
    }).catch((e) => {
      if (cancelled) return;
      versions = [];
      error = String(e);
    });
    return () => { cancelled = true; };
  });

  $effect(() => {
    page = null;
    if (!selected || !isPage) return;
    error = "";
    let cancelled = false; // une autre version a été choisie entre-temps
    readSnapshotPage(selected.id, path)
      .then((p) => { if (!cancelled) page = p; })
      .catch((e) => { if (!cancelled) error = String(e); });
    return () => { cancelled = true; };
  });

  function formatValue(value) {
    if (typeof value === "boolean") return t(value ? "yes" : "no");
    if (Array.isArray(value)) return value.map(formatValue).join(", ");
    if (value !== null && typeof value === "object") return JSON.stringify(value);
    return String(value);
  }

  async function restore() {
    confirming = false;
    restoring = true;
    error = "";
    try {
      await restoreFile(selected.id, path);
      snapshotStatus.refresh();
      await onRestored?.(path);
    } catch (e) {
      error = String(e);
    } finally {
      restoring = false;
    }
  }

  function handleKeydown(e) {
    if (e.key !== "Escape") return;
    if (confirming) confirming = false;
    else onClose?.();
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onClose?.(); }}>
  <div class="dialog history-dialog" role="dialog" aria-modal="true" aria-label={t("history_of", { path })}>
    <h2>{t("history_of", { path: path.replace(/^content\//, "") })}</h2>

    {#if error}
      <div class="form-error">{error}</div>
    {/if}

    {#if versions === null}
      <p class="history-empty">{t("loading")}</p>
    {:else if versions.length === 0}
      {#if !error}<p class="history-empty">{t("history_no_version")}</p>{/if}
    {:else}
      <div class="history-body">
        <div class="history-versions">
          {#each versions as version (version.id)}
            <button
              type="button"
              class="history-version"
              class:active={selected?.id === version.id}
              aria-pressed={selected?.id === version.id}
              onclick={() => selected = version}
            >
              <span class="history-version-date">{formatDateTime(version.created_at)}</span>
              <span class="history-version-meta">
                {version.name || t(`snapshot_kind_${version.kind}`)}{version.author ? ` · ${version.author}` : ""}
              </span>
            </button>
          {/each}
        </div>

        <div class="history-preview">
          {#if !isPage}
            <p class="history-empty">{t("history_no_preview")}</p>
          {:else if page}
            <dl class="history-fields">
              {#each Object.entries(page.front_matter) as [name, value] (name)}
                <dt>{fieldLabel(name)}</dt>
                <dd>{formatValue(value)}</dd>
              {/each}
            </dl>
            {#if page.body.trim()}
              <ReadOnlyEditor body={page.body} />
            {:else}
              <p class="history-empty">{t("history_empty_page")}</p>
            {/if}
          {:else if !error}
            <p class="history-empty">{t("loading")}</p>
          {/if}
        </div>
      </div>
    {/if}

    <div class="dialog-actions">
      <button class="btn" onclick={onClose}>{t("close")}</button>
      {#if selected && canRestore}
        <button class="btn btn-primary" disabled={restoring} onclick={() => confirming = true}>
          <Icon name="arrow-go-back-line" size={16} />
          {t("history_restore")}
        </button>
      {/if}
    </div>
  </div>
</div>

{#if confirming}
  <ConfirmDialog
    message={t(dirty ? "history_restore_confirm_dirty" : "history_restore_confirm", { date: formatDateTime(selected.created_at) })}
    confirmLabel={t("restore")}
    onConfirm={restore}
    onCancel={() => confirming = false}
  />
{/if}

<style>
  .history-dialog {
    display: flex;
    flex-direction: column;
    width: min(1100px, 94vw);
    height: min(800px, 90vh);
  }

  .history-dialog h2 {
    overflow-wrap: anywhere;
  }

  .history-body {
    display: flex;
    flex: 1;
    min-height: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .history-versions {
    flex: 0 0 230px;
    overflow-y: auto;
    border-right: 1px solid var(--border);
  }

  .history-version {
    display: flex;
    flex-direction: column;
    gap: 2px;
    width: 100%;
    padding: 10px 14px;
    border: none;
    border-bottom: 1px solid var(--border-subtle);
    background: none;
    color: var(--text);
    font-family: inherit;
    text-align: left;
    cursor: pointer;
  }

  .history-version:hover {
    background: var(--bg-hover);
  }

  .history-version.active {
    background: var(--accent-light);
  }

  .history-version-date {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
  }

  .history-version-meta {
    font-size: var(--font-size-xs);
    color: var(--text-secondary);
    overflow-wrap: anywhere;
  }

  .history-preview {
    flex: 1;
    min-width: 0;
    overflow-y: auto;
  }

  .history-fields {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 4px 16px;
    margin: 0;
    padding: 14px 20px;
    border-bottom: 1px solid var(--border);
    font-size: var(--font-size-sm);
  }

  .history-fields dt {
    color: var(--text-secondary);
  }

  .history-fields dd {
    margin: 0;
    overflow-wrap: anywhere;
  }

  .history-empty {
    padding: 20px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  @media (max-width: 768px) {
    .history-body {
      flex-direction: column;
    }

    .history-versions {
      flex: 0 0 30%;
      border-right: none;
      border-bottom: 1px solid var(--border);
    }
  }
</style>
