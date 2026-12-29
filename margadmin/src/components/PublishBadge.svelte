<script>
  import { publishStatus } from "../lib/stores/publishStatus.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  const { path } = $props();

  // Trois états :
  //   - "never"     : jamais publié (pas de public/ ou vide)
  //   - "modified"  : page modifiée depuis la dernière publication
  //   - "published" : page à jour
  let state = $derived.by(() => {
    if (!publishStatus.lastPublishAt) return "never";
    if (path && publishStatus.isPending(path)) return "modified";
    return "published";
  });

  let label = $derived.by(() => {
    if (state === "never") return t("publish_state_never");
    if (state === "modified") return t("publish_state_modified");
    return t("publish_state_published");
  });

  let tooltip = $derived.by(() => {
    if (state === "never") return t("publish_state_never_tooltip");
    if (state === "modified") return t("publish_state_modified_tooltip");
    return t("publish_state_published_tooltip");
  });
</script>

<span
  class="publish-badge publish-badge-{state}"
  title={tooltip}
  data-testid="publish-badge"
  data-state={state}
>
  <span class="publish-badge-dot" aria-hidden="true"></span>
  <span class="publish-badge-label">{label}</span>
</span>

<style>
  .publish-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.4em;
    padding: 0.15em 0.6em;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 500;
    border: 1px solid var(--border, #d0d7de);
    background: var(--surface, #f6f8fa);
    color: var(--muted, #57606a);
    white-space: nowrap;
    line-height: 1.4;
  }
  .publish-badge-dot {
    width: 0.55em;
    height: 0.55em;
    border-radius: 50%;
    background: currentColor;
    flex-shrink: 0;
  }
  .publish-badge-published {
    color: #1a7f37;
    border-color: #a5d6a7;
    background: #e6f7eb;
  }
  .publish-badge-modified {
    color: #9a6700;
    border-color: #f5d591;
    background: #fff8e1;
  }
  .publish-badge-never {
    color: #57606a;
    border-color: #d0d7de;
    background: #f6f8fa;
  }
</style>
