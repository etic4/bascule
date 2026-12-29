// accounts.spec.js — Comptes, rôles et mots de passe
import { test, expect, resetContent, loginViaUI, logoutViaUI, openAdminPage } from './helpers.js';

const USER = 'edith';

async function createUser(page, password, role) {
  await openAdminPage(page, 'Utilisateurs');
  await page.fill('#admin-new-username', USER);
  await page.fill('#admin-new-password', password);
  if (role) await page.selectOption('#admin-new-role', role);
  await page.locator('.users-form').getByRole('button', { name: 'Créer' }).click();
}

const row = (page) => page.locator('.user-row', { hasText: USER });

test.describe('Comptes', () => {
  test.beforeEach(async ({ page }) => {
    resetContent();
    await loginViaUI(page);
  });

  // Le serveur garde les comptes en mémoire : ne pas en laisser aux autres tests.
  test.afterEach(async ({ page }) => {
    if (!(await page.locator('.user-menu-btn', { hasText: 'admin' }).isVisible())) {
      if (await page.locator('.user-menu-btn').isVisible()) await logoutViaUI(page);
      await loginViaUI(page);
    }
    await openAdminPage(page, 'Utilisateurs');
    await expect(page.locator('.user-row').first()).toBeVisible();
    if (await row(page).count()) {
      await row(page).getByRole('button').click();
      await expect(row(page)).toHaveCount(0);
    }
  });

  test('créer puis supprimer un compte', async ({ page }) => {
    await createUser(page, 'secret-1');
    await expect(row(page).locator('.user-role')).toHaveText('editor');
    await expect(page.locator('#admin-new-username')).toHaveValue('');
    // Son propre compte n'a pas de bouton de suppression.
    await expect(page.locator('.user-row', { hasText: 'admin' }).getByRole('button')).toHaveCount(0);

    await row(page).getByRole('button').click();
    await expect(row(page)).toHaveCount(0);
  });

  test('un nom déjà pris est signalé', async ({ page }) => {
    await createUser(page, 'secret-1', 'admin');
    await expect(row(page).locator('.user-role')).toHaveText('admin');
    await createUser(page, 'secret-2');
    await expect(page.locator('.admin-page > .form-error')).toHaveText('Ce nom d\'utilisateur est déjà pris');
    await expect(page.locator('.user-row')).toHaveCount(2);
  });

  test('un éditeur ne voit ni les comptes ni la restauration du site', async ({ page }) => {
    await createUser(page, 'secret-1');
    await expect(row(page)).toBeVisible();
    await logoutViaUI(page);
    await loginViaUI(page, USER, 'secret-1');

    await expect(page.locator('.sidebar-sub-item', { hasText: 'Médias' })).toBeVisible();
    await expect(page.locator('.sidebar-sub-item', { hasText: 'Utilisateurs' })).toHaveCount(0);
    await page.locator('.sidebar-snapshot').getByRole('button').click();
    await openAdminPage(page, 'Historique');
    await expect(page.locator('.snapshot-entry').first()).toBeVisible();
    await expect(page.getByRole('button', { name: 'Restaurer le site' })).toHaveCount(0);
  });

  test('changer son mot de passe', async ({ page }) => {
    await createUser(page, 'ancien-1');
    await expect(row(page)).toBeVisible();
    await logoutViaUI(page);
    await loginViaUI(page, USER, 'ancien-1');

    await page.locator('.user-menu-btn').click();
    await page.locator('.user-dropdown').getByText('Changer le mot de passe').click();
    const dialog = page.locator('#password-dialog');
    const submit = async (current, next, confirm) => {
      await page.fill('#cp-current', current);
      await page.fill('#cp-new', next);
      await page.fill('#cp-confirm', confirm);
      await dialog.getByRole('button', { name: 'Enregistrer' }).click();
    };
    await submit('ancien-1', 'nouveau-1', 'autre');
    await expect(dialog.locator('.form-error')).toHaveText('Les mots de passe ne correspondent pas');
    await submit('faux', 'nouveau-1', 'nouveau-1');
    await expect(dialog.locator('.form-error')).toHaveText('Mot de passe actuel incorrect');
    await submit('ancien-1', 'nouveau-1', 'nouveau-1');
    await expect(page.locator('.success-msg')).toHaveText('Mot de passe modifié');
    await expect(dialog).toBeHidden();

    await logoutViaUI(page);
    await page.fill('#login-username', USER);
    await page.fill('#login-password', 'ancien-1');
    await page.getByRole('button', { name: 'Se connecter' }).click();
    await expect(page.locator('.login-error')).toBeVisible();
    await loginViaUI(page, USER, 'nouveau-1');
  });
});
