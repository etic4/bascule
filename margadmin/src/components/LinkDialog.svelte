<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<script>
  import { t } from "../lib/stores/i18n.svelte.js";
  import Icon from "./Icon.svelte";

  const {
    href: initialHref = "",
    title: initialTitle = "",
    text: initialText = "",
    contentTree = [],
    headings = [],
    onSubmit,
    onCancel,
  } = $props();

  // Detect link type from initial href
  const isInitialInternal = initialHref.startsWith("@/");
  const isInitialAnchor = initialHref.startsWith("#");
  let mode = $state(isInitialAnchor ? "anchor" : isInitialInternal ? "internal" : "external");
  let href = $state(isInitialInternal || isInitialAnchor ? "" : initialHref);
  let title = $state(initialTitle);
  let text = $state(initialText);
  let selectedPath = $state(isInitialInternal ? initialHref : "");
  let selectedAnchor = $state(isInitialAnchor ? initialHref : "");
  let hrefEl = $state(null);

  // Expand sections that contain the pre-selected page
  let expandedSections = $state({});
  $effect(() => {
    if (isInitialInternal && selectedPath) {
      for (const section of contentTree) {
        if (section.path === '_index.md') continue;
        const sectionRef = pathToRef(section.path);
        if (selectedPath === sectionRef) break;
        for (const page of (section.children || [])) {
          if (pathToRef(page.path) === selectedPath) {
            expandedSections[section.name] = true;
            break;
          }
        }
      }
    }
  });

  $effect(() => {
    if (mode === "external") hrefEl?.focus();
  });

  function pathToRef(path) {
    if (path === '_index.md') return '@/';
    // Section: "blog/" → "@/blog"
    if (path.endsWith('/')) return '@/' + path.slice(0, -1);
    // Page: "blog/premier-article.md" → "@/blog/premier-article"
    return '@/' + path.replace(/\.md$/, '');
  }

  function selectItem(path) {
    selectedPath = pathToRef(path);
  }

  function toggleSection(name) {
    expandedSections = { ...expandedSections, [name]: !expandedSections[name] };
  }

  function computedHref() {
    if (mode === "anchor") return selectedAnchor;
    return mode === "internal" ? selectedPath : href;
  }

  function canSubmit() {
    if (mode === "anchor") return !!selectedAnchor;
    return mode === "internal" ? !!selectedPath : !!href;
  }

  function submit() {
    if (canSubmit()) onSubmit(computedHref(), title, text);
  }

  function handleKeydown(e) {
    if (e.key === 'Escape') onCancel?.();
    if (e.key === 'Enter') submit();
  }
</script>

<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onCancel?.(); }}>
  <div class="dialog link-dialog">
    <h2>{t('link')}</h2>

    <!-- Mode toggle -->
    <div class="link-mode-toggle">
      <button
        type="button"
        class="link-mode-btn"
        class:active={mode === "external"}
        onclick={() => mode = "external"}
      >
        <Icon name="globe" size={14} />
        {t('link_type_external')}
      </button>
      <button
        type="button"
        class="link-mode-btn"
        class:active={mode === "internal"}
        onclick={() => mode = "internal"}
      >
        <Icon name="link" size={14} />
        {t('link_type_internal')}
      </button>
      <button
        type="button"
        class="link-mode-btn"
        class:active={mode === "anchor"}
        onclick={() => mode = "anchor"}
      >
        <Icon name="anchor" size={14} />
        {t('link_type_anchor')}
      </button>
    </div>

    <!-- External mode: URL input -->
    {#if mode === "external"}
      <div class="form-group">
        <label>{t('link_url')}</label>
        <input type="text" bind:this={hrefEl} bind:value={href}
          placeholder={t('link_placeholder')}
          onkeydown={handleKeydown}
        />
      </div>
    {:else if mode === "internal"}
      <!-- Internal mode: page selector -->
      <div class="form-group">
        <label>{t('link_select_page')}</label>
        <div class="link-page-list">
          {#each contentTree as item}
            {#if item.path === '_index.md'}
              <button
                type="button"
                class="link-page-item"
                class:selected={selectedPath === '@/'}
                onclick={() => selectItem(item.path)}
              >
                <Icon name="home" size={14} />
                {item.title || 'Home'}
              </button>
            {:else}
              <button
                type="button"
                class="link-page-item link-section-item"
                class:selected={selectedPath === pathToRef(item.path)}
                onclick={() => { selectItem(item.path); toggleSection(item.name); }}
              >
                {#if item.children?.length > 0}
                  <span class="link-chevron" class:open={expandedSections[item.name]}>›</span>
                {/if}
                {item.title || item.name}
              </button>
              {#if expandedSections[item.name] && item.children}
                {#each item.children as page}
                  <button
                    type="button"
                    class="link-page-item link-child-item"
                    class:selected={selectedPath === pathToRef(page.path)}
                    onclick={() => selectItem(page.path)}
                  >
                    {page.title || page.name}
                  </button>
                {/each}
              {/if}
            {/if}
          {/each}
        </div>
      </div>
    {:else}
      <!-- Anchor mode: heading selector -->
      <div class="form-group">
        <label>{t('link_select_heading')}</label>
        <div class="link-page-list">
          {#each headings as h}
            <button
              type="button"
              class="link-page-item link-anchor-item"
              class:selected={selectedAnchor === '#' + h.slug}
              style="padding-left: {12 + (h.level - 2) * 20}px"
              onclick={() => selectedAnchor = '#' + h.slug}
            >
              <span class="anchor-level">H{h.level}</span>
              <span class="anchor-content">
                <span class="anchor-text">{h.text}</span>
                <span class="anchor-slug">#{h.slug}</span>
              </span>
            </button>
          {/each}
          {#if headings.length === 0}
            <div class="link-page-item link-anchor-empty">
              {t('link_no_headings')}
            </div>
          {/if}
        </div>
      </div>
    {/if}

    <!-- Link text -->
    <div class="form-group">
      <label>{t('link_text')}</label>
      <input type="text" bind:value={text}
        placeholder={t('link_text_placeholder')}
        onkeydown={handleKeydown}
      />
    </div>

    <!-- Title HTML (tooltip) -->
    <div class="form-group">
      <label>{t('link_title')}</label>
      <input type="text" bind:value={title}
        placeholder={t('link_tooltip')}
        onkeydown={handleKeydown}
      />
    </div>

    <div class="dialog-actions">
      <button class="btn" onclick={onCancel}>{t('cancel')}</button>
      <button class="btn btn-primary" onclick={submit} disabled={!canSubmit()}>{t('ok')}</button>
    </div>
  </div>
</div>

<style>
  .link-dialog {
    min-width: 460px;
    max-width: 37.5rem;
  }

  .link-mode-toggle {
    display: flex;
    gap: 6px;
    margin-bottom: 16px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 3px;
    background: var(--bg-hover);
  }

  .link-mode-btn {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 6px 12px;
    border: none;
    border-radius: var(--radius);
    background: none;
    font-size: var(--font-size-sm);
    font-family: inherit;
    font-weight: var(--font-weight-medium);
    color: var(--text-secondary);
    cursor: pointer;
    transition: all var(--transition-fast);
  }

  .link-mode-btn:hover {
    color: var(--text);
  }

  .link-mode-btn.active {
    background: var(--bg-card);
    color: var(--text);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
  }

  .link-page-list {
    max-height: 200px;
    overflow-y: auto;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg);
  }

  .link-page-item {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 7px 12px;
    border: none;
    border-bottom: 1px solid var(--border-subtle);
    background: none;
    font-size: var(--font-size-sm);
    font-family: inherit;
    color: var(--text);
    cursor: pointer;
    text-align: left;
    transition: background var(--transition-fast);
  }

  .link-page-item:last-child {
    border-bottom: none;
  }

  .link-page-item:hover {
    background: var(--bg-hover);
  }

  .link-page-item.selected {
    background: var(--accent-subtle);
    color: var(--accent);
    font-weight: var(--font-weight-medium);
  }

  .link-child-item {
    padding-left: 32px;
  }

  .link-chevron {
    display: inline-block;
    transition: transform var(--transition-fast);
    font-size: 14px;
    color: var(--text-tertiary);
  }

  .link-chevron.open {
    transform: rotate(90deg);
  }

  .link-anchor-item {
    gap: 8px;
  }

  .anchor-level {
    font-size: 11px;
    font-weight: 600;
    color: var(--text-tertiary);
    min-width: 24px;
    flex-shrink: 0;
  }

  .anchor-content {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    overflow: hidden;
  }

  .anchor-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .anchor-slug {
    font-size: 11px;
    color: var(--text-tertiary);
    flex-shrink: 0;
    font-family: monospace;
  }

  .link-anchor-empty {
    color: var(--text-tertiary);
    cursor: default;
    font-style: italic;
  }

  .link-anchor-empty:hover {
    background: none;
  }
</style>
