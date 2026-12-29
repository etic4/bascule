<script>
  import { createUser, deleteUser, listUsers } from '../lib/api.js';
  import { getAuthState } from '../lib/stores/auth.svelte.js';
  import { t } from '../lib/stores/i18n.svelte.js';
  import Icon from './Icon.svelte';

  const auth = getAuthState();

  let { open = $bindable(false) } = $props();

  let users = $state([]);
  let loading = $state(false);
  let error = $state('');

  // Formulaire nouveau user
  let newUsername = $state('');
  let newPassword = $state('');
  let newRole = $state('editor');
  let creating = $state(false);

  async function loadUsers() {
    loading = true;
    error = '';
    try {
      users = await listUsers();
    } catch (e) {
      error = typeof e === 'string' ? e : e.message || 'Erreur';
      users = [];
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    if (open) loadUsers();
  });

  async function handleCreate(e) {
    e.preventDefault();
    if (!newUsername || !newPassword) return;
    creating = true;
    error = '';
    try {
      await createUser(newUsername, newPassword, newRole);
      newUsername = '';
      newPassword = '';
      newRole = 'editor';
      await loadUsers();
    } catch (e) {
      error = typeof e === 'string' ? e : e.message || 'Erreur';
    } finally {
      creating = false;
    }
  }

  async function handleDelete(username) {
    if (username === auth.user?.username) return;
    error = '';
    try {
      await deleteUser(username);
      await loadUsers();
    } catch (e) {
      error = typeof e === 'string' ? e : e.message || 'Erreur';
    }
  }
</script>

{#if open}
  <div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) open = false; }}>
    <div class="dialog users-dialog">
      <div class="users-header">
        <h2>{t('users_title')}</h2>
        <button class="sidebar-close-btn" onclick={() => open = false}>
          <Icon name="close" size={18} />
        </button>
      </div>

      {#if error}
        <div class="form-error">{error}</div>
      {/if}

      <div class="users-list">
        {#if loading}
          <p class="users-loading">{t('loading')}</p>
        {:else if users.length === 0}
          <p class="users-empty">{t('users_empty')}</p>
        {:else}
          {#each users as u}
            <div class="user-row">
              <span class="user-name">{u.username}</span>
              <span class="user-role">{u.role}</span>
              {#if u.username !== auth.user?.username}
                <button class="btn btn-danger btn-small" onclick={() => handleDelete(u.username)}>
                  <Icon name="delete-bin" size={14} />
                </button>
              {/if}
            </div>
          {/each}
        {/if}
      </div>

      <form class="users-form" onsubmit={handleCreate}>
        <h3>{t('users_new')}</h3>
        <div class="form-group">
          <label for="new-user-username">{t('login_username')}</label>
          <input id="new-user-username" type="text" bind:value={newUsername} required />
        </div>
        <div class="form-group">
          <label for="new-user-password">{t('login_password')}</label>
          <input id="new-user-password" type="password" bind:value={newPassword} required />
        </div>
        <div class="form-group">
          <label for="new-user-role">{t('users_role')}</label>
          <select id="new-user-role" bind:value={newRole}>
            <option value="editor">{t('users_role_editor')}</option>
            <option value="admin">{t('users_role_admin')}</option>
          </select>
        </div>
        <button type="submit" class="btn btn-primary" disabled={creating || !newUsername || !newPassword}>
          {creating ? t('loading') : t('create')}
        </button>
      </form>
    </div>
  </div>
{/if}

<style>
  .users-dialog {
    min-width: 440px;
    max-width: 520px;
    max-height: 80vh;
    overflow-y: auto;
  }

  .users-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;
  }

  .users-header h2 {
    margin-bottom: 0;
  }

  .users-list {
    margin-bottom: 20px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    overflow: hidden;
  }

  .user-row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 14px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .user-row:last-child {
    border-bottom: none;
  }

  .user-name {
    font-weight: var(--font-weight-medium);
    flex: 1;
  }

  .user-role {
    font-size: var(--font-size-xs);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-tertiary);
    font-weight: var(--font-weight-semibold);
  }

  .users-loading, .users-empty {
    padding: 16px;
    color: var(--text-tertiary);
    font-size: var(--font-size-sm);
    text-align: center;
  }

  .users-form {
    padding-top: 16px;
    border-top: 1px solid var(--border-subtle);
  }

  .users-form h3 {
    font-size: var(--font-size-base);
    font-weight: var(--font-weight-semibold);
    margin-bottom: 12px;
  }

  @media (max-width: 480px) {
    .users-dialog {
      min-width: auto;
      width: calc(100vw - 32px);
    }
  }
</style>
