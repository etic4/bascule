// crop.js — Cadre de recadrage posé sur une image.

const MIN_SIZE = 20;

const clamp = (value, min, max) => Math.max(min, Math.min(max, value));

/**
 * Cadre obtenu en tirant de (dx, dy), en pixels de l'image, le cadre start :
 * tout entier (« move ») ou par un coin (« nw », « ne », « sw », « se »).
 */
export function dragCrop(start, handle, dx, dy, image) {
  let { x, y, width, height } = start;
  if (handle === 'move') {
    x = clamp(x + dx, 0, image.width - width);
    y = clamp(y + dy, 0, image.height - height);
    return { x, y, width, height };
  }
  const right = x + width;
  const bottom = y + height;
  if (handle.includes('w')) {
    x = clamp(x + dx, 0, right - MIN_SIZE);
    width = right - x;
  } else {
    width = clamp(width + dx, MIN_SIZE, image.width - x);
  }
  if (handle.includes('n')) {
    y = clamp(y + dy, 0, bottom - MIN_SIZE);
    height = bottom - y;
  } else {
    height = clamp(height + dy, MIN_SIZE, image.height - y);
  }
  return { x, y, width, height };
}

/** Rend le cadre mobile. onChange le reçoit à chaque mouvement. */
export function setupCrop(container, onChange) {
  const selection = container.querySelector('.crop-selection');
  let image, rect;

  function draw() {
    selection.style.left = `${(rect.x / image.width) * 100}%`;
    selection.style.top = `${(rect.y / image.height) * 100}%`;
    selection.style.width = `${(rect.width / image.width) * 100}%`;
    selection.style.height = `${(rect.height / image.height) * 100}%`;
  }

  selection.addEventListener('pointerdown', (e) => {
    e.preventDefault();
    const handle = e.target.dataset.handle ?? 'move';
    const start = rect;
    const scale = image.width / container.querySelector('img').clientWidth;
    const move = ({ clientX, clientY }) => {
      rect = dragCrop(start, handle, (clientX - e.clientX) * scale, (clientY - e.clientY) * scale, image);
      draw();
      onChange(rect);
    };
    selection.setPointerCapture(e.pointerId);
    selection.addEventListener('pointermove', move);
    selection.addEventListener('lostpointercapture', () => selection.removeEventListener('pointermove', move), { once: true });
  });

  /** Remet le cadre autour de toute l'image. */
  return (size) => {
    image = size;
    rect = { x: 0, y: 0, ...size };
    draw();
    onChange(rect);
  };
}
