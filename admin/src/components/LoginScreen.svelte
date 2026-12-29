<script>
  import { login } from '../lib/stores/auth.svelte.js';
  import { t } from '../lib/stores/i18n.svelte.js';

  let username = $state('');
  let password = $state('');
  let error = $state('');
  let submitting = $state(false);

  function formatSince(iso) {
    try {
      const d = new Date(iso);
      return d.toLocaleString();
    } catch {
      return iso;
    }
  }

  async function handleSubmit(e) {
    e.preventDefault();
    if (!username || !password) return;
    error = '';
    submitting = true;
    try {
      await login(username, password);
    } catch (err) {
      if (err?.status === 423) {
        const who = err.data?.user ?? '';
        const since = err.data?.since ? formatSince(err.data.since) : '';
        error = t('login_locked', { user: who, since });
      } else {
        error = typeof err === 'string' ? err : t('login_error');
      }
    } finally {
      submitting = false;
    }
  }
</script>

<div class="login-screen">
  <form class="login-form" onsubmit={handleSubmit}>
    <h1 class="login-title">{t('login_title')}</h1>

    {#if error}
      <div class="login-error">{error}</div>
    {/if}

    <div class="form-group">
      <label for="login-username">{t('login_username')}</label>
      <input
        id="login-username"
        type="text"
        bind:value={username}
        autocomplete="username"
        required
      />
    </div>

    <div class="form-group">
      <label for="login-password">{t('login_password')}</label>
      <input
        id="login-password"
        type="password"
        bind:value={password}
        autocomplete="current-password"
        required
      />
    </div>

    <button type="submit" class="btn btn-primary login-btn" disabled={submitting || !username || !password}>
      {submitting ? t('login_submitting') : t('login_submit')}
    </button>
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
    margin-bottom: 24px;
    color: var(--text);
    text-align: center;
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
</style>
