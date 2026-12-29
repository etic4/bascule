<script>
  import {
    toggleBold,
    toggleItalic,
    toggleCode,
    toggleUnderline,
    setHeading,
    setParagraph,
    toggleBlockquote,
    toggleBulletList,
    toggleOrderedList,
    insertHorizontalRule,
    insertLink,
    insertImage,
    setAlignment,
    getActiveState,
    getLinkAtCursor,
    setHighlightColor,
    removeHighlight,
    insertCallout,
    doUndo,
    doRedo,
  } from "../../../bascule/ui/static/editor/setup.js";
  import LinkDialog from "./LinkDialog.svelte";
  import { extractHeadings } from "../../../bascule/ui/static/editor/headings.js";
  import MediaPickerDialog from "./MediaPickerDialog.svelte";
  import ColorPickerInline from "./ColorPickerInline.svelte";
  import Icon from "./Icon.svelte";
  import { t } from "../lib/stores/i18n.svelte.js";
  import { getContentTree } from "../lib/stores/content.svelte.js";

  const { view, txCount, linkEdit = null, onLinkEditHandled = () => {} } = $props();
  const content = getContentTree();

  let active = $derived.by(() => {
    void txCount;
    return view ? getActiveState(view) : {};
  });

  let showLinkDialog = $state(false);
  let linkEditHref = $state("");
  let linkEditTitle = $state("");
  let linkEditText = $state("");
  let showMediaPicker = $state(false);
  let compact = $state(false);
  let openMenu = $state(null);
  let toolbarEl = $state(null);
  let measureEl = $state(null);

  // React to external link edit requests (from tooltip)
  $effect(() => {
    if (linkEdit) {
      linkEditHref = linkEdit.href;
      linkEditTitle = linkEdit.title;
      linkEditText = linkEdit.text || "";
      showLinkDialog = true;
      onLinkEditHandled();
    }
  });

  // Mesurer le débordement réel via une sentinelle invisible
  $effect(() => {
    if (!measureEl) return;
    function check() {
      if (!measureEl) return;
      compact = measureEl.scrollWidth > measureEl.clientWidth;
    }
    check();
    const ro = new ResizeObserver(check);
    ro.observe(measureEl);
    return () => ro.disconnect();
  });

  // Fermer le menu sur clic extérieur
  $effect(() => {
    if (openMenu === null) return;
    function onClickOutside(e) {
      // .toolbar-dropdown-wrap héberge les dropdowns du mode desktop (surligneur
      // notamment). Sans cette classe le handler fermait le dropdown au clic
      // sur la pastille custom, détachant l'<input type=color> avant que le
      // picker natif n'ait eu le temps d'émettre ses events.
      if (!e.target.closest('.toolbar-menu, .toolbar-dropdown-wrap')) {
        openMenu = null;
      }
    }
    document.addEventListener('click', onClickOutside, true);
    return () => document.removeEventListener('click', onClickOutside, true);
  });

  function toggleMenu(name) {
    openMenu = openMenu === name ? null : name;
  }

  function act(fn) {
    if (!view) return;
    fn(view);
    openMenu = null;
  }

  function actHeading(level) {
    if (!view) return;
    setHeading(view, level);
    openMenu = null;
  }

  function actAlignment(dir) {
    if (!view) return;
    setAlignment(view, dir);
    openMenu = null;
  }

  function handleLink() {
    if (!view) return;
    openMenu = null;
    const existing = getLinkAtCursor(view);
    if (existing) {
      linkEditHref = existing.href;
      linkEditTitle = existing.title;
      linkEditText = view.state.doc.textBetween(existing.from, existing.to);
    } else {
      linkEditHref = "";
      linkEditTitle = "";
      const { from, to } = view.state.selection;
      linkEditText = from !== to ? view.state.doc.textBetween(from, to) : "";
    }
    showLinkDialog = true;
  }

  function submitLink(href, title, text) {
    showLinkDialog = false;
    insertLink(view, href, title, text);
  }

  function handleImage() {
    if (!view) return;
    openMenu = null;
    showMediaPicker = true;
  }

  function submitImage(src, alt) {
    showMediaPicker = false;
    insertImage(view, src, alt);
  }
</script>

<!-- Sentinelle invisible : toolbar horizontale pour mesure de débordement -->
<div class="toolbar toolbar-measure" bind:this={measureEl} aria-hidden="true">
  <div class="toolbar-group">
    <button class="heading-btn h1" tabindex="-1">H1</button>
    <button class="heading-btn h2" tabindex="-1">H2</button>
    <button class="heading-btn h3" tabindex="-1">H3</button>
    <button class="heading-btn h4" tabindex="-1">H4</button>
    <button tabindex="-1"><Icon name="paragraph" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="bold" /></button>
    <button tabindex="-1"><Icon name="italic" /></button>
    <button tabindex="-1"><Icon name="underline" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="list-unordered" /></button>
    <button tabindex="-1"><Icon name="list-ordered" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="align-left" /></button>
    <button tabindex="-1"><Icon name="align-center" /></button>
    <button tabindex="-1"><Icon name="align-right" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="double-quotes-l" /></button>
    <button tabindex="-1"><Icon name="code" /></button>
    <button tabindex="-1"><Icon name="separator" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="link" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="image" /></button>
  </div>
  <div class="toolbar-group">
    <button tabindex="-1"><Icon name="arrow-go-back-line" /></button>
    <button tabindex="-1"><Icon name="arrow-go-forward-line" /></button>
  </div>
</div>

{#if compact}
  <!-- Mode compact : menus déroulants par catégorie -->
  <div class="toolbar toolbar-compact" bind:this={toolbarEl}>
    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={() => toggleMenu('headings')}>
        <Icon name="font-size" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_headings')}</span>
        <Icon name="arrow-down-s" size={14} />
      </button>
      {#if openMenu === 'headings'}
        <div class="toolbar-dropdown">
          <button class:active={active.heading === 1} onclick={() => actHeading(1)}><span class="heading-btn h1">H1</span> {t('heading_1')}</button>
          <button class:active={active.heading === 2} onclick={() => actHeading(2)}><span class="heading-btn h2">H2</span> {t('heading_2')}</button>
          <button class:active={active.heading === 3} onclick={() => actHeading(3)}><span class="heading-btn h3">H3</span> {t('heading_3')}</button>
          <button class:active={active.heading === 4} onclick={() => actHeading(4)}><span class="heading-btn h4">H4</span> {t('heading_4')}</button>
          <button class:active={active.paragraph} onclick={() => act(setParagraph)}><Icon name="paragraph" size={16} /> {t('paragraph')}</button>
        </div>
      {/if}
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={() => toggleMenu('style')}>
        <Icon name="text-formatting" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_style')}</span>
        <Icon name="arrow-down-s" size={14} />
      </button>
      {#if openMenu === 'style'}
        <div class="toolbar-dropdown">
          <button class:active={active.bold} onclick={() => act(toggleBold)}><Icon name="bold" size={16} /> {t('bold')}</button>
          <button class:active={active.italic} onclick={() => act(toggleItalic)}><Icon name="italic" size={16} /> {t('italic')}</button>
          <button class:active={active.underline} onclick={() => act(toggleUnderline)}><Icon name="underline" size={16} /> {t('underline')}</button>
          <button class:active={active.highlight} onclick={() => toggleMenu('highlight-compact')}><Icon name="mark-pen-line" size={16} /> {t('highlight')}</button>
        </div>
      {/if}
      {#if openMenu === 'highlight-compact'}
        <div class="toolbar-dropdown">
          <ColorPickerInline onSelect={(c) => { if (view) setHighlightColor(view, c); openMenu = null; }} onRemove={() => { if (view) removeHighlight(view); openMenu = null; }} />
        </div>
      {/if}
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={() => toggleMenu('lists')}>
        <Icon name="list-unordered" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_lists')}</span>
        <Icon name="arrow-down-s" size={14} />
      </button>
      {#if openMenu === 'lists'}
        <div class="toolbar-dropdown">
          <button class:active={active.bulletList} onclick={() => act(toggleBulletList)}><Icon name="list-unordered" size={16} /> {t('bullet_list')}</button>
          <button class:active={active.orderedList} onclick={() => act(toggleOrderedList)}><Icon name="list-ordered" size={16} /> {t('ordered_list')}</button>
        </div>
      {/if}
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={() => toggleMenu('align')}>
        <Icon name="align-left" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_alignment')}</span>
        <Icon name="arrow-down-s" size={14} />
      </button>
      {#if openMenu === 'align'}
        <div class="toolbar-dropdown">
          <button class:active={active.align === 'left'} onclick={() => actAlignment('left')}><Icon name="align-left" size={16} /> {t('align_left')}</button>
          <button class:active={active.align === 'center'} onclick={() => actAlignment('center')}><Icon name="align-center" size={16} /> {t('align_center')}</button>
          <button class:active={active.align === 'right'} onclick={() => actAlignment('right')}><Icon name="align-right" size={16} /> {t('align_right')}</button>
        </div>
      {/if}
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={() => toggleMenu('blocks')}>
        <Icon name="double-quotes-l" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_blocks')}</span>
        <Icon name="arrow-down-s" size={14} />
      </button>
      {#if openMenu === 'blocks'}
        <div class="toolbar-dropdown">
          <button class:active={active.blockquote} onclick={() => act(toggleBlockquote)}><Icon name="double-quotes-l" size={16} /> {t('blockquote')}</button>
          <button class:active={active.code || active.codeBlock} onclick={() => act(toggleCode)}><Icon name="code" size={16} /> {t('code')}</button>
          <button onclick={() => act(insertHorizontalRule)}><Icon name="separator" size={16} /> {t('horizontal_rule')}</button>
          <button class:active={active.callout} onclick={() => act(insertCallout)}><Icon name="text-block" size={16} /> {t('callout')}</button>
        </div>
      {/if}
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={handleLink}>
        <Icon name="link" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_link')}</span>
      </button>
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" onclick={handleImage}>
        <Icon name="image" size={16} />
        <span class="toolbar-menu-label">{t('toolbar_image')}</span>
      </button>
    </div>

    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" disabled={!active.canUndo} onclick={() => act(doUndo)} title={t('undo')}>
        <Icon name="arrow-go-back-line" size={16} />
      </button>
    </div>
    <div class="toolbar-menu">
      <button class="toolbar-menu-trigger" disabled={!active.canRedo} onclick={() => act(doRedo)} title={t('redo')}>
        <Icon name="arrow-go-forward-line" size={16} />
      </button>
    </div>
  </div>
{:else}
  <!-- Mode desktop : toolbar horizontale classique -->
  <div class="toolbar" bind:this={toolbarEl}>
    <div class="toolbar-group">
      <button class="heading-btn h1" class:active={active.heading === 1} onclick={() => view && setHeading(view, 1)} title={t('heading_1')}>H1</button>
      <button class="heading-btn h2" class:active={active.heading === 2} onclick={() => view && setHeading(view, 2)} title={t('heading_2')}>H2</button>
      <button class="heading-btn h3" class:active={active.heading === 3} onclick={() => view && setHeading(view, 3)} title={t('heading_3')}>H3</button>
      <button class="heading-btn h4" class:active={active.heading === 4} onclick={() => view && setHeading(view, 4)} title={t('heading_4')}>H4</button>
      <button class:active={active.paragraph} onclick={() => view && setParagraph(view)} title={t('paragraph')}><Icon name="paragraph" /></button>
    </div>

    <div class="toolbar-group">
      <button class:active={active.bold} onclick={() => view && toggleBold(view)} title={t('bold')}><Icon name="bold" /></button>
      <button class:active={active.italic} onclick={() => view && toggleItalic(view)} title={t('italic')}><Icon name="italic" /></button>
      <button class:active={active.underline} onclick={() => view && toggleUnderline(view)} title={t('underline')}><Icon name="underline" /></button>
      <div class="toolbar-dropdown-wrap">
        <button class:active={active.highlight} onclick={() => { openMenu = openMenu === 'highlight' ? null : 'highlight'; }} title={t('highlight')}><Icon name="mark-pen-line" /></button>
        {#if openMenu === 'highlight'}
          <div class="toolbar-dropdown toolbar-dropdown-colors">
            <ColorPickerInline onSelect={(c) => { if (view) setHighlightColor(view, c); openMenu = null; }} onRemove={() => { if (view) removeHighlight(view); openMenu = null; }} />
          </div>
        {/if}
      </div>
    </div>

    <div class="toolbar-group">
      <button class:active={active.bulletList} onclick={() => view && toggleBulletList(view)} title={t('bullet_list')}><Icon name="list-unordered" /></button>
      <button class:active={active.orderedList} onclick={() => view && toggleOrderedList(view)} title={t('ordered_list')}><Icon name="list-ordered" /></button>
    </div>

    <div class="toolbar-group">
      <button class:active={active.align === 'left'} onclick={() => view && setAlignment(view, 'left')} title={t('align_left')}><Icon name="align-left" /></button>
      <button class:active={active.align === 'center'} onclick={() => view && setAlignment(view, 'center')} title={t('align_center')}><Icon name="align-center" /></button>
      <button class:active={active.align === 'right'} onclick={() => view && setAlignment(view, 'right')} title={t('align_right')}><Icon name="align-right" /></button>
    </div>

    <div class="toolbar-group">
      <button class:active={active.blockquote} onclick={() => view && toggleBlockquote(view)} title={t('blockquote')}><Icon name="double-quotes-l" /></button>
      <button class:active={active.code || active.codeBlock} onclick={() => view && toggleCode(view)} title={t('code')}><Icon name="code" /></button>
      <button onclick={() => view && insertHorizontalRule(view)} title={t('horizontal_rule')}><Icon name="separator" /></button>
      <button class:active={active.callout} onclick={() => view && insertCallout(view)} title={t('callout')}><Icon name="text-block" /></button>
    </div>

    <div class="toolbar-group">
      <button class:active={active.link} onclick={handleLink} title={t('link')}><Icon name="link" /></button>
    </div>

    <div class="toolbar-group">
      <button onclick={handleImage} title={t('toolbar_image')}><Icon name="image" /></button>
    </div>

    <div class="toolbar-group">
      <button disabled={!active.canUndo} onclick={() => view && doUndo(view)} title={t('undo')}><Icon name="arrow-go-back-line" /></button>
      <button disabled={!active.canRedo} onclick={() => view && doRedo(view)} title={t('redo')}><Icon name="arrow-go-forward-line" /></button>
    </div>
  </div>
{/if}

{#if showLinkDialog}
  <LinkDialog href={linkEditHref} title={linkEditTitle} text={linkEditText} contentTree={content.tree} headings={view ? extractHeadings(view.state.doc) : []} onSubmit={submitLink} onCancel={() => showLinkDialog = false} />
{/if}

{#if showMediaPicker}
  <MediaPickerDialog onSelect={submitImage} onCancel={() => showMediaPicker = false} />
{/if}
