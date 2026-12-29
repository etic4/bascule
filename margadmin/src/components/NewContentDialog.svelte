<script>
  import { createSection, createPage, checkSlug } from "../lib/api.js";
  import { refreshContent } from "../lib/stores/content.svelte.js";
  import { getContentTree } from "../lib/stores/content.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";
  import { slugify } from "../lib/utils/slugify.js";
  import Icon from "./Icon.svelte";

  const { mode, parentSection, onClose, oncreated } = $props();

  const content = getContentTree();

  let title = $state("");
  let slug = $state("");
  let slugManuallyEdited = $state(false);
  let error = $state("");
  let slugError = $state("");
  let checkTimer = null;

  // Auto-generate slug from title when not manually edited
  $effect(() => {
    const t = title;
    if (!slugManuallyEdited) {
      slug = slugify(t);
    }
  });

  // Debounced slug duplicate check
  $effect(() => {
    const s = slug;
    slugError = "";
    clearTimeout(checkTimer);
    if (!s.trim() || !parentSection) return;
    checkTimer = setTimeout(async () => {
      try {
        const result = await checkSlug(parentSection, s.trim());
        if (result.exists) {
          slugError = t('slug_exists');
        }
      } catch { /* ignore */ }
    }, 300);
    return () => clearTimeout(checkTimer);
  });

  function handleSlugInput(e) {
    slug = e.target.value;
    slugManuallyEdited = true;
  }

  // Find parent in content tree (supports nested paths like "blog/actualites")
  function findSection(tree, path) {
    const parts = path.split('/');
    let node = tree.find(s => s.name === parts[0]);
    if (node && parts.length > 1) {
      node = node.children?.find(c => c.is_section && c.name === parts[1]);
    }
    return node;
  }

  async function handleSubmit() {
    error = "";
    if (!title.trim()) {
      error = t('title_required');
      return;
    }
    const finalSlug = slug.trim() || slugify(title.trim());
    if (!finalSlug) {
      error = t('title_required');
      return;
    }
    if (slugError) return;

    try {
      const parent = findSection(content.tree, parentSection);
      if (mode === "subsection") {
        const subCount = parent?.children?.filter(c => c.is_section)?.length || 0;
        const autoWeight = (subCount + 1) * 10;
        await createSection(finalSlug, title.trim(), autoWeight, parentSection);
      } else {
        const pageCount = parent?.children?.filter(c => !c.is_section)?.length || 0;
        const autoWeight = (pageCount + 1) * 10;
        await createPage(parentSection, finalSlug, title.trim(), autoWeight);
      }
      await refreshContent();
      oncreated?.();
      onClose?.();
    } catch (e) {
      error = String(e);
    }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onClose?.(); }}>
  <div class="dialog">
    <h2>{mode === "subsection" ? t('new_subsection_title') : t('new_page_title')}</h2>

    <div class="form-group">
      <label>{t('title_label')}</label>
      <input type="text" bind:value={title} placeholder={t('title_placeholder')} />
    </div>

    <div class="form-group">
      <label class="slug-label-row">
        {t('slug_label')}
        <span class="slug-info-icon" title={t('slug_info')}>
          <Icon name="information" size={14} />
        </span>
      </label>
      <input type="text" value={slug} oninput={handleSlugInput} placeholder={t('slug_placeholder')} />
      {#if slugError}
        <div class="form-error">{slugError}</div>
      {/if}
    </div>

    {#if error}
      <div class="form-error">{error}</div>
    {/if}

    <div class="dialog-actions">
      <button class="btn" onclick={onClose}>{t('cancel')}</button>
      <button class="btn btn-primary" onclick={handleSubmit} disabled={!!slugError}>{t('create')}</button>
    </div>
  </div>
</div>
