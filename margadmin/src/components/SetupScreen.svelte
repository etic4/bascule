<script>
  import { setupFirstUser } from '../lib/api.js';
  import { loginWithToken } from '../lib/stores/auth.svelte.js';
  import { t } from '../lib/stores/i18n.svelte.js';

  let { onBack } = $props();

  let username = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let error = $state('');
  let submitting = $state(false);

  async function handleSubmit(e) {
    e.preventDefault();
    if (!username || !password) return;
    if (password !== confirmPassword) {
      error = t('setup_password_mismatch');
      return;
    }
    error = '';
    submitting = true;
    try {
      const result = await setupFirstUser(username, password);
      loginWithToken(result.token, result.username, result.role);
    } catch (err) {
      error = typeof err === 'string' ? err : t('error');
    } finally {
      submitting = false;
    }
  }
</script>

<div class="login-screen">
  <form class="login-form" onsubmit={handleSubmit}>
    <h1 class="login-title">{t('setup_title')}</h1>
    <p class="setup-subtitle">{t('setup_subtitle')}</p>

    {#if error}
      <div class="login-error">{error}</div>
    {/if}

    <div class="form-group">
      <label for="setup-username">{t('setup_username')}</label>
      <input
        id="setup-username"
        type="text"
        bind:value={username}
        autocomplete="username"
        required
      />
    </div>

    <div class="form-group">
      <label for="setup-password">{t('setup_password')}</label>
      <input
        id="setup-password"
        type="password"
        bind:value={password}
        autocomplete="new-password"
        required
      />
    </div>

    <div class="form-group">
      <label for="setup-confirm">{t('setup_confirm_password')}</label>
      <input
        id="setup-confirm"
        type="password"
        bind:value={confirmPassword}
        autocomplete="new-password"
        required
      />
    </div>

    <button type="submit" class="btn btn-primary login-btn" disabled={submitting || !username || !password || !confirmPassword}>
      {submitting ? '...' : t('setup_submit')}
    </button>

    {#if onBack}
      <button type="button" class="btn login-btn back-btn" onclick={onBack}>
        {t('welcome_back')}
      </button>
    {/if}
  </form>
</div>

<style>
  .login-screen {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    background: var(--bg-sidebar);
  }

  .login-form {
    background: var(--bg-card);
    border: 1px solid var(--border);
    border-radius: var(--radius-xl);
    padding: 40px 36px;
    width: 100%;
    max-width: 380px;
    box-shadow: var(--shadow-lg);
  }

  .login-title {
    font-size: 20px;
    font-weight: var(--font-weight-bold);
    margin-bottom: 8px;
    color: var(--text);
    text-align: center;
  }

  .setup-subtitle {
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
    text-align: center;
    margin-bottom: 24px;
  }

  .login-error {
    background: var(--destructive-light);
    color: var(--destructive);
    padding: 10px 14px;
    border-radius: var(--radius);
    font-size: var(--font-size-sm);
    margin-bottom: 16px;
  }

  .form-group {
    margin-bottom: 16px;
  }

  .form-group label {
    display: block;
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    color: var(--text-secondary);
    margin-bottom: 6px;
  }

  .form-group input {
    width: 100%;
    padding: 10px 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-base);
    font-family: inherit;
    background: var(--bg);
    transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  }

  .form-group input:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }

  .login-btn {
    width: 100%;
    padding: 12px;
    margin-top: 8px;
    font-size: var(--font-size-base);
    font-weight: var(--font-weight-semibold);
    border-radius: var(--radius);
    cursor: pointer;
  }

  .back-btn {
    margin-top: 4px;
  }
</style>
