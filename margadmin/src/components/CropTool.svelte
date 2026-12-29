<script>
  import { t } from '../lib/stores/i18n.svelte.js';

  const { src, imageWidth, imageHeight, onCrop } = $props();

  let containerEl = $state(null);
  let imgEl = $state(null);
  let displayScale = $state(1);

  // Crop rect in image coordinates
  let cropX = $state(0);
  let cropY = $state(0);
  let cropW = $state(imageWidth);
  let cropH = $state(imageHeight);

  // Drag state
  let dragging = $state(null); // null | 'move' | 'nw' | 'ne' | 'sw' | 'se'
  let dragStart = $state({ x: 0, y: 0, cx: 0, cy: 0, cw: 0, ch: 0 });

  $effect(() => {
    cropW = imageWidth;
    cropH = imageHeight;
    cropX = 0;
    cropY = 0;
  });

  $effect(() => {
    if (!imgEl) return;
    function updateScale() {
      if (!imgEl) return;
      displayScale = imgEl.clientWidth / imageWidth;
    }
    updateScale();
    const ro = new ResizeObserver(updateScale);
    ro.observe(imgEl);
    return () => ro.disconnect();
  });

  // Emit crop rect when it changes
  $effect(() => {
    onCrop({ x: Math.round(cropX), y: Math.round(cropY), width: Math.round(cropW), height: Math.round(cropH) });
  });

  function toDisplay(v) { return v * displayScale; }
  function toImage(v) { return v / displayScale; }

  function clamp(val, min, max) { return Math.max(min, Math.min(max, val)); }

  function onMouseDown(e, type) {
    e.preventDefault();
    e.stopPropagation();
    dragging = type;
    dragStart = { x: e.clientX, y: e.clientY, cx: cropX, cy: cropY, cw: cropW, ch: cropH };

    function onMouseMove(e) {
      const dx = toImage(e.clientX - dragStart.x);
      const dy = toImage(e.clientY - dragStart.y);

      if (dragging === 'move') {
        cropX = clamp(dragStart.cx + dx, 0, imageWidth - cropW);
        cropY = clamp(dragStart.cy + dy, 0, imageHeight - cropH);
      } else if (dragging === 'se') {
        cropW = clamp(dragStart.cw + dx, 20, imageWidth - cropX);
        cropH = clamp(dragStart.ch + dy, 20, imageHeight - cropY);
      } else if (dragging === 'sw') {
        const newX = clamp(dragStart.cx + dx, 0, dragStart.cx + dragStart.cw - 20);
        cropW = dragStart.cw + (dragStart.cx - newX);
        cropX = newX;
        cropH = clamp(dragStart.ch + dy, 20, imageHeight - cropY);
      } else if (dragging === 'ne') {
        cropW = clamp(dragStart.cw + dx, 20, imageWidth - cropX);
        const newY = clamp(dragStart.cy + dy, 0, dragStart.cy + dragStart.ch - 20);
        cropH = dragStart.ch + (dragStart.cy - newY);
        cropY = newY;
      } else if (dragging === 'nw') {
        const newX = clamp(dragStart.cx + dx, 0, dragStart.cx + dragStart.cw - 20);
        cropW = dragStart.cw + (dragStart.cx - newX);
        cropX = newX;
        const newY = clamp(dragStart.cy + dy, 0, dragStart.cy + dragStart.ch - 20);
        cropH = dragStart.ch + (dragStart.cy - newY);
        cropY = newY;
      }
    }

    function onMouseUp() {
      dragging = null;
      window.removeEventListener('mousemove', onMouseMove);
      window.removeEventListener('mouseup', onMouseUp);
    }

    window.addEventListener('mousemove', onMouseMove);
    window.addEventListener('mouseup', onMouseUp);
  }
</script>

<div class="crop-container" bind:this={containerEl}>
  <img bind:this={imgEl} {src} alt="" class="crop-image" draggable="false" />

  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class="crop-selection"
    style="
      left: {toDisplay(cropX)}px;
      top: {toDisplay(cropY)}px;
      width: {toDisplay(cropW)}px;
      height: {toDisplay(cropH)}px;
    "
    onmousedown={(e) => onMouseDown(e, 'move')}
  >
    <!-- Corner handles -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="crop-handle nw" onmousedown={(e) => onMouseDown(e, 'nw')}></div>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="crop-handle ne" onmousedown={(e) => onMouseDown(e, 'ne')}></div>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="crop-handle sw" onmousedown={(e) => onMouseDown(e, 'sw')}></div>
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="crop-handle se" onmousedown={(e) => onMouseDown(e, 'se')}></div>
  </div>
</div>

<style>
  .crop-container {
    position: relative;
    display: inline-block;
    user-select: none;
    max-width: 100%;
  }

  .crop-image {
    display: block;
    max-width: 100%;
    max-height: 400px;
    height: auto;
  }

  .crop-selection {
    position: absolute;
    border: 2px dashed var(--accent);
    box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.5);
    cursor: move;
  }

  .crop-handle {
    position: absolute;
    width: 12px;
    height: 12px;
    background: var(--accent);
    border: 2px solid white;
    border-radius: 2px;
  }

  .crop-handle.nw { top: -6px; left: -6px; cursor: nw-resize; }
  .crop-handle.ne { top: -6px; right: -6px; cursor: ne-resize; }
  .crop-handle.sw { bottom: -6px; left: -6px; cursor: sw-resize; }
  .crop-handle.se { bottom: -6px; right: -6px; cursor: se-resize; }
</style>
