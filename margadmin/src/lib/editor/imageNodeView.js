import { schema } from "./schema.js";

const PENCIL_SVG = '<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M15.7279 9.57627L14.3137 8.16206L5 17.4758V18.89H6.41421L15.7279 9.57627ZM17.1421 8.16206L18.5563 6.74785L17.1421 5.33363L15.7279 6.74785L17.1421 8.16206ZM7.24264 20.89H3V16.6474L16.435 3.21231C16.8256 2.82179 17.4587 2.82179 17.8492 3.21231L20.6777 6.04074C21.0682 6.43126 21.0682 7.06443 20.6777 7.45495L7.24264 20.89Z"/></svg>';

export class ImageNodeView {
  constructor(node, view, getPos, onEditRequest) {
    this.view = view;
    this.getPos = getPos;
    this.onEditRequest = onEditRequest;

    // Wrapper
    this.dom = document.createElement("div");
    this.dom.className = "pm-image-nodeview";

    // Image
    this.img = document.createElement("img");
    this.img.className = "pm-image";
    this.applyAttrs(node);
    this.dom.appendChild(this.img);

    // Edit button + resize handle (only in editable mode)
    if (onEditRequest) {
      this.editBtn = document.createElement("button");
      this.editBtn.className = "pm-image-edit-btn";
      this.editBtn.type = "button";
      this.editBtn.innerHTML = PENCIL_SVG;
      this.editBtn.addEventListener("mousedown", (e) => {
        e.preventDefault();
        e.stopPropagation();
        this.onEditRequest({
          src: node.attrs.src,
          pos: this.getPos(),
          attrs: { ...node.attrs },
        });
      });
      this.dom.appendChild(this.editBtn);

      this.handle = document.createElement("div");
      this.handle.className = "pm-image-resize-handle";
      this.handle.addEventListener("mousedown", (e) => this.startResize(e));
      this.dom.appendChild(this.handle);
    }

    this._node = node;
  }

  applyAttrs(node) {
    this.img.src = node.attrs.src;
    this.img.alt = node.attrs.alt || "";
    if (node.attrs.title) this.img.title = node.attrs.title;

    const styleParts = [];
    if (node.attrs.width) styleParts.push(`width: ${node.attrs.width}`);
    if (node.attrs.cssFilter) styleParts.push(`filter: ${node.attrs.cssFilter}`);
    if (node.attrs.cssTransform) styleParts.push(`transform: ${node.attrs.cssTransform}`);
    this.img.style.cssText = styleParts.join("; ");
  }

  update(node) {
    if (node.type !== schema.nodes.image) return false;
    this._node = node;
    this.applyAttrs(node);
    return true;
  }

  selectNode() {
    this.dom.classList.add("selected");
  }

  deselectNode() {
    this.dom.classList.remove("selected");
  }

  stopEvent(event) {
    if (event.target === this.handle || event.target === this.editBtn ||
        this.editBtn.contains(event.target)) {
      return true;
    }
    return false;
  }

  startResize(e) {
    e.preventDefault();
    e.stopPropagation();
    const startX = e.clientX;
    const startWidth = this.img.offsetWidth;

    const onMouseMove = (e) => {
      const delta = e.clientX - startX;
      const newWidth = Math.max(50, startWidth + delta);
      this.img.style.width = newWidth + "px";
    };

    const onMouseUp = (e) => {
      document.removeEventListener("mousemove", onMouseMove);
      document.removeEventListener("mouseup", onMouseUp);
      const finalWidth = this.img.offsetWidth + "px";
      const pos = this.getPos();
      const tr = this.view.state.tr.setNodeMarkup(pos, null, {
        ...this._node.attrs,
        width: finalWidth,
      });
      this.view.dispatch(tr);
    };

    document.addEventListener("mousemove", onMouseMove);
    document.addEventListener("mouseup", onMouseUp);
  }

  destroy() {
    // Cleanup handled by DOM removal
  }
}
