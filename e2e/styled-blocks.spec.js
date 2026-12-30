// styled-blocks.spec.js — Blocs stylés et tableaux dans l'éditeur
import { test, expect, resetContent, loginViaUI, openContent, writeSiteFile, readSiteFile, readBody, expectBody, save, selectText, toolbarButton } from './helpers.js';

const FILE = 'content/articles/premier-article.md';
const editor = (page) => page.locator('.editor-column .ProseMirror');
const writeArticle = (body) => writeSiteFile(FILE, `+++\ntitle = "Premier article"\nweight = 1\n+++\n\n${body}\n`);
const TABLE = '| Nom | Prix |\n| --- | ---: |\n| pomme | 1 |\n| poire | 2 |';

test.describe('Blocs stylés et tableaux', () => {
  test.beforeEach(() => {
    resetContent();
    writeSiteFile('site.toml', `${readSiteFile('site.toml')}
[[block_styles]]
name = "note"
label = "À noter"
class = "bloc-note"

[[block_styles]]
name = "alerte"
label = "Attention"
class = "bloc-alerte"
`);
  });

  async function open(page) {
    await loginViaUI(page);
    await openContent(page, 'Articles', 'Premier article');
  }

  test('appliquer un style, en changer, le retirer', async ({ page }) => {
    await open(page);
    const choose = async (label) => {
      await toolbarButton(page, 'Bloc stylé').click();
      await page.locator('.toolbar-dropdown:visible').getByText(label).click();
    };
    await selectText(page, 'premier');
    await choose('À noter');
    await expect(editor(page).locator('.styled-block')).toHaveAttribute('data-label', 'À noter');
    await expect(toolbarButton(page, 'Bloc stylé')).toHaveClass(/active/);
    await toolbarButton(page, 'Encadré').click(); // ne s'imbrique pas
    await save(page);
    await expectBody(FILE, '::: note\nContenu du premier article.\n\n:::');
    await choose('Attention');
    await save(page);
    await expectBody(FILE, '::: alerte\nContenu du premier article.\n\n:::');
    await choose('Attention');
    await save(page);
    await expectBody(FILE, 'Contenu du premier article.');
    await toolbarButton(page, 'Encadré').click();
    await expect(toolbarButton(page, 'Bloc stylé')).toBeDisabled();
  });

  test('écrire dans une page garde ses blocs et ses tableaux', async ({ page }) => {
    writeArticle(`::: inconnu\nDans le bloc.\n\n:::\n\n${TABLE}\n\nFin.`);
    await open(page);
    await selectText(page, 'Fin');
    await page.keyboard.type('Suite');
    await save(page);
    await expectBody(FILE, `::: inconnu\nDans le bloc.\n\n:::\n\n${TABLE}\n\nSuite.`);
  });

  test('modifier un tableau au clavier', async ({ page }) => {
    writeArticle(TABLE);
    await open(page);
    await selectText(page, 'pomme');
    await page.keyboard.type('cerise');
    await page.keyboard.press('Tab');
    await page.keyboard.press('End');
    await page.waitForTimeout(50);
    await page.keyboard.type('0');
    await page.keyboard.press('Shift+Tab');
    await page.keyboard.press('Enter');
    await page.keyboard.press('Enter');
    await page.keyboard.type('figue');
    await page.keyboard.press('Tab');
    await page.keyboard.type('3 | 4');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Enter');
    await page.keyboard.type('Après.');
    await save(page);
    await expectBody(FILE, '| Nom | Prix |\n| --- | ---: |\n| cerise | 10 |\n| poire | 2 |\n| figue | 3 \\| 4 |\n\nAprès.');
  });

  test('effacer ne réunit pas les cellules, et retire une ligne vide', async ({ page }) => {
    writeArticle(TABLE);
    await open(page);
    await selectText(page, 'poire');
    await page.keyboard.press('ArrowLeft');
    await page.waitForTimeout(50);
    await page.keyboard.press('Backspace');
    await expect(page.locator('.btn-save')).toBeDisabled(); // rien n'a changé
    await selectText(page, 'poire');
    await page.keyboard.press('Shift+End');
    await page.keyboard.press('Delete');
    await page.keyboard.press('Tab');
    await page.keyboard.press('End');
    await page.waitForTimeout(50); // ProseMirror lit la sélection du navigateur de façon asynchrone
    await page.keyboard.press('Backspace');
    await page.waitForTimeout(50);
    await page.keyboard.press('Backspace');
    await save(page);
    await expectBody(FILE, '| Nom | Prix |\n| --- | ---: |\n| pomme | 1 |');
  });

  test('coller du texte de plusieurs lignes dans une cellule', async ({ page }) => {
    writeArticle(TABLE);
    await open(page);
    await selectText(page, 'pomme');
    await editor(page).evaluate((el) => {
      const clipboardData = new DataTransfer();
      clipboardData.setData('text/plain', 'un\n\ndeux');
      el.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
    });
    await save(page);
    await expectBody(FILE, TABLE.replace('pomme', 'un deux'));
  });

  test('un tableau copié d\'ailleurs reste un tableau', async ({ page }) => {
    await open(page);
    await editor(page).click();
    await page.keyboard.press('Control+End');
    await page.keyboard.press('Enter');
    await editor(page).evaluate((el) => {
      const clipboardData = new DataTransfer();
      clipboardData.setData('text/html', '<table><thead><tr><th><p>A</p></th><th>B</th></tr></thead><tbody><tr><td><p>1</p><p>2</p></td><td><b>3</b></td></tr></tbody></table>');
      el.dispatchEvent(new ClipboardEvent('paste', { clipboardData, bubbles: true, cancelable: true }));
    });
    await save(page);
    expect(readBody(FILE)).toMatch(/\| A \| B \|\n\| --- \| --- \|\n\| 1 +2 \| \*\*3\*\* \|/);
  });
});
