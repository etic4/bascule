import { Plugin } from "../vendor/prosemirror.js";
import { schema } from "./schema.js";
import { uploadMedia } from "../http.js";

function insertImageNode(view, src, alt, pos) {
  const node = schema.nodes.image.create({ src, alt });
  const tr = view.state.tr.insert(pos, node);
  view.dispatch(tr);
}

async function handleImageFile(view, file, pos) {
  try {
    const info = await uploadMedia(file);
    const insertPos = pos != null ? pos : view.state.selection.from;
    insertImageNode(view, '/medias/' + info.name, info.name.replace(/\.[^.]+$/, ''), insertPos);
  } catch (e) {
    console.error('Image upload failed:', e);
  }
}

export function imagePlugin() {
  return new Plugin({
    props: {
      handlePaste(view, event) {
        const items = event.clipboardData?.items;
        if (!items) return false;

        for (const item of items) {
          if (item.type.startsWith('image/')) {
            event.preventDefault();
            const file = item.getAsFile();
            if (file) handleImageFile(view, file);
            return true;
          }
        }
        return false;
      },

      handleDrop(view, event) {
        const files = event.dataTransfer?.files;
        if (!files || files.length === 0) return false;

        const imageFiles = Array.from(files).filter(f => f.type.startsWith('image/'));
        if (imageFiles.length === 0) return false;

        event.preventDefault();
        const coords = view.posAtCoords({ left: event.clientX, top: event.clientY });
        const pos = coords ? coords.pos : view.state.selection.from;

        for (const file of imageFiles) {
          handleImageFile(view, file, pos);
        }
        return true;
      },
    },
  });
}
