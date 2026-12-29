// forms.js — Commun à tous les formulaires et dialogues.

// Un seul envoi à la fois : un second clic annulerait la première réponse, donc
// aussi le cookie d'une session déjà ouverte, qui bloquerait la connexion.
document.addEventListener('submit', (e) => {
  const form = e.target;
  if (form.dataset.sent !== undefined) return e.preventDefault();

  const copy = form.querySelector('[data-same-as]');
  if (copy && copy.value !== document.getElementById(copy.dataset.sameAs).value) {
    showError(form, copy.dataset.error);
    return e.preventDefault();
  }

  if (form.dataset.confirm && confirmed !== form) {
    askConfirmation(form);
    return e.preventDefault();
  }

  form.dataset.sent = '';
  const button = e.submitter ?? form.querySelector('[type="submit"]');
  if (button?.dataset.busy) button.textContent = button.dataset.busy;
}, { capture: true }); // avant les scripts qui envoient eux-mêmes un formulaire

/** Montre un message dans l'emplacement prévu par le formulaire. */
export function showError(form, text) {
  setError(form.querySelector('.form-error, .login-error'), text);
}

/** Écrit un message dans son emplacement, caché s'il est vide. */
export function setError(box, text) {
  box.textContent = text;
  box.hidden = !text;
}

// Page reprise par le bouton « Précédent » : elle peut être périmée.
window.addEventListener('pageshow', (e) => {
  if (e.persisted) location.reload();
});

// Champs qui envoient leur formulaire dès qu'ils changent
document.addEventListener('change', (e) => {
  if (e.target.matches('[data-autosubmit]')) e.target.form.requestSubmit();
});

// --- Dialogues ---

document.addEventListener('click', (e) => {
  const opener = e.target.closest('[data-open]');
  if (opener) {
    opener.closest('[popover]')?.hidePopover();
    document.getElementById(opener.dataset.open).showModal();
  }
  // Un clic à côté de la boîte touche le dialogue, qui couvre toute la page.
  if (e.target.closest('[data-close]') || e.target.matches('dialog')) e.target.closest('dialog').close();
});

let confirmed = null;

function askConfirmation(form) {
  const dialog = document.getElementById('confirm-dialog');
  dialog.querySelector('.confirm-message').textContent = form.dataset.confirm;
  const button = dialog.querySelector('[data-confirmed]');
  button.textContent = form.dataset.confirmLabel;
  button.onclick = () => {
    dialog.close();
    confirmed = form;
    form.requestSubmit();
    confirmed = null;
  };
  dialog.showModal();
}
