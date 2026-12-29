<script>
  import { publishStatus } from "../lib/stores/publishStatus.svelte.js";
  import { getEditorState } from "../lib/stores/editor.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  const editor = getEditorState();

  // Tick toutes les 30 s pour rafraîchir les "il y a X min".
  let now = $state(Date.now());
  $effect(() => {
    const id = setInterval(() => { now = Date.now(); }, 30_000);
    return () => clearInterval(id);
  });

  function formatRelative(iso) {
    if (!iso) return "";
    const then = new Date(iso).getTime();
    if (Number.isNaN(then)) return "";
    const diff = Math.max(0, now - then);
    const s = Math.floor(diff / 1000);
    if (s < 10) return t("time_just_now");
    if (s < 60) return t("time_seconds").replace("{n}", s);
    const m = Math.floor(s / 60);
    if (m < 60) return t("time_minutes").replace("{n}", m);
    const h = Math.floor(m / 60);
    if (h < 24) return t("time_hours").replace("{n}", h);
    const d = Math.floor(h / 24);
    return t("time_days").replace("{n}", d);
  }

  let savedPart = $derived.by(() => {
    if (!editor.lastSavedAt) return "";
    return t("saved_ago").replace("{when}", formatRelative(editor.lastSavedAt));
  });

  let publishedPart = $derived.by(() => {
    if (!publishStatus.lastPublishAt) return t("never_published");
    return t("published_ago").replace("{when}", formatRelative(publishStatus.lastPublishAt));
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
