// history.js — Page Historique : fichiers modifiés par un snapshot et leurs versions, liste à jour.

const snapshots = document.getElementById('snapshots');

snapshots.addEventListener('click', async (e) => {
  const file = e.target.closest('[data-versions]');
  if (file) {
    const { versions: path, snapshot } = file.dataset;
    const url = `/admin/history?${new URLSearchParams({ ok: 'history_file_restored', path })}`;
    const { openHistory } = await import('./page-history.js'); // charge l'éditeur, inutile avant
    return openHistory({ path, snapshot, onRestored: () => { location.href = url; } });
  }
  const toggle = e.target.closest('.snapshot-toggle');
  if (!toggle) return;
  const entry = toggle.closest('.snapshot-entry');
  const opened = entry.querySelector('.snapshot-changes');
  if (opened) {
    opened.remove();
  } else {
    const response = await fetch(toggle.dataset.changes).catch(() => null);
    if (entry.querySelector('.snapshot-changes')) return; // double clic
    entry.insertAdjacentHTML('beforeend', response?.ok ? await response.text() : '<div class="snapshot-changes form-error"></div>');
    if (!response?.ok) entry.lastElementChild.textContent = snapshots.dataset.error;
  }
  toggle.setAttribute('aria-expanded', String(!opened));
  toggle.querySelector('.section-chevron').classList.toggle('open', !opened);
});

// Un snapshot vient d'être pris : relit la liste, sans refermer ce qui est ouvert.
document.addEventListener('bascule:snapshot', async () => {
  const response = await fetch(location.href).catch(() => null);
  if (!response?.ok || response.redirected) return;
  const page = new DOMParser().parseFromString(await response.text(), 'text/html');
  const updated = page.getElementById('snapshots');
  for (const entry of updated.querySelectorAll('.snapshot-entry')) {
    const current = document.getElementById(entry.id);
    if (current) entry.replaceWith(current);
  }
  snapshots.replaceChildren(...updated.childNodes);
});
