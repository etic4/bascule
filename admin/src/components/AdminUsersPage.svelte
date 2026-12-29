<script>
  import { t } from '../lib/stores/i18n.svelte.js';
  import { getAuthState } from '../lib/stores/auth.svelte.js';
  import { createUser, deleteUser, listUsers } from '../lib/api.js';
  import Icon from './Icon.svelte';

  const auth = getAuthState();

  let users = $state([]);
  let usersLoading = $state(false);
  let usersError = $state('');
  let newUsername = $state('');
  let newPassword = $state('');
  let newRole = $state('editor');
  let creating = $state(false);

  $effect(() => {
    if (auth.isAdmin && auth.hasAccount) loadUsers();
  });

  async function loadUsers() {
    usersLoading = true;
    usersError = '';
    try {
      users = await listUsers();
    } catch (e) {
      usersError = typeof e === 'string' ? e : 'error';
      users = [];
    } finally {
      usersLoading = false;
    }
  }

  async function handleCreateUser(e) {
    e.preventDefault();
    if (!newUsername || !newPassword) return;
    creating = true;
    usersError = '';
    try {
      await createUser(newUsername, newPassword, newRole);
      newUsername = '';
      newPassword = '';
      newRole = 'editor';
      await loadUsers();
    } catch (e) {
      usersError = typeof e === 'string' ? e : 'error';
    } finally {
      creating = false;
    }
  }

  async function handleDeleteUser(username) {
    if (username === auth.user?.username) return;
    usersError = '';
    try {
      await deleteUser(username);
      await loadUsers();
    } catch (e) {
      usersError = typeof e === 'string' ? e : 'error';
    }
  }
</script>

<div class="admin-page">
  <h1 class="admin-page-title">
    <Icon name="group" size={20} />
    {t('admin_users')}
  </h1>

  {#if usersError}
    <div class="form-error">{usersError}</div>
  {/if}

  <div class="users-list">
    {#if usersLoading}
      <p class="users-loading">{t('loading')}</p>
    {:else if users.length === 0}
      <p class="users-empty">{t('users_empty')}</p>
    {:else}
      {#each users as u}
        <div class="user-row">
          <span class="user-name">{u.username}</span>
          <span class="user-role">{u.role}</span>
          {#if u.username !== auth.user?.username}
            <button class="btn btn-danger btn-small" onclick={() => handleDeleteUser(u.username)}>
              <Icon name="delete-bin" size={14} />
            </button>
          {/if}
        </div>
      {/each}
    {/if}
  </div>

  <form class="users-form" onsubmit={handleCreateUser}>
    <h3>{t('users_new')}</h3>
    <div class="form-group">
      <label for="admin-new-username">{t('login_username')}</label>
      <input id="admin-new-username" type="text" bind:value={newUsername} required />
    </div>
    <div class="form-group">
      <label for="admin-new-password">{t('login_password')}</label>
      <input id="admin-new-password" type="password" bind:value={newPassword} required />
    </div>
    <div class="form-group">
      <label for="admin-new-role">{t('users_role')}</label>
      <select id="admin-new-role" bind:value={newRole}>
        <option value="editor">{t('users_role_editor')}</option>
        <option value="admin">{t('users_role_admin')}</option>
      </select>
    </div>
    <button type="submit" class="btn btn-primary" disabled={creating || !newUsername || !newPassword}>
      {creating ? t('loading') : t('create')}
    </button>
  </form>
</div>

<style>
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

  .users-form .form-group {
    margin-bottom: 14px;
  }

  .users-form .form-group label {
    display: block;
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    margin-bottom: 6px;
    color: var(--text-secondary);
  }

  .users-form .form-group input,
  .users-form .form-group select {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: var(--font-size-base);
    font-family: inherit;
    background: var(--bg);
    transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
  }

  .users-form .form-group input:focus,
  .users-form .form-group select:focus {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px var(--ring);
  }
</style>
