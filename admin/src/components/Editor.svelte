<script>
  import { Selection } from "../../../bascule/ui/static/vendor/prosemirror.js";
  import { createEditor, linkPlugin, updateImageNode, insertCallout } from "../../../bascule/ui/static/editor/setup.js";
  import { anchorSyncPlugin } from "../../../bascule/ui/static/editor/anchor-sync-plugin.js";
  import { parseMarkdown, serializeMarkdown } from "../../../bascule/ui/static/editor/markdown.js";
  import { getEditorState, updateBody, setInitialBody } from "../lib/stores/editor.svelte.js";
  import { t } from "../lib/stores/i18n.svelte.js";
  import ImageEditorDialog from "./ImageEditorDialog.svelte";
  import CalloutEditorDialog from "./CalloutEditorDialog.svelte";

  let { editorView = $bindable(null), txCount = $bindable(0), onLinkClick = () => {} } = $props();

  const editorState = getEditorState();
  let editorElement = $state(null);
  let currentLoadId = $state(null);

  let showImageEditor = $state(false);
  let editingImage = $state(null);
  let editingImageDims = $state({ width: 0, height: 0 });

  let showCalloutEditor = $state(false);
  let editingCallout = $state(null);

  function handleImageEdit({ src, pos, attrs }) {
    editingImage = { src, pos, attrs };
    // Load natural dimensions
    const img = new Image();
    img.onload = () => {
      editingImageDims = { width: img.naturalWidth, height: img.naturalHeight };
      showImageEditor = true;
    };
    img.onerror = () => {
      editingImageDims = { width: 800, height: 600 };
      showImageEditor = true;
    };
    img.src = src;
  }

  function handleCalloutEdit({ pos, attrs }) {
    editingCallout = { pos, attrs };
    showCalloutEditor = true;
  }

  $effect(() => {
    if (!editorElement) return;

    const path = editorState.currentPath;
    const body = editorState.body;

    if (editorState.loadId === currentLoadId) return;
    currentLoadId = editorState.loadId;

    if (editorView) {
      editorView.destroy();
      editorView = null;
    }

    if (!path) return;

    const doc = parseMarkdown(body);
    editorView = createEditor(editorElement, doc, (state) => {
      const md = serializeMarkdown(state.doc);
      updateBody(md);
    }, () => { txCount++; }, [linkPlugin(onLinkClick), anchorSyncPlugin()], {
      onImageEdit: handleImageEdit,
      onCalloutEdit: handleCalloutEdit,
    });

    setInitialBody(serializeMarkdown(doc));
    editorView.focus();
    editorView.dispatch(
      editorView.state.tr.setSelection(Selection.atStart(editorView.state.doc))
    );
  });
</script>

<div class="editor-container">
  {#if editorState.currentPath}
    <div bind:this={editorElement}></div>
  {:else}
    <div class="empty-state">{t('select_file')}</div>
  {/if}
</div>

{#if showImageEditor && editingImage}
  <ImageEditorDialog
    inlineMode={true}
    mediaName={editingImage.src.replace(/^\/medias\//, '')}
    mediaWidth={editingImageDims.width}
    mediaHeight={editingImageDims.height}
    currentCssAttrs={{ width: editingImage.attrs.width, cssFilter: editingImage.attrs.cssFilter, cssTransform: editingImage.attrs.cssTransform }}
    onCssSave={(css) => {
      updateImageNode(editorView, editingImage.pos, css);
      showImageEditor = false;
      editingImage = null;
    }}
    onSave={(info) => {
      updateImageNode(editorView, editingImage.pos, {
        src: '/medias/' + info.name,
        width: null,
        cssFilter: null,
        cssTransform: null,
      });
      showImageEditor = false;
      editingImage = null;
    }}
    onCancel={() => {
      showImageEditor = false;
      editingImage = null;
    }}
  />
{/if}

{#if showCalloutEditor && editingCallout}
  <CalloutEditorDialog
    attrs={editingCallout.attrs}
    onSave={(newAttrs) => {
      const node = editorView.state.doc.nodeAt(editingCallout.pos);
      if (node && node.type.name === "callout") {
        editorView.dispatch(editorView.state.tr.setNodeMarkup(editingCallout.pos, null, { ...node.attrs, ...newAttrs }));
      }
      showCalloutEditor = false;
      editingCallout = null;
    }}
    onRemove={() => {
      // Place cursor inside the callout then lift
      const pos = editingCallout.pos + 1;
      editorView.dispatch(editorView.state.tr.setSelection(
        editorView.state.selection.constructor.near(editorView.state.doc.resolve(pos))
      ));
      insertCallout(editorView);
      showCalloutEditor = false;
      editingCallout = null;
    }}
    onCancel={() => {
      showCalloutEditor = false;
      editingCallout = null;
    }}
  />
{/if}
