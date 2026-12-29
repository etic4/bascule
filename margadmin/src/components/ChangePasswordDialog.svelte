<script>
  import { changePassword } from '../lib/api.js';
  import { t } from '../lib/stores/i18n.svelte.js';

  let { onClose } = $props();

  let currentPassword = $state('');
  let newPassword = $state('');
  let confirmPassword = $state('');
  let error = $state('');
  let success = $state(false);
  let submitting = $state(false);

  async function handleSubmit(e) {
    e.preventDefault();
    if (!currentPassword || !newPassword) return;
    if (newPassword !== confirmPassword) {
      error = t('password_mismatch');
      return;
    }
    error = '';
    submitting = true;
    try {
      await changePassword(currentPassword, newPassword);
      success = true;
      setTimeout(() => onClose(), 1500);
    } catch (err) {
      error = typeof err === 'string' ? err : t('error');
    } finally {
      submitting = false;
    }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onClose(); }}>
  <div class="dialog">
    <h2>{t('change_password')}</h2>

    {#if success}
      <div class="success-msg">{t('password_changed')}</div>
    {:else}
      <form onsubmit={handleSubmit}>
        {#if error}
          <div class="form-error">{error}</div>
        {/if}

        <div class="form-group">
          <label for="cp-current">{t('current_password')}</label>
          <input
            id="cp-current"
            type="password"
            bind:value={currentPassword}
            autocomplete="current-password"
            required
          />
        </div>

        <div class="form-group">
          <label for="cp-new">{t('new_password')}</label>
          <input
            id="cp-new"
            type="password"
            bind:value={newPassword}
            autocomplete="new-password"
            required
          />
        </div>

        <div class="form-group">
          <label for="cp-confirm">{t('confirm_new_password')}</label>
          <input
            id="cp-confirm"
            type="password"
            bind:value={confirmPassword}
            autocomplete="new-password"
            required
          />
        </div>

        <div class="dialog-actions">
          <button type="button" class="btn" onclick={onClose}>{t('cancel')}</button>
          <button type="submit" class="btn btn-primary" disabled={submitting || !currentPassword || !newPassword || !confirmPassword}>
            {submitting ? '...' : t('save')}
          </button>
        </div>
      </form>
    {/if}
  </div>
</div>

<style>
  .success-msg {
    background: var(--success-light);
    color: var(--success);
    padding: 12px 16px;
    border-radius: var(--radius);
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    text-align: center;
  }
</style>
