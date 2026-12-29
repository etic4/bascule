<script>
  import { publishStatus } from "../lib/stores/publishStatus.svelte.js";
  import { getEditorState } from "../lib/stores/editor.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";
  import { formatRelative } from "../lib/utils/relativeTime.js";

  const editor = getEditorState();

  // Tick toutes les 30 s pour rafraîchir les "il y a X min".
  let now = $state(Date.now());
  $effect(() => {
    const id = setInterval(() => { now = Date.now(); }, 30_000);
    return () => clearInterval(id);
  });

  let savedPart = $derived.by(() => {
    if (!editor.lastSavedAt) return "";
    return t("saved_ago").replace("{when}", formatRelative(editor.lastSavedAt, now));
  });

  let publishedPart = $derived.by(() => {
    if (!publishStatus.lastPublishAt) return t("never_published");
    return t("published_ago").replace("{when}", formatRelative(publishStatus.lastPublishAt, now));
  });
</script>

<span class="publish-timestamps" data-testid="publish-timestamps">
  {#if savedPart}
    <span class="pt-saved" data-testid="pt-saved">{savedPart}</span>
    <span class="pt-sep" aria-hidden="true">·</span>
  {/if}
  <span class="pt-published" data-testid="pt-published">{publishedPart}</span>
</span>

<style>
  .publish-timestamps {
    display: inline-flex;
    align-items: center;
    gap: 0.4em;
    font-size: var(--font-size-sm, 0.85rem);
    color: var(--sidebar-text-secondary, #57606a);
    white-space: nowrap;
  }
  .pt-sep {
    opacity: 0.5;
  }
</style>
