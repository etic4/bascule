<script>
  import { untrack } from "svelte";
  import Sidebar from "./components/Sidebar.svelte";
  import FrontMatterForm from "./components/FrontMatterForm.svelte";
  import Toolbar from "./components/Toolbar.svelte";
  import Editor from "./components/Editor.svelte";
  import BuildPanel from "./components/BuildPanel.svelte";
  import PreviewPanel from "./components/PreviewPanel.svelte";
  import NewContentDialog from "./components/NewContentDialog.svelte";
  import ConfirmDialog from "./components/ConfirmDialog.svelte";
  import LoginScreen from "./components/LoginScreen.svelte";
  import SetupScreen from "./components/SetupScreen.svelte";
  import WelcomeScreen from "./components/WelcomeScreen.svelte";
  import ChangePasswordDialog from "./components/ChangePasswordDialog.svelte";
  import AdminDashboard from "./components/AdminDashboard.svelte";
  import AdminActivityPage from "./components/AdminActivityPage.svelte";
  import AdminHistoryPage from "./components/AdminHistoryPage.svelte";
  import PageHistoryDialog from "./components/PageHistoryDialog.svelte";
  import AdminMediasPage from "./components/AdminMediasPage.svelte";
  import AdminUsersPage from "./components/AdminUsersPage.svelte";
  import AdminPreferencesPage from "./components/AdminPreferencesPage.svelte";
  import { readFile, writeFile, deleteContent, buildSite, previewPage, previewSiteBuild } from "./lib/api.js";
  import { sourceToFilePath } from "./lib/contentUtils.js";
  import { getEditorState, setCurrentFile, setSaving, setClean, updateHash } from "./lib/stores/editor.svelte.js";
  import { refreshContent, getContentTree } from "./lib/stores/content.svelte.js";
  import { loadSiteInfo, getSiteInfoState } from "./lib/stores/siteinfo.svelte.js";
  import { getAuthState, checkSession, logout, skipAuth } from "./lib/stores/auth.svelte.js";
  import { serializeMarkdown } from "./lib/editor/markdown.js";
  import { t, initLocale } from "./lib/stores/i18n.svelte.js";
  import { initTheme } from "./lib/stores/theme.svelte.js";
  import { publishStatus } from "./lib/stores/publishStatus.svelte.js";
  import { gitStatus } from "./lib/stores/gitStatus.svelte.js";
  import { snapshotStatus } from "./lib/stores/snapshotStatus.svelte.js";
  import { startHeartbeat, stopHeartbeat } from "./lib/stores/heartbeat.svelte.js";
  import PublishTimestamps from "./components/PublishTimestamps.svelte";
  import ReadOnlyEditor from "./components/ReadOnlyEditor.svelte";
  import Icon from "./components/Icon.svelte";
  import LinkTooltip from "./components/LinkTooltip.svelte";
  import { removeLink } from "./lib/editor/setup.js";
  import { TextSelection } from "prosemirror-state";

  const editorState = getEditorState();
  const siteInfoState = getSiteInfoState();
  const auth = getAuthState();
  const content = getContentTree();

  // Vérifier la session et init locale au démarrage (une seule fois)
  $effect(() => {
    untrack(() => {
      checkSession();
      initLocale();
      initTheme();
    });
  });

  // Charger les données quand l'utilisateur est authentifié.
  // Les pollings (publishStatus, gitStatus, snapshotStatus, heartbeat) sont pilotés
  // ici au niveau app pour être strictement alignés sur l'état de session.
  $effect(() => {
    if (auth.isAuthenticated) {
      loadSiteInfo();
      const stopPublishStatus = publishStatus.startPolling();
      const stopGitStatus = gitStatus.startPolling();
      const stopSnapshotStatus = snapshotStatus.startPolling();
      startHeartbeat();
      return () => {
        stopPublishStatus?.();
        stopGitStatus?.();
        stopSnapshotStatus?.();
        stopHeartbeat();
      };
    }
  });

  let showSetupForm = $state(false);
  let editorView = $state(null);
  let txCount = $state(0);
  let showPreview = $state(false);
  let previewSiteBuilding = $state(false);
  let previewWatching = $state(false);
  let previewRebuildTimer = null;
  let previewWindow = $state(null);
  let statusMessage = $state("");
  let statusIsError = $state(false);
  let showConflictReload = $state(false);
  let sourceBody = $state(null);

  // Fetch source content when content_source is set
  $effect(() => {
    const cs = editorState.frontMatter?.content_source;
    if (!cs) { sourceBody = null; return; }
    const path = sourceToFilePath(cs, content.tree);
    if (!path) { sourceBody = null; return; }
    const controller = new AbortController();
    readFile(path).then(({ body }) => {
      if (!controller.signal.aborted) sourceBody = body;
    }).catch(() => { if (!controller.signal.aborted) sourceBody = null; });
    return () => controller.abort();
  });

  // Link tooltip + edit
  let linkTooltipData = $state(null);
  let linkEditRequest = $state(null);

  function handleLinkClick(data) {
    linkTooltipData = data;
  }

  function handleLinkEdit() {
    if (!linkTooltipData || !editorView) return;
    const { href, title, from, to } = linkTooltipData;
    // Select the link range so insertLink will replace it
    const tr = editorView.state.tr.setSelection(
      TextSelection.create(editorView.state.doc, from, to)
    );
    editorView.dispatch(tr);
    const text = editorView.state.doc.textBetween(from, to);
    linkEditRequest = { href, title, text };
    linkTooltipData = null;
  }

  function handleLinkRemove() {
    if (!linkTooltipData || !editorView) return;
    removeLink(editorView, linkTooltipData.from, linkTooltipData.to);
    linkTooltipData = null;
  }

  function handleLinkEditHandled() {
    linkEditRequest = null;
  }

  // Active view
  let activeView = $state('admin'); // 'admin' | 'admin:activity' | 'admin:history' | 'admin:medias' | 'admin:users' | 'admin:preferences' | 'editor'
  let isAdminView = $derived(activeView.startsWith('admin'));

  async function handleFileNavigate(filePath) {
    const editorPath = filePath.startsWith('content/') ? filePath.slice('content/'.length) : filePath;
    activeView = 'editor';
    await handleSelect(editorPath);
  }

  function handleAdminNavigate(view) {
    activeView = view;
    setCurrentFile(null, null, '');
    if (isMobile) sidebarOpen = false;
  }

  // User menu
  let showUserMenu = $state(false);
  let showChangePassword = $state(false);
  let userMenuBtnEl = $state(null);
  let dropdownStyle = $state('');

  // Responsive sidebar
  let isMobile = $state(window.matchMedia('(max-width: 768px)').matches);
  let sidebarOpen = $state(!isMobile);

  $effect(() => {
    const mql = window.matchMedia('(max-width: 768px)');
    const onChange = (e) => { isMobile = e.matches; };
    mql.addEventListener('change', onChange);
    return () => mql.removeEventListener('change', onChange);
  });

  // Auto-fermer/ouvrir en changeant de mode
  $effect(() => {
    if (isMobile) {
      sidebarOpen = false;
    } else {
      sidebarOpen = true;
    }
  });

  // Cleanup preview timer on unmount
  $effect(() => {
    return () => {
      clearTimeout(previewRebuildTimer);
    };
  });

  // Auto-rebuild preview quand le contenu change
  $effect(() => {
    // S'abonner aux changements de body et frontMatter (pas dirty, qui ne transite qu'une fois)
    const _body = editorState.body;
    const _fm = editorState.frontMatter;
    if (editorState.currentPath) {
      untrack(() => triggerPreviewRebuild());
    }
  });

  // Dialog
  let showDialog = $state(false);
  let dialogMode = $state("page");
  let dialogParentSection = $state('');
  let showConfirmDelete = $state(false);
  let showHistory = $state(false);

  // Garde navigation — changements non sauvegardés
  let showUnsavedGuard = $state(false);
  let showUnsavedPublish = $state(false);
  let pendingNavigationPath = $state(null);

  async function navigateTo(path) {
    try {
      const { front_matter, body, hash } = await readFile(path);
      setCurrentFile(path, front_matter, body, hash);
      statusMessage = "";
      statusIsError = false;
      showConflictReload = false;
    } catch (e) {
      statusMessage = t('error_prefix', { msg: e });
      statusIsError = true;
    }
  }

  async function handleSelect(path) {
    if (editorState.dirty) {
      pendingNavigationPath = path;
      showUnsavedGuard = true;
      return;
    }
    await navigateTo(path);
  }

  async function handleSaveAndNavigate() {
    showUnsavedGuard = false;
    await handleSave();
    if (pendingNavigationPath) {
      await navigateTo(pendingNavigationPath);
      pendingNavigationPath = null;
    }
  }

  function handleStayOnPage() {
    showUnsavedGuard = false;
    pendingNavigationPath = null;
  }

  async function handleDiscardAndNavigate() {
    showUnsavedGuard = false;
    if (pendingNavigationPath) {
      await navigateTo(pendingNavigationPath);
      pendingNavigationPath = null;
    }
  }

  async function handleSave() {
    if (!editorState.currentPath || !editorState.frontMatter) return;
    setSaving(true);
    showConflictReload = false;

    try {
      // Récupérer le markdown depuis ProseMirror si l'éditeur est actif
      let body = editorState.body;
      if (editorView) {
        body = serializeMarkdown(editorView.state.doc);
      }

      const result = await writeFile(editorState.currentPath, editorState.frontMatter, body, editorState.hash);
      if (result?.hash) updateHash(result.hash);
      setClean();
      triggerPreviewRebuild();
      statusMessage = t('saved');
      statusIsError = false;
      setTimeout(() => { if (statusMessage === t('saved')) statusMessage = ""; }, 2000);
    } catch (e) {
      statusIsError = true;
      if (e.status === 409) {
        statusMessage = t('error_conflict');
        showConflictReload = true;
      } else {
        statusMessage = t('error_save', { msg: e });
      }
    } finally {
      setSaving(false);
    }
  }

  async function handlePublish() {
    if (editorState.dirty) {
      showUnsavedPublish = true;
      return;
    }
    await doPublish();
  }

  async function doPublish() {
    statusMessage = t('publishing');
    try {
      await buildSite();
      snapshotStatus.refresh();
      statusMessage = t('publish_built');
      setTimeout(() => { if (statusMessage === t('publish_built')) statusMessage = ""; }, 2000);
    } catch (e) {
      statusMessage = t('publish_error') + ' : ' + e;
      setTimeout(() => { if (statusMessage.startsWith(t('publish_error'))) statusMessage = ""; }, 3000);
    }
  }

  async function handleSaveAndPublish() {
    showUnsavedPublish = false;
    await handleSave();
    await doPublish();
  }

  function handleDelete() {
    if (!editorState.currentPath) return;
    showConfirmDelete = true;
  }

  async function confirmDelete() {
    showConfirmDelete = false;
    try {
      await deleteContent(editorState.currentPath);
      setCurrentFile(null, null, "");
      await refreshContent();
      triggerPreviewRebuild();
      statusMessage = t('deleted');
    } catch (e) {
      statusMessage = t('error_delete', { msg: e });
    }
  }

  async function handlePageRestored() {
    showHistory = false;
    await navigateTo(editorState.currentPath);
    if (statusIsError) return;
    await refreshContent();
    const message = t('page_restored');
    statusMessage = message;
    setTimeout(() => { if (statusMessage === message) statusMessage = ""; }, 4000);
  }

  async function handleHistoryRestored() {
    await Promise.all([refreshContent(), loadSiteInfo()]);
  }

  function handleNewContent(sectionPath, type) {
    dialogMode = type;
    dialogParentSection = sectionPath;
    showDialog = true;
  }

  async function handlePreviewSite() {
    if (previewWatching) {
      // Stop watching
      clearTimeout(previewRebuildTimer);
      previewRebuildTimer = null;
      previewWatching = false;
      return;
    }

    previewSiteBuilding = true;
    try {
      const path = editorState.currentPath || '';
      const fm = editorState.frontMatter;
      let body = editorState.body;
      if (editorView) {
        body = serializeMarkdown(editorView.state.doc);
      }
      await previewSiteBuild(path, fm, body);
      const win = window.open('/_preview/', '_blank');
      if (!win) {
        statusMessage = t('error_prefix', { msg: 'Popup blocked' });
        return;
      }
      previewWindow = win;
      previewWatching = true;
    } catch (e) {
      statusMessage = t('error_prefix', { msg: e });
    } finally {
      previewSiteBuilding = false;
    }
  }

  function triggerPreviewRebuild() {
    if (!previewWatching) return;
    if (previewWindow?.closed) {
      previewWatching = false;
      previewWindow = null;
      clearTimeout(previewRebuildTimer);
      previewRebuildTimer = null;
      return;
    }
    clearTimeout(previewRebuildTimer);
    previewRebuildTimer = setTimeout(async () => {
      try {
        const path = editorState.currentPath;
        const fm = editorState.frontMatter;
        let body = editorState.body;
        if (editorView) {
          body = serializeMarkdown(editorView.state.doc);
        }
        await previewSiteBuild(path, fm, body);
        if (previewWindow && !previewWindow.closed) {
          previewWindow.location.reload();
        }
      } catch (e) {
        console.error('Preview rebuild error:', e);
      }
    }, 2000);
  }

  async function handleLogout() {
    showUserMenu = false;
    clearTimeout(previewRebuildTimer);
    previewRebuildTimer = null;
    previewWatching = false;
    previewWindow = null;
    await logout();
  }

  // Ctrl+S pour sauvegarder
  function handleKeydown(e) {
    if ((e.ctrlKey || e.metaKey) && e.key === "s") {
      e.preventDefault();
      handleSave();
    }
  }

  function toggleUserMenu() {
    showUserMenu = !showUserMenu;
    if (showUserMenu && userMenuBtnEl) {
      const rect = userMenuBtnEl.getBoundingClientRect();
      dropdownStyle = `top: ${rect.bottom + 4}px; right: ${window.innerWidth - rect.right}px;`;
    }
  }

  // Fermer le user menu quand on clique ailleurs
  function handleGlobalClick(e) {
    if (showUserMenu && !e.target.closest('.user-menu-container')) {
      showUserMenu = false;
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} onclick={handleGlobalClick} />

{#if auth.loading}
  <div class="loading-screen">
    <div class="loading-spinner"></div>
  </div>
{:else if auth.needsSetup && !showSetupForm}
  <WelcomeScreen onSkip={skipAuth} onCreateUser={() => showSetupForm = true} />
{:else if auth.needsSetup && showSetupForm}
  <SetupScreen onBack={() => showSetupForm = false} />
{:else if !auth.isAuthenticated}
  <LoginScreen />
{:else}

  <div class="app-layout">
    {#if sidebarOpen && isMobile}
      <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
      <div class="sidebar-overlay" onclick={() => sidebarOpen = false}></div>
    {/if}
    <Sidebar
      onSelect={(path) => { activeView = 'editor'; if (isMobile) sidebarOpen = false; handleSelect(path); }}
      onAdminSelect={() => { activeView = 'admin'; setCurrentFile(null, null, ''); }}
      onAdminNavigate={handleAdminNavigate}
      {activeView}
      {isMobile}
      onNewContent={handleNewContent}
      open={sidebarOpen}
      onClose={() => sidebarOpen = false}
    />

    <div class="main-content">
      <div class="status-bar">
        <button class="sidebar-toggle" title={t('tooltip_toggle_sidebar')} onclick={() => sidebarOpen = !sidebarOpen}>
          <Icon name="menu" />
        </button>
        {#if activeView === 'editor'}
          <button class="btn" class:active={showPreview} title={t('tooltip_preview_page')} onclick={() => showPreview = !showPreview} disabled={!editorState.currentPath}>
            <Icon name="layout-right-2" size={16} />
            <span class="btn-label">{t('preview_page')}</span>
          </button>
          <button class="btn" class:active={previewWatching}
            title={previewWatching ? t('tooltip_preview_site_stop') : t('tooltip_preview_site')}
            onclick={handlePreviewSite}
            disabled={previewSiteBuilding}>
            <Icon name="globe" size={16} />
            <span class="btn-label">
              {previewSiteBuilding ? t('preview_site_building') : previewWatching ? t('preview_site_stop') : t('preview_site')}
            </span>
          </button>
          <button class="btn" title={t('tooltip_page_history')} onclick={() => showHistory = true} disabled={!editorState.currentPath} data-testid="history-btn">
            <Icon name="history" size={16} />
            <span class="btn-label">{t('page_history')}</span>
          </button>
          <button class="btn btn-publish" title={t('tooltip_publish')} onclick={handlePublish} data-testid="publish-btn">
            <Icon name="send-plane" size={16} />
            <span class="btn-label">{t('publish')}</span>
            {#if publishStatus.pendingCount > 0}
              <span
                class="publish-pending-count"
                data-testid="publish-pending-count"
                title={publishStatus.pendingCount === 1
                  ? t('publish_pending_count').replace('{count}', publishStatus.pendingCount)
                  : t('publish_pending_count_plural').replace('{count}', publishStatus.pendingCount)}
              >{publishStatus.pendingCount}</span>
            {/if}
          </button>
        {/if}

        <div class="spacer"></div>

        {#if activeView === 'editor'}
          <PublishTimestamps />
        {/if}

        {#if statusMessage}
          <span class="status-text" class:error={statusIsError}>{statusMessage}</span>
          {#if showConflictReload}
            <button class="btn btn-reload" onclick={() => { showConflictReload = false; statusMessage = ''; statusIsError = false; navigateTo(editorState.currentPath); }}>{t('reload')}</button>
          {/if}
        {/if}

        <!-- User menu -->
        <div class="user-menu-container">
          <button bind:this={userMenuBtnEl} class="btn user-menu-btn" onclick={toggleUserMenu} title={auth.user?.username}>
            <Icon name="user" size={16} />
            <span class="btn-label">{auth.user?.username}</span>
          </button>
          {#if showUserMenu}
            <div class="user-dropdown" style={dropdownStyle}>
              {#if auth.hasToken}
                <button onclick={() => { showUserMenu = false; showChangePassword = true; }}>
                  <Icon name="lock" size={16} />
                  {t('change_password')}
                </button>
                <button onclick={handleLogout}>
                  <Icon name="logout-box" size={16} />
                  {t('user_menu_logout')}
                </button>
              {/if}
            </div>
          {/if}
        </div>
      </div>

      {#if activeView === 'admin'}
        <AdminDashboard onNavigate={(view) => { activeView = view; }} onFileNavigate={handleFileNavigate} />
      {:else if activeView === 'admin:activity'}
        <AdminActivityPage onFileClick={handleFileNavigate} />
      {:else if activeView === 'admin:history'}
        <AdminHistoryPage onRestored={handleHistoryRestored} />
      {:else if activeView === 'admin:medias'}
        <AdminMediasPage />
      {:else if activeView === 'admin:users'}
        <AdminUsersPage />
      {:else if activeView === 'admin:preferences'}
        <AdminPreferencesPage />
      {:else}
        <div class="editor-and-preview">
          <div class="editor-column">
            <FrontMatterForm onSave={handleSave} onDelete={handleDelete} onNavigate={handleFileNavigate} />
            {#if !editorState.frontMatter?.content_source}
              <Toolbar view={editorView} {txCount} linkEdit={linkEditRequest} onLinkEditHandled={handleLinkEditHandled} />
              <Editor bind:editorView bind:txCount onLinkClick={handleLinkClick} />
            {:else}
              <div class="content-source-notice">
                <Icon name="link" size={24} />
                <p>{t('content_source_notice')}</p>
              </div>
              {#if sourceBody}
                <ReadOnlyEditor body={sourceBody} />
              {:else if sourceBody === ""}
                <div class="content-source-notice">
                  <p>{t('content_source_empty')}</p>
                </div>
              {/if}
            {/if}
          </div>
          <PreviewPanel visible={showPreview} editorView={editorView} />
        </div>

        <BuildPanel />

        {#if linkTooltipData}
          <LinkTooltip
            href={linkTooltipData.href}
            title={linkTooltipData.title}
            coords={linkTooltipData.coords}
            onEdit={handleLinkEdit}
            onRemove={handleLinkRemove}
            onClose={() => linkTooltipData = null}
          />
        {/if}
      {/if}
    </div>
  </div>

  {#if showDialog}
    <NewContentDialog mode={dialogMode} parentSection={dialogParentSection} onClose={() => showDialog = false} oncreated={triggerPreviewRebuild} />
  {/if}

  {#if showConfirmDelete}
    <ConfirmDialog
      message={t('confirm_delete', { path: editorState.currentPath })}
      onConfirm={confirmDelete}
      onCancel={() => showConfirmDelete = false}
    />
  {/if}

  {#if showHistory && editorState.currentPath}
    <PageHistoryDialog
      path={`content/${editorState.currentPath}`}
      dirty={editorState.dirty}
      onRestored={handlePageRestored}
      onClose={() => showHistory = false}
    />
  {/if}

  {#if showUnsavedGuard}
    <div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) handleStayOnPage(); }}>
      <div class="dialog confirm-dialog">
        <p>{t('unsaved_changes_message')}</p>
        <div class="dialog-actions">
          <button class="btn btn-danger" onclick={handleDiscardAndNavigate}>{t('unsaved_discard')}</button>
          <button class="btn" onclick={handleStayOnPage}>{t('unsaved_stay')}</button>
          <button class="btn btn-primary" onclick={handleSaveAndNavigate}>{t('unsaved_save_and_navigate')}</button>
        </div>
      </div>
    </div>
  {/if}

  {#if showUnsavedPublish}
    <div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) { showUnsavedPublish = false; } }}>
      <div class="dialog confirm-dialog">
        <p>{t('unsaved_changes_message')}</p>
        <div class="dialog-actions">
          <button class="btn" onclick={() => showUnsavedPublish = false}>{t('cancel')}</button>
          <button class="btn btn-primary" onclick={handleSaveAndPublish}>{t('unsaved_save_and_publish')}</button>
        </div>
      </div>
    </div>
  {/if}

  {#if showChangePassword}
    <ChangePasswordDialog onClose={() => showChangePassword = false} />
  {/if}
{/if}
