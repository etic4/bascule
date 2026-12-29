import { describe, it, expect, vi, beforeEach } from 'vitest';

// Mock du store gitStatus : intercepte l'import dynamique depuis api.js.
// Doit être déclaré AVANT l'import de ./api.js (vi.mock est hoisté au top du fichier).
const refreshMock = vi.fn();
vi.mock('./stores/gitStatus.svelte.js', () => ({
  gitStatus: { refresh: refreshMock },
}));
const publishRefreshMock = vi.fn();
vi.mock('./stores/publishStatus.svelte.js', () => ({
  publishStatus: { refresh: publishRefreshMock },
}));

import {
  listContent,
  readFile,
  writeFile,
  createSection,
  createPage,
  deleteContent,
  margoBuild,
  previewPage,
  getPublishStatus,
} from './api.js';

// Helper to create a mock Response
function mockResponse(body, { ok = true, status = 200 } = {}) {
  const text = typeof body === 'string' ? body : JSON.stringify(body);
  return {
    ok,
    status,
    text: () => Promise.resolve(text),
  };
}

beforeEach(() => {
  globalThis.fetch = vi.fn();
});

describe('listContent', () => {
  it('calls GET /api/content', async () => {
    const data = [{ slug: 'test', title: 'Test' }];
    globalThis.fetch.mockResolvedValue(mockResponse(data));

    const result = await listContent();

    expect(globalThis.fetch).toHaveBeenCalledWith('/api/content', {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
    });
    expect(result).toEqual(data);
  });
});

describe('readFile', () => {
  it('encodes the path parameter correctly', async () => {
    const fileData = { front_matter: { title: 'Hello' }, body: '# Hello' };
    globalThis.fetch.mockResolvedValue(mockResponse(fileData));

    await readFile('publications/mon article/_index.md');

    const url = globalThis.fetch.mock.calls[0][0];
    expect(url).toBe('/api/content/read?path=publications%2Fmon%20article%2F_index.md');
  });

  it('returns parsed JSON response', async () => {
    const fileData = { front_matter: { title: 'Hello' }, body: 'content' };
    globalThis.fetch.mockResolvedValue(mockResponse(fileData));

    const result = await readFile('test/_index.md');
    expect(result).toEqual(fileData);
  });
});

describe('writeFile', () => {
  it('sends correct JSON body with front_matter key', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));

    const fm = { title: 'Mon titre', weight: 1 };
    await writeFile('test/_index.md', fm, '# Contenu');

    expect(globalThis.fetch).toHaveBeenCalledWith('/api/content/write', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        path: 'test/_index.md',
        front_matter: { title: 'Mon titre', weight: 1 },
        body: '# Contenu',
      }),
    });
  });
});

describe('createSection', () => {
  it('sends slug, title, weight', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));

    await createSection('ma-section', 'Ma Section', 5);

    expect(globalThis.fetch).toHaveBeenCalledWith('/api/content/section', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ slug: 'ma-section', title: 'Ma Section', weight: 5, parent: '' }),
    });
  });
});

describe('createPage', () => {
  it('sends section, slug, title, weight', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));

    await createPage('publications', 'mon-article', 'Mon Article', 3);

    expect(globalThis.fetch).toHaveBeenCalledWith('/api/content/page', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        section: 'publications',
        slug: 'mon-article',
        title: 'Mon Article',
        weight: 3,
      }),
    });
  });
});

describe('deleteContent', () => {
  it('uses DELETE method with encoded path', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));

    await deleteContent('publications/mon article/_index.md');

    const [url, opts] = globalThis.fetch.mock.calls[0];
    expect(opts.method).toBe('DELETE');
    // Les / sont préservés, seuls les segments sont encodés
    expect(url).toBe('/api/content/publications/mon%20article/_index.md');
  });
});

describe('margoBuild', () => {
  it('extracts .output from response', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse({ output: 'Build succeeded', status: 'ok' })
    );

    const result = await margoBuild();
    expect(result).toBe('Build succeeded');
  });
});

describe('previewPage', () => {
  it('returns rendered HTML', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse('<html><body>Hello</body></html>')
    );

    const result = await previewPage('guide/intro.md', { title: 'Intro' }, '# Hello');
    expect(result).toBe('<html><body>Hello</body></html>');
    expect(globalThis.fetch).toHaveBeenCalledWith('/api/preview', expect.objectContaining({
      method: 'POST',
    }));
  });
});

describe('error handling', () => {
  it('throws error object for non-OK text response', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse('Something went wrong', { ok: false, status: 500 })
    );

    await expect(listContent()).rejects.toMatchObject({ status: 500, message: 'Something went wrong' });
  });

  it('extracts error field from non-OK JSON response', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse(JSON.stringify({ error: 'Not found' }), { ok: false, status: 404 })
    );

    await expect(readFile('missing.md')).rejects.toMatchObject({ status: 404, message: 'Not found' });
  });

  it('falls back to raw text when JSON has no error field', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse(JSON.stringify({ detail: 'some detail' }), { ok: false, status: 400 })
    );

    await expect(listContent()).rejects.toMatchObject({ status: 400, message: '{"detail":"some detail"}' });
  });

  it('error toString() returns message for backwards compatibility', async () => {
    globalThis.fetch.mockResolvedValue(
      mockResponse(JSON.stringify({ error: 'test error' }), { ok: false, status: 500 })
    );

    try {
      await listContent();
    } catch (e) {
      expect(`${e}`).toBe('test error');
      expect(e.status).toBe(500);
    }
  });
});

describe('empty response', () => {
  it('returns null for empty response body', async () => {
    globalThis.fetch.mockResolvedValue({
      ok: true,
      status: 204,
      text: () => Promise.resolve(''),
    });

    const result = await listContent();
    expect(result).toBeNull();
  });
});

describe('gitStatus refresh event-driven', () => {
  beforeEach(() => {
    refreshMock.mockClear();
  });

  // Laisse le temps aux imports dynamiques fire-and-forget de résoudre.
  // 50ms : seuil confortable pour les deux imports (gitStatus + publishStatus)
  // + l'appel .refresh() subséquent dans jsdom.
  async function flushAsync() {
    await new Promise(r => setTimeout(r, 50));
  }

  it('déclenche le suivi de push après un POST réussi sur /content/write', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));
    await writeFile('p.md', {}, 'body');
    await flushAsync();
    expect(refreshMock).toHaveBeenCalledOnce();
    expect(refreshMock).toHaveBeenCalledWith({ trackPush: true });
  });

  it('ne déclenche PAS le refresh sur un GET', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse([]));
    await listContent();
    await flushAsync();
    expect(refreshMock).not.toHaveBeenCalled();
  });

  it('ne déclenche PAS le refresh sur /login', async () => {
    const { login } = await import('./api.js');
    globalThis.fetch.mockResolvedValue(mockResponse({ token: 't', username: 'a', role: 'admin' }));
    await login('a', 'b');
    await flushAsync();
    expect(refreshMock).not.toHaveBeenCalled();
  });

  it('ne déclenche PAS le refresh sur /setup', async () => {
    const { setupFirstUser } = await import('./api.js');
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));
    await setupFirstUser('a', 'b');
    await flushAsync();
    expect(refreshMock).not.toHaveBeenCalled();
  });

  it('ne déclenche PAS le refresh en cas d\'échec HTTP', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse('boom', { ok: false, status: 500 }));
    try { await writeFile('p.md', {}, 'body'); } catch {}
    await flushAsync();
    expect(refreshMock).not.toHaveBeenCalled();
  });
});

describe('getPublishStatus', () => {
  it('calls GET /api/publish-status', async () => {
    const data = { last_publish_at: '2026-04-17T10:00:00Z', pending_count: 1, pending_paths: [] };
    globalThis.fetch.mockResolvedValue(mockResponse(data));
    const result = await getPublishStatus();
    expect(globalThis.fetch).toHaveBeenCalledWith('/api/publish-status', {
      method: 'GET',
      headers: { 'Content-Type': 'application/json' },
    });
    expect(result).toEqual(data);
  });
});

describe('publishStatus refresh event-driven', () => {
  beforeEach(() => {
    publishRefreshMock.mockClear();
  });
  async function flushAsync() {
    for (let i = 0; i < 5; i++) {
      await new Promise(r => setTimeout(r, 0));
    }
  }

  it('déclenche publishStatus.refresh() après un POST sur /content/write', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ ok: true }));
    await writeFile('p.md', {}, 'body');
    await flushAsync();
    expect(publishRefreshMock).toHaveBeenCalledOnce();
  });

  it('ne déclenche PAS le refresh sur un GET de /publish-status', async () => {
    globalThis.fetch.mockResolvedValue(mockResponse({ last_publish_at: null, pending_count: 0, pending_paths: [] }));
    await getPublishStatus();
    await flushAsync();
    expect(publishRefreshMock).not.toHaveBeenCalled();
  });
});
