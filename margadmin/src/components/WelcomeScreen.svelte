<script>
  import { t } from '../lib/stores/i18n.svelte.js';

  let { onSkip, onCreateUser } = $props();
</script>

<div class="login-screen">
  <div class="login-form welcome-card">
    <h1 class="login-title">{t('welcome_title')}</h1>
    <p class="setup-subtitle">{t('welcome_subtitle')}</p>

    <div class="welcome-actions">
      <button class="btn btn-primary login-btn" onclick={onCreateUser}>
        {t('welcome_create_user')}
      </button>
      <button class="btn login-btn" onclick={onSkip}>
        {t('welcome_continue')}
      </button>
    </div>
  </div>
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

  .welcome-actions {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .login-btn {
    width: 100%;
    padding: 12px;
    font-size: var(--font-size-base);
    font-weight: var(--font-weight-semibold);
    border-radius: var(--radius);
    cursor: pointer;
  }
</style>
