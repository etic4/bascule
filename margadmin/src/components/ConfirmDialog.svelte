<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<script>
  import { t } from "../lib/stores/i18n.svelte.js";

  const { message, confirmLabel, onConfirm, onCancel } = $props();
</script>

<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onCancel?.(); }}>
  <div class="dialog confirm-dialog">
    <p class="confirm-message">{message}</p>
    <div class="dialog-actions">
      <button class="btn" onclick={onCancel}>{t('cancel')}</button>
      <button class="btn btn-danger" onclick={onConfirm}>{confirmLabel || t('delete')}</button>
    </div>
  </div>
</div>
