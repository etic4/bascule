<script>
  import { tick } from "svelte";
  import { getContentTree, refreshContent, reorderSections, reorderPages } from "../lib/stores/content.svelte.js";
  import { getEditorState } from "../lib/stores/editor.svelte.js";
  import { getAuthState } from "../lib/stores/auth.svelte.js";
  import { snapshotStatus } from "../lib/stores/snapshotStatus.svelte.js";
  import { publishStatus } from "../lib/stores/publishStatus.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  function pendingTooltip(count) {
    const key = count === 1 ? "publish_pending_count" : "publish_pending_count_plural";
    return t(key).replace("{count}", count);
  }
  import { formatDateTime } from "../lib/utils/format.js";
  import { formatRelative } from "../lib/utils/relativeTime.js";
  import Icon from "./Icon.svelte";

  const { onSelect, onAdminNavigate, activeView = 'editor', onNewContent, open = true, onClose, isMobile = false } = $props();

  // Éviter animation au chargement initial
  let initialRender = $state(true);
  $effect(() => { requestAnimationFrame(() => { initialRender = false; }); });

  const content = getContentTree();
  const editor = getEditorState();
  const auth = getAuthState();

  // Sections dépliées : même état que les pages du serveur (sidebar.js)
  const STATE_KEY = 'bascule-sidebar';
  const savedState = () => JSON.parse(sessionStorage.getItem(STATE_KEY)) ?? {};
  const { 'menu:content': contentFold = false, 'menu:admin': adminFold = true, ...sectionFolds } = savedState().folds ?? {};
  let expandedSections = $state(sectionFolds);
  let contentExpanded = $state(contentFold);
  let adminExpanded = $state(adminFold);
  $effect(() => {
    const folds = { ...expandedSections, 'menu:content': contentExpanded, 'menu:admin': adminExpanded };
    sessionStorage.setItem(STATE_KEY, JSON.stringify({ ...savedState(), folds }));
  });

  let isAdminView = $derived(activeView.startsWith('admin'));

  /** Page générée par le serveur */
  async function openPage(name) {
    await tick(); // garder d'abord l'état de la barre latérale
    location.href = `/admin/${name}`;
  }

  function toggleContentTree() {
    contentExpanded = !contentExpanded;
  }

  // --- Snapshots ---
  let takingSnapshot = $state(false);
  let snapshotMessage = $state('');
  let now = $state(Date.now());

  $effect(() => {
    const id = setInterval(() => { now = Date.now(); }, 30_000);
    return () => clearInterval(id);
  });

  async function takeSnapshot() {
    takingSnapshot = true;
    snapshotMessage = '';
    try {
      const created = await snapshotStatus.take();
      snapshotMessage = t(created ? 'snapshot_taken' : 'snapshot_nothing_new');
    } catch (e) {
      // Un échec du snapshot lui-même est déjà signalé par snapshotStatus.
      if (!snapshotStatus.error) snapshotMessage = t('error_prefix', { msg: e });
    } finally {
      now = Date.now();
      takingSnapshot = false;
      setTimeout(() => { snapshotMessage = ''; }, 4000);
    }
  }

  // --- Context menu ---
  let contextMenu = $state(null); // { x, y, sectionPath, isSubsection }

  function showContextMenu(e, sectionPath, isSubsection = false) {
    e.stopPropagation();
    e.preventDefault();
    const rect = e.currentTarget.getBoundingClientRect();
    contextMenu = {
      x: rect.right + 4,
      y: rect.top,
      sectionPath,
      isSubsection,
    };
  }

  function handleContextAction(type) {
    if (contextMenu) {
      onNewContent?.(contextMenu.sectionPath, type);
    }
    contextMenu = null;
  }

  function closeContextMenu() {
    contextMenu = null;
  }

  // --- Sidebar resize ---
  let sidebarWidth = $state(parseInt(localStorage.getItem('bascule-sidebar-width')) || 256);
  let isResizing = $state(false);

  function startResize(e) {
    e.preventDefault();
    isResizing = true;
    const startX = e.clientX;
    const startWidth = sidebarWidth;

    function onMouseMove(e) {
      const newWidth = startWidth + (e.clientX - startX);
      const maxWidth = window.innerWidth * 0.3;
      sidebarWidth = Math.max(200, Math.min(maxWidth, newWidth));
    }

    function onMouseUp() {
      isResizing = false;
      localStorage.setItem('bascule-sidebar-width', String(sidebarWidth));
      document.removeEventListener('mousemove', onMouseMove);
      document.removeEventListener('mouseup', onMouseUp);
    }

    document.addEventListener('mousemove', onMouseMove);
    document.addEventListener('mouseup', onMouseUp);
  }

  // --- Drag and drop ---
  let dragType = $state(null); // "section" or "page"
  let dragIndex = $state(-1);
  let dragSection = $state(null); // section name for page DnD
  let dropIndex = $state(-1);
  let dropPosition = $state(null); // "before" or "after"

  function onSectionDragStart(e, index) {
    dragType = "section";
    dragIndex = index;
    dragSection = null;
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", "");
  }

  function onPageDragStart(e, sectionName, index) {
    dragType = "page";
    dragIndex = index;
    dragSection = sectionName;
    e.dataTransfer.effectAllowed = "move";
    e.dataTransfer.setData("text/plain", "");
  }

  function onSectionDragOver(e, index) {
    if (dragType !== "section") return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
    const rect = e.currentTarget.getBoundingClientRect();
    const mid = rect.top + rect.height / 2;
    dropIndex = index;
    dropPosition = e.clientY < mid ? "before" : "after";
  }

  function onPageDragOver(e, sectionName, index) {
    if (dragType !== "page" || dragSection !== sectionName) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "move";
    const rect = e.currentTarget.getBoundingClientRect();
    const mid = rect.top + rect.height / 2;
    dropIndex = index;
    dropPosition = e.clientY < mid ? "before" : "after";
  }

  function onSectionDrop(e, index) {
    e.preventDefault();
    if (dragType !== "section" || dragIndex === -1) return;
    let toIndex = dropPosition === "after" ? index + 1 : index;
    if (toIndex > dragIndex) toIndex--;
    if (toIndex !== dragIndex) {
      reorderSections(dragIndex, toIndex);
    }
    resetDrag();
  }

  function onPageDrop(e, sectionName, index) {
    e.preventDefault();
    if (dragType !== "page" || dragSection !== sectionName || dragIndex === -1) return;
    let toIndex = dropPosition === "after" ? index + 1 : index;
    if (toIndex > dragIndex) toIndex--;
    if (toIndex !== dragIndex) {
      reorderPages(sectionName, dragIndex, toIndex);
    }
    resetDrag();
  }

  function onDragEnd() {
    resetDrag();
  }

  function resetDrag() {
    dragType = null;
    dragIndex = -1;
    dragSection = null;
    dropIndex = -1;
    dropPosition = null;
  }

  // --- Tooltip on overflow ---
  function tooltipOnOverflow(node) {
    function update() {
      if (node.scrollWidth > node.clientWidth) {
        node.title = node.textContent.trim();
      } else {
        node.title = "";
      }
    }
    update();
    const ro = new ResizeObserver(update);
    ro.observe(node);
    return {
      destroy() {
        ro.disconnect();
      }
    };
  }

  function toggleSection(name) {
    expandedSections = { ...expandedSections, [name]: !expandedSections[name] };
  }

  function selectSection(node) {
    contentExpanded = true;
    onSelect?.(node.path.replace(/\/$/, "") + "/_index.md", node);
  }

  function selectPage(node) {
    contentExpanded = true;
    onSelect?.(node.path, node);
  }

  $effect(() => {
    refreshContent();
  });

</script>

<svelte:window onclick={() => { if (contextMenu) contextMenu = null; }} onkeydown={(e) => { if (e.key === 'Escape') contextMenu = null; }} />

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
  <aside class="sidebar" class:open class:resizing={isResizing} class:no-transition={initialRender} style={open && !isMobile ? `width: ${sidebarWidth}px` : ''}>
    <div class="sidebar-header">
      <div class="sidebar-header-actions">
        {#if isMobile}
          <button class="sidebar-close-btn" title={t('tooltip_toggle_sidebar')} onclick={onClose}>
            <Icon name="close" size={18} />
          </button>
        {/if}
      </div>
    </div>

    <!-- Admin nav entry (toggle) -->
    <button class="sidebar-nav-item" class:active={isAdminView} onclick={() => { adminExpanded = !adminExpanded; openPage(''); }}>
      <Icon name="dashboard" size={16} />
      {t('admin')}
      <span class="section-chevron" class:open={adminExpanded}>›</span>
    </button>

    {#if adminExpanded}
      <button class="sidebar-sub-item" onclick={() => openPage('activity')}>
        <Icon name="time" size={14} />
        {t('admin_activity')}
      </button>
      <button class="sidebar-sub-item" onclick={() => openPage('history')}>
        <Icon name="history" size={14} />
        {t('admin_history')}
      </button>
      <button class="sidebar-sub-item" class:active={activeView === 'admin:medias'} onclick={() => onAdminNavigate?.('admin:medias')}>
        <Icon name="image" size={14} />
        {t('admin_medias')}
      </button>
      {#if auth.isAdmin}
        <button class="sidebar-sub-item" onclick={() => openPage('users')}>
          <Icon name="group" size={14} />
          {t('admin_users')}
        </button>
      {/if}
      <button class="sidebar-sub-item" onclick={() => openPage('preferences')}>
        <Icon name="settings-3" size={14} />
        {t('admin_preferences')}
      </button>
    {/if}

    <!-- Content nav entry (toggle) -->
    <button class="sidebar-nav-item" class:active={activeView === 'editor'} onclick={toggleContentTree}>
      <Icon name="folder-3" size={16} />
      {t('content')}
      <span class="section-chevron" class:open={contentExpanded}>›</span>
    </button>

    {#if contentExpanded}

    {#if content.loading}
      <div class="sidebar-loading">{t('loading')}</div>
    {:else if content.error}
      <div class="sidebar-error">{content.error}</div>
    {:else}
      {#if content.tree.length > 0 && content.tree[0].path === '_index.md'}
        <button
          type="button"
          class="sidebar-section-title sidebar-home"
          class:active={editor.currentPath === '_index.md'}
          onclick={() => { contentExpanded = true; onSelect?.('_index.md', content.tree[0]); }}
        >
          <Icon name="home" size={14} />
          {content.tree[0].title || 'Home'}
          {#if publishStatus.isPending('_index.md')}
            <span class="sidebar-page-dot" data-testid="sidebar-page-dot" title={t('publish_state_modified_tooltip')} aria-hidden="true"></span>
          {/if}
        </button>
      {/if}
      {#each content.tree.filter(n => n.path !== '_index.md') as section, si}
        <div class="sidebar-section">
          <div
            class="sidebar-section-title"
            class:active={editor.currentPath?.includes(section.name + "/")}
            class:dragging={dragType === "section" && dragIndex === si}
            class:drop-before={dragType === "section" && dropIndex === si && dropPosition === "before"}
            class:drop-after={dragType === "section" && dropIndex === si && dropPosition === "after"}
            draggable="true"
            role="button"
            tabindex="0"
            ondragstart={(e) => onSectionDragStart(e, si)}
            ondragover={(e) => onSectionDragOver(e, si)}
            ondrop={(e) => onSectionDrop(e, si)}
            ondragend={onDragEnd}
            onclick={() => { toggleSection(section.name); selectSection(section); }}
          >
            <span class="drag-handle">⠿</span>
            <span class="sidebar-section-label" use:tooltipOnOverflow>{section.title || section.name}</span>
            {#if section.children.filter(c => !c.is_section).length > 0}
              <span class="section-badge">{section.children.filter(c => !c.is_section).length}</span>
            {/if}
            {#if publishStatus.pendingCountInSubtree(section) > 0}
              <span class="sidebar-pending-badge" data-testid="sidebar-pending-badge" title={pendingTooltip(publishStatus.pendingCountInSubtree(section))}>{publishStatus.pendingCountInSubtree(section)}</span>
            {/if}
            <button type="button" class="sidebar-section-add" title={t('tooltip_add_content')} onclick={(e) => { e.stopPropagation(); showContextMenu(e, section.name); }}>
              <Icon name="add" size={18} />
            </button>
            <span class="section-chevron" class:open={expandedSections[section.name]}>›</span>
          </div>
          {#if expandedSections[section.name]}
            {#each section.children.filter(c => !c.is_section) as page, pi}
              <button
                type="button"
                class="sidebar-page"
                class:active={editor.currentPath === page.path}
                class:draft={page.draft}
                class:dragging={dragType === "page" && dragSection === section.name && dragIndex === pi}
                class:drop-before={dragType === "page" && dragSection === section.name && dropIndex === pi && dropPosition === "before"}
                class:drop-after={dragType === "page" && dragSection === section.name && dropIndex === pi && dropPosition === "after"}
                draggable="true"
                ondragstart={(e) => onPageDragStart(e, section.name, pi)}
                ondragover={(e) => onPageDragOver(e, section.name, pi)}
                ondrop={(e) => onPageDrop(e, section.name, pi)}
                ondragend={onDragEnd}
                onclick={() => selectPage(page)}
                use:tooltipOnOverflow
              >
                <span class="drag-handle">⠿</span>
                {page.title || page.name}
                {#if publishStatus.isPending(page.path)}
                  <span class="sidebar-page-dot" data-testid="sidebar-page-dot" title={t('publish_state_modified_tooltip')} aria-hidden="true"></span>
                {/if}
              </button>
            {/each}
            {#each section.children.filter(c => c.is_section) as sub}
              {@const subKey = section.name + '/' + sub.name}
              <div
                class="sidebar-subsection-title"
                class:active={editor.currentPath?.includes(subKey + "/")}
                role="button"
                tabindex="0"
                onclick={() => { toggleSection(subKey); selectSection(sub); }}
              >
                <span class="sidebar-section-label" use:tooltipOnOverflow>{sub.title || sub.name}</span>
                {#if sub.children.length > 0}
                  <span class="section-badge">{sub.children.length}</span>
                {/if}
                {#if publishStatus.pendingCountInSubtree(sub) > 0}
                  <span class="sidebar-pending-badge" data-testid="sidebar-pending-badge" title={pendingTooltip(publishStatus.pendingCountInSubtree(sub))}>{publishStatus.pendingCountInSubtree(sub)}</span>
                {/if}
                <button type="button" class="sidebar-section-add" title={t('tooltip_add_content')} onclick={(e) => { e.stopPropagation(); showContextMenu(e, subKey, true); }}>
                  <Icon name="add" size={18} />
                </button>
                <span class="section-chevron" class:open={expandedSections[subKey]}>›</span>
              </div>
              {#if expandedSections[subKey]}
                {#each sub.children as subPage}
                  <button
                    type="button"
                    class="sidebar-page sidebar-subsection-page"
                    class:active={editor.currentPath === subPage.path}
                    class:draft={subPage.draft}
                    onclick={() => selectPage(subPage)}
                    use:tooltipOnOverflow
                  >
                    {subPage.title || subPage.name}
                    {#if publishStatus.isPending(subPage.path)}
                      <span class="sidebar-page-dot" data-testid="sidebar-page-dot" title={t('publish_state_modified_tooltip')} aria-hidden="true"></span>
                    {/if}
                  </button>
                {/each}
              {/if}
            {/each}
          {/if}
        </div>
      {/each}
    {/if}
    {/if}

    <!-- Context menu -->
    {#if contextMenu}
      <div class="sidebar-context-menu" style="top: {contextMenu.y}px; left: {contextMenu.x}px" onclick={(e) => e.stopPropagation()}>
        <button onclick={() => handleContextAction('page')}>
          <Icon name="file-add" size={14} />
          {t('new_page_ctx')}
        </button>
        {#if !contextMenu.isSubsection}
          <button onclick={() => handleContextAction('subsection')}>
            <Icon name="folder-add" size={14} />
            {t('new_subsection_ctx')}
          </button>
        {/if}
      </div>
    {/if}

    <div class="sidebar-snapshot">
      {#if snapshotStatus.unavailable}
        <div class="sidebar-snapshot-error">⚠ {t('snapshot_unavailable')}</div>
      {:else}
        <div class="sidebar-snapshot-last" title={snapshotStatus.last ? formatDateTime(snapshotStatus.last.created_at) : ''}>
          {snapshotStatus.last
            ? t('snapshot_last', { when: formatRelative(snapshotStatus.last.created_at, now) })
            : t('snapshot_none')}
        </div>
        {#if snapshotStatus.error}
          <div class="sidebar-snapshot-error" title={formatDateTime(snapshotStatus.errorAt)}>
            ⚠ {t('snapshot_failed', { msg: snapshotStatus.error })}
          </div>
        {/if}
        <button type="button" class="btn btn-small" disabled={takingSnapshot} onclick={takeSnapshot}>
          {t('snapshot_take')}
        </button>
        {#if snapshotMessage}
          <div class="sidebar-snapshot-message" role="status">{snapshotMessage}</div>
        {/if}
      {/if}
    </div>

    <div class="sidebar-resize-handle" onmousedown={startResize}></div>
  </aside>
