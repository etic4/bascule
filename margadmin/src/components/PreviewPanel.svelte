<script>
  import { previewPage } from "../lib/api.js";
  import { getEditorState } from "../lib/stores/editor.svelte.js";
  import { serializeMarkdown } from "../lib/editor/markdown.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  const editorState = getEditorState();

  let { visible = false, editorView = null } = $props();
  let loading = $state(false);
  let blobUrl = $state(null);
  let debounceTimer = null;

  // Resize state
  let panelWidth = $state(null);
  let resizing = $state(false);
  let panelEl = $state(null);

  function onResizeStart(e) {
    e.preventDefault();
    resizing = true;
    const startX = e.clientX;
    const startWidth = panelEl.offsetWidth;

    function onMouseMove(e) {
      const delta = startX - e.clientX;
      const maxWidth = window.innerWidth * 0.7;
      const newWidth = Math.max(200, Math.min(maxWidth, startWidth + delta));
      panelWidth = newWidth;
    }

    function onMouseUp() {
      resizing = false;
      window.removeEventListener('mousemove', onMouseMove);
      window.removeEventListener('mouseup', onMouseUp);
    }

    window.addEventListener('mousemove', onMouseMove);
    window.addEventListener('mouseup', onMouseUp);
  }

  async function refresh() {
    if (!editorState.currentPath || !editorState.frontMatter) return;
    loading = true;
    try {
      let body = editorState.body;
      if (editorView) {
        body = serializeMarkdown(editorView.state.doc);
      }
      let html = await previewPage(editorState.currentPath, editorState.frontMatter, body);

      // Inject <base> tag for assets + script to intercept link clicks
      const base = `<base href="${window.location.origin}/">`;
      const linkInterceptScript = `<script>
document.addEventListener('click', function(e) {
  var link = e.target.closest('a');
  if (link && link.href) {
    e.preventDefault();
  }
});
<\/script>`;
      html = html.replace('<head>', '<head>' + base + linkInterceptScript);

      // Revoke old blob URL
      if (blobUrl) {
        URL.revokeObjectURL(blobUrl);
      }
      blobUrl = URL.createObjectURL(new Blob([html], { type: 'text/html' }));
    } catch (e) {
      // Silently ignore preview errors
    } finally {
      loading = false;
    }
  }

  // Auto-refresh with debounce when visible
  $effect(() => {
    // Track dependencies
    const body = editorState.body;
    const path = editorState.currentPath;
    const fm = editorState.frontMatter;
    const isVisible = visible;

    if (!isVisible || !path) return;

    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      refresh();
    }, 500);

    return () => {
      if (debounceTimer) clearTimeout(debounceTimer);
    };
  });

  // Cleanup blob URL on destroy
  $effect(() => {
    return () => {
      if (blobUrl) {
        URL.revokeObjectURL(blobUrl);
      }
    };
  });
</script>

{#if visible}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="preview-panel"
    class:resizing
    bind:this={panelEl}
    style:width={panelWidth ? `${panelWidth}px` : null}
    style:flex={panelWidth ? 'none' : null}
  >
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="preview-resize-handle" onmousedown={onResizeStart}></div>
    {#if loading && !blobUrl}
      <div class="preview-loading">
        <div class="loading-spinner"></div>
      </div>
    {/if}
    {#if blobUrl}
      <iframe src={blobUrl} title={t('preview_page')}></iframe>
    {/if}
  </div>
{/if}
