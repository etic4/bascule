<script>
  import { getEditorState, updateFrontMatter } from "../lib/stores/editor.svelte.js";
  import { getFieldsForPath } from "../lib/stores/siteinfo.svelte.js";
  import { getContentTree } from "../lib/stores/content.svelte.js";
  import { t, fieldLabel } from "../lib/stores/i18n.svelte.js";
  import { findSourceNode } from "../lib/contentUtils.js";
  import Icon from "./Icon.svelte";
  import PublishBadge from "./PublishBadge.svelte";
  import TagsField from "./TagsField.svelte";

  const { onSave, onDelete, onNavigate } = $props();
  const editor = getEditorState();
  const content = getContentTree();

  let fields = $derived(getFieldsForPath(editor.currentPath));
  let showModal = $state(false);
  let draft = $state(null);

  function handleTitleChange(value) {
    if (!editor.frontMatter) return;
    const updated = { ...editor.frontMatter, title: value };
    updateFrontMatter(updated);
  }

  function handleDraftToggle(checked) {
    if (!editor.frontMatter) return;
    updateFrontMatter({ ...editor.frontMatter, draft: checked });
  }

  let hasDraftField = $derived.by(() => {
    return fields?.some(f => f.name === "draft") ?? false;
  });

  function openModal() {
    draft = { ...editor.frontMatter };
    showModal = true;
  }

  function closeModal() {
    showModal = false;
    draft = null;
  }

  function handleDraftChange(field, value) {
    draft = { ...draft, [field]: value };
  }

  function saveModal() {
    updateFrontMatter(draft);
    closeModal();
  }

  function handleOverlayClick(e) {
    if (e.target === e.currentTarget) closeModal();
  }

  // Non-title fields for the modal
  let modalFields = $derived.by(() => {
    if (fields && fields.length > 0) {
      return fields.filter(f => f.name !== "title" && f.name !== "draft" && !f.hidden);
    }
    // Fallback fields (excluding title and weight)
    const fallback = [];
    if (editor.frontMatter?.sort_by !== undefined && editor.frontMatter?.sort_by !== null) {
      fallback.push({ name: "sort_by", type: "text" });
    }
    return fallback;
  });

  // Title field config
  let titleField = $derived.by(() => {
    if (fields && fields.length > 0) {
      return fields.find(f => f.name === "title") || null;
    }
    return null;
  });

  // Content source: current page's source path for self-reference filtering
  let currentSourcePath = $derived.by(() => {
    const p = editor.currentPath;
    if (!p) return "";
    // "a-propos/_index.md" → "a-propos", "blog/article.md" → "blog/article", "_index.md" → "_index"
    if (p.endsWith("/_index.md")) return p.slice(0, -"/_index.md".length);
    if (p === "_index.md") return "_index";
    if (p.endsWith(".md")) return p.slice(0, -".md".length);
    return p;
  });

  let contentSource = $derived(editor.frontMatter?.content_source);
  let sourceNode = $derived(contentSource ? findSourceNode(content.tree, contentSource) : null);

  function navigateToSource() {
    if (!contentSource || !onNavigate) return;
    const node = sourceNode;
    if (node) {
      onNavigate(node.is_section ? contentSource + "/_index.md" : contentSource + ".md");
    }
  }
</script>

{#if editor.frontMatter}
  <div class="frontmatter-form">
    {#if titleField}
      <label>
        {titleField.label || fieldLabel(titleField.name)}
        {#if titleField.type === "boolean"}
          <input
            type="checkbox"
            checked={!!editor.frontMatter[titleField.name]}
            onchange={(e) => handleTitleChange(e.target.checked)}
          />
        {:else}
          <input
            type="text"
            value={editor.frontMatter.title ?? ""}
            oninput={(e) => handleTitleChange(e.target.value)}
          />
        {/if}
      </label>
    {:else}
      <label>
        {t('fm_title')}
        <input
          type="text"
          value={editor.frontMatter.title}
          oninput={(e) => handleTitleChange(e.target.value)}
        />
      </label>
    {/if}

    {#if hasDraftField}
      <label class="draft-toggle" title={t('draft_hide_help')}>
        <input
          type="checkbox"
          checked={!!editor.frontMatter.draft}
          onchange={(e) => handleDraftToggle(e.target.checked)}
        />
        {fieldLabel('draft')}
      </label>
    {/if}

    <PublishBadge path={editor.currentPath} />

    {#if contentSource}
      <div class="content-source-banner">
        <Icon name="link" size={14} />
        <span>{t('content_linked_to').replace('{source}', sourceNode?.title ?? contentSource)}</span>
        {#if onNavigate}
          <button class="btn-link" onclick={navigateToSource}>{t('go_to_source')}</button>
        {/if}
      </div>
    {/if}

    {#if modalFields.length > 0}
      <button class="btn-preferences" onclick={openModal} title={t('fm_preferences')}>
        <Icon name="settings-3" />
      </button>
    {/if}

    <button class="btn-save" title={t('tooltip_save')} onclick={onSave}
            disabled={editor.saving || !editor.dirty}>
      <Icon name="save" size={18} />
      {t('save')}
    </button>
    <button class="btn-icon btn-icon-danger" title={t('tooltip_delete')} onclick={onDelete}>
      <Icon name="delete-bin" size={24} />
    </button>
  </div>

  {#if showModal && draft}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="dialog-overlay" onclick={handleOverlayClick} onkeydown={() => {}}>
      <div class="dialog">
        <h2>{t('fm_preferences')}</h2>
        {#each modalFields as field}
          <div class="form-group">
            <label>
              {field.label || fieldLabel(field.name)}
              {#if field.type === "boolean"}
                <input
                  type="checkbox"
                  checked={!!draft[field.name]}
                  onchange={(e) => handleDraftChange(field.name, e.target.checked)}
                />
              {:else if field.type === "number"}
                <input
                  type="number"
                  value={draft[field.name] ?? 0}
                  oninput={(e) => handleDraftChange(field.name, parseInt(e.target.value) || 0)}
                />
              {:else if field.type === "tags"}
                <TagsField
                  value={draft[field.name] ?? []}
                  options={field.options ?? []}
                  onchange={(tags) => handleDraftChange(field.name, tags)}
                />
              {:else if field.type === "select"}
                <select
                  value={draft[field.name] ?? ""}
                  onchange={(e) => {
                    const val = e.target.value;
                    if (val === "") {
                      const { [field.name]: _, ...rest } = draft;
                      draft = rest;
                    } else {
                      handleDraftChange(field.name, val);
                    }
                  }}
                >
                  <option value="">—</option>
                  {#each (field.options ?? []).filter(opt =>
                    field.name !== "content_source" || opt.value !== currentSourcePath
                  ) as opt}
                    <option value={opt.value}>{opt.label}</option>
                  {/each}
                </select>
              {:else}
                <input
                  type="text"
                  value={draft[field.name] ?? ""}
                  oninput={(e) => handleDraftChange(field.name, e.target.value)}
                />
              {/if}
            </label>
          </div>
        {/each}
        <div class="dialog-actions">
          <button class="btn" onclick={closeModal}>{t('cancel')}</button>
          <button class="btn btn-primary" onclick={saveModal}>{t('save')}</button>
        </div>
      </div>
    </div>
  {/if}
{/if}
