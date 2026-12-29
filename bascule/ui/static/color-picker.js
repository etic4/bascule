// color-picker.js — Choix d'une couleur (templates/toolbar.html, « color-presets »).

/**
 * `onPick` reçoit la couleur choisie, ou null si on la retire. Rend la fonction
 * qui montre la couleur actuelle.
 */
export function setupColorPicker(box, onPick) {
  const custom = box.querySelector('input[type="color"]');
  const initial = custom.value;

  box.addEventListener('click', (e) => {
    const preset = e.target.closest('.color-preset');
    if (preset) onPick(preset.title);
    else if (e.target.closest('.color-remove')) onPick(null);
  });
  custom.addEventListener('input', () => onPick(custom.value));

  return (color) => {
    for (const preset of box.querySelectorAll('.color-preset')) preset.classList.toggle('active', preset.title === color);
    custom.value = color || initial;
  };
}
