<script>
  import { previewPage } from "../lib/api.js";
  import { getEditorState } from "../lib/stores/editor.svelte.js";
  import { serializeMarkdown } from "../../../bascule/ui/static/editor/markdown.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  const editorState = getEditorState();

  let { visible = false, editorView = null } = $props();
  let loading = $state(false);
  let blobUrl = $state(null);
  let error = $state(null);
  let iframeEl = $state(null);
  let shownPath = null; // page affichée par blobUrl
  let lastRequest = 0;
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

  /** Script ajouté à la page affichée : garde la position de lecture et neutralise les liens. */
  function pageScript(scrollY) {
    return `<script>
(function() {
  function restore() { window.scrollTo({ top: ${scrollY}, behavior: 'instant' }); }
  if (${scrollY} > 0) {
    document.addEventListener('DOMContentLoaded', restore);
    window.addEventListener('load', restore);
  }
  document.addEventListener('click', function(e) {
    var link = e.target.closest('a[href]');
    if (!link) return;
    e.preventDefault();
    var href = link.getAttribute('href');
    if (href.length > 1 && href[0] === '#') {
      var target = document.getElementById(decodeURIComponent(href.slice(1)));
      if (target) target.scrollIntoView();
    }
  });
})();
<\/script>`;
  }

  function showHtml(html) {
    if (blobUrl) URL.revokeObjectURL(blobUrl);
    blobUrl = html === null ? null : URL.createObjectURL(new Blob([html], { type: 'text/html' }));
  }

  async function refresh() {
    const path = editorState.currentPath;
    if (!path || !editorState.frontMatter) return;
    const request = ++lastRequest;
    loading = true;
    try {
      let body = editorState.body;
      if (editorView) {
        body = serializeMarkdown(editorView.state.doc);
      }
      const html = await previewPage(path, editorState.frontMatter, body);
      if (request !== lastRequest) return; // une demande plus récente est en cours

      // <base> pour que les CSS et images de la page soient trouvés
      const scrollY = path === shownPath ? (iframeEl?.contentWindow?.scrollY ?? 0) : 0;
      const head = `<base href="${window.location.origin}/">` + pageScript(scrollY);
      const headTag = /<head(\s[^>]*)?>/i;
      showHtml(headTag.test(html) ? html.replace(headTag, (tag) => tag + head) : head + html);
      shownPath = path;
      error = null;
    } catch (e) {
      if (request !== lastRequest) return;
      // Le dernier aperçu reste affiché, sauf s'il montre une autre page.
      if (path !== shownPath) showHtml(null);
      error = String(e);
    } finally {
      if (request === lastRequest) loading = false;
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
    {#if error}
      <div class="preview-error" role="alert">{t('preview_error', { msg: error })}</div>
    {/if}
    {#if loading && !blobUrl && !error}
      <div class="preview-loading">
        <div class="loading-spinner"></div>
      </div>
    {/if}
    {#if blobUrl}
      <iframe bind:this={iframeEl} src={blobUrl} title={t('preview_page')}></iframe>
    {/if}
  </div>
{/if}
