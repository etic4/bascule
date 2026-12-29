import { schema } from "./schema.js";

const PENCIL_SVG = '<svg viewBox="0 0 24 24" width="16" height="16" fill="currentColor"><path d="M15.7279 9.57627L14.3137 8.16206L5 17.4758V18.89H6.41421L15.7279 9.57627ZM17.1421 8.16206L18.5563 6.74785L17.1421 5.33363L15.7279 6.74785L17.1421 8.16206ZM7.24264 20.89H3V16.6474L16.435 3.21231C16.8256 2.82179 17.4587 2.82179 17.8492 3.21231L20.6777 6.04074C21.0682 6.43126 21.0682 7.06443 20.6777 7.45495L7.24264 20.89Z"/></svg>';

export class CalloutNodeView {
  constructor(node, view, getPos, onEditRequest) {
    this.view = view;
    this.getPos = getPos;
    this.onEditRequest = onEditRequest;

    // Wrapper
    this.dom = document.createElement("div");
    this.dom.className = "pm-callout-nodeview";

    // Content area (editable by ProseMirror)
    this.contentDOM = document.createElement("div");
    this.contentDOM.className = "callout";
    this.applyAttrs(node);
    this.dom.appendChild(this.contentDOM);

    // Edit button (only in editable mode)
    if (onEditRequest) {
      this.editBtn = document.createElement("button");
      this.editBtn.className = "pm-callout-edit-btn";
      this.editBtn.type = "button";
      this.editBtn.innerHTML = PENCIL_SVG;
      this.editBtn.addEventListener("mousedown", (e) => {
        e.preventDefault();
        e.stopPropagation();
        this.onEditRequest({
          pos: this.getPos(),
          attrs: { ...this._node.attrs },
        });
      });
      this.dom.appendChild(this.editBtn);
    }

    this._node = node;
  }

  applyAttrs(node) {
    const parts = [];
    if (node.attrs.bgColor) parts.push(`background-color: ${node.attrs.bgColor}`);
    if (node.attrs.textColor) parts.push(`color: ${node.attrs.textColor}`);
    if (node.attrs.borderColor) parts.push(`border-left: 3px solid ${node.attrs.borderColor}`);
    const bgImages = [];
    if (node.attrs.gradient) bgImages.push(node.attrs.gradient);
    if (node.attrs.bgImage) bgImages.push(`url(${node.attrs.bgImage})`);
    if (bgImages.length) {
      parts.push(`background-image: ${bgImages.join(", ")}`);
      if (node.attrs.bgImage) {
        parts.push("background-size: cover");
        parts.push("background-position: center");
      }
    }
    this.contentDOM.style.cssText = parts.join("; ");
  }

  update(node) {
    if (node.type !== schema.nodes.callout) return false;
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
    if (event.target === this.editBtn || this.editBtn.contains(event.target)) {
      return true;
    }
    return false;
  }

  destroy() {
    // Cleanup handled by DOM removal
  }
}
