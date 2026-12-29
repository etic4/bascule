import { describe, it, expect, vi, beforeEach } from 'vitest';

const writeFileMock = vi.fn();
vi.mock('../api.js', () => ({
  writeFile: (...args) => writeFileMock(...args),
}));

const editor = await import('./editor.svelte.js');

beforeEach(() => {
  writeFileMock.mockReset();
  editor.clearEditor();
});

describe('autoSaveIfDirty', () => {
  it('no-op si aucun fichier chargé', async () => {
    await editor.autoSaveIfDirty();
    expect(writeFileMock).not.toHaveBeenCalled();
  });

  it('no-op si le fichier n’est pas dirty', async () => {
    editor.setCurrentFile('blog/article.md', { title: 'x' }, 'body', 'hash1');
    await editor.autoSaveIfDirty();
    expect(writeFileMock).not.toHaveBeenCalled();
  });

  it('appelle writeFile avec hash et marque setClean au succès', async () => {
    editor.setCurrentFile('blog/article.md', { title: 'x' }, 'body', 'hash1');
    editor.updateBody('body modifié');
    const state = editor.getEditorState();
    expect(state.dirty).toBe(true);

    writeFileMock.mockResolvedValue({ hash: 'hash2' });
    await editor.autoSaveIfDirty();

    expect(writeFileMock).toHaveBeenCalledWith(
      'blog/article.md',
      { title: 'x' },
      'body modifié',
      'hash1',
    );
    expect(state.dirty).toBe(false);
    expect(state.hash).toBe('hash2');
  });

  it('avale les erreurs (conflit 409, réseau, etc.)', async () => {
    editor.setCurrentFile('blog/article.md', { title: 'x' }, 'body', 'hash1');
    editor.updateBody('body modifié');
    writeFileMock.mockRejectedValue({ status: 409, message: 'conflit' });

    await expect(editor.autoSaveIfDirty()).resolves.toBeUndefined();
    // Reste dirty puisque le save a échoué.
    expect(editor.getEditorState().dirty).toBe(true);
  });
});
