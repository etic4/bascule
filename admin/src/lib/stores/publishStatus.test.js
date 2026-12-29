import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

const getPublishStatusMock = vi.fn();
vi.mock('../api.js', () => ({
  getPublishStatus: (...args) => getPublishStatusMock(...args),
}));

const { publishStatus } = await import('./publishStatus.svelte.js');

beforeEach(() => {
  getPublishStatusMock.mockReset();
  publishStatus.stop();
});

afterEach(() => {
  publishStatus.stop();
  vi.useRealTimers();
});

describe('publishStatus.refresh', () => {
  it('populate les champs réactifs avec la réponse API', async () => {
    getPublishStatusMock.mockResolvedValue({
      last_publish_at: '2026-04-17T10:00:00Z',
      pending_count: 2,
      pending_paths: [
        { path: 'blog/article.md', mod_time: '2026-04-17T11:00:00Z' },
        { path: 'apropos.md', mod_time: '2026-04-17T11:05:00Z' },
      ],
    });

    await publishStatus.refresh();

    expect(publishStatus.lastPublishAt).toBe('2026-04-17T10:00:00Z');
    expect(publishStatus.pendingCount).toBe(2);
    expect(publishStatus.pendingPaths).toHaveLength(2);
    expect(publishStatus.loading).toBe(false);
  });

  it('traite last_publish_at null comme "jamais publié"', async () => {
    getPublishStatusMock.mockResolvedValue({
      last_publish_at: null,
      pending_count: 0,
      pending_paths: [],
    });

    await publishStatus.refresh();

    expect(publishStatus.lastPublishAt).toBeNull();
    expect(publishStatus.pendingCount).toBe(0);
  });

  it('reste silencieux sur erreur API', async () => {
    getPublishStatusMock.mockRejectedValue(new Error('boom'));
    await expect(publishStatus.refresh()).resolves.toBeUndefined();
    expect(publishStatus.loading).toBe(false);
  });
});

describe('publishStatus.isPending', () => {
  it('retourne true pour un path présent dans pending_paths', async () => {
    getPublishStatusMock.mockResolvedValue({
      last_publish_at: '2026-04-17T10:00:00Z',
      pending_count: 1,
      pending_paths: [{ path: 'blog/article.md', mod_time: '2026-04-17T11:00:00Z' }],
    });
    await publishStatus.refresh();

    expect(publishStatus.isPending('blog/article.md')).toBe(true);
    expect(publishStatus.isPending('blog/other.md')).toBe(false);
    expect(publishStatus.isPending('')).toBe(false);
    expect(publishStatus.isPending(null)).toBe(false);
  });
});

describe('publishStatus.pendingCountInSubtree', () => {
  async function loadPending(paths) {
    getPublishStatusMock.mockResolvedValue({
      last_publish_at: '2026-04-17T10:00:00Z',
      pending_count: paths.length,
      pending_paths: paths.map(p => ({ path: p, mod_time: '2026-04-17T11:00:00Z' })),
    });
    await publishStatus.refresh();
  }

  it('retourne 0 pour une section sans enfant modifié', async () => {
    await loadPending([]);
    const section = {
      path: 'blog/',
      name: 'blog',
      is_section: true,
      children: [
        { path: 'blog/article.md', name: 'article', is_section: false },
      ],
    };
    expect(publishStatus.pendingCountInSubtree(section)).toBe(0);
  });

  it('compte _index.md + pages directes modifiées', async () => {
    await loadPending(['blog/_index.md', 'blog/a.md', 'blog/b.md']);
    const section = {
      path: 'blog/',
      name: 'blog',
      is_section: true,
      children: [
        { path: 'blog/a.md', name: 'a', is_section: false },
        { path: 'blog/b.md', name: 'b', is_section: false },
        { path: 'blog/c.md', name: 'c', is_section: false },
      ],
    };
    expect(publishStatus.pendingCountInSubtree(section)).toBe(3);
  });

  it('rollup récursif : sous-section incluse', async () => {
    await loadPending(['blog/archives/2024.md']);
    const section = {
      path: 'blog/',
      name: 'blog',
      is_section: true,
      children: [
        { path: 'blog/a.md', name: 'a', is_section: false },
        {
          path: 'blog/archives/',
          name: 'archives',
          is_section: true,
          children: [
            { path: 'blog/archives/2024.md', name: '2024', is_section: false },
          ],
        },
      ],
    };
    expect(publishStatus.pendingCountInSubtree(section)).toBe(1);
  });

  it('compte aussi le _index.md de sous-section', async () => {
    await loadPending(['blog/archives/_index.md']);
    const section = {
      path: 'blog/',
      name: 'blog',
      is_section: true,
      children: [
        {
          path: 'blog/archives/',
          name: 'archives',
          is_section: true,
          children: [],
        },
      ],
    };
    expect(publishStatus.pendingCountInSubtree(section)).toBe(1);
  });

  it('page feuille : 1 si pending, 0 sinon', async () => {
    await loadPending(['blog/a.md']);
    expect(publishStatus.pendingCountInSubtree({ path: 'blog/a.md', is_section: false })).toBe(1);
    expect(publishStatus.pendingCountInSubtree({ path: 'blog/b.md', is_section: false })).toBe(0);
  });

  it('node null ou undefined → 0', () => {
    expect(publishStatus.pendingCountInSubtree(null)).toBe(0);
    expect(publishStatus.pendingCountInSubtree(undefined)).toBe(0);
  });
});

describe('publishStatus.startPolling', () => {
  it('appelle refresh immédiatement puis toutes les 10s', async () => {
    vi.useFakeTimers();
    getPublishStatusMock.mockResolvedValue({ last_publish_at: null, pending_count: 0, pending_paths: [] });

    const stop = publishStatus.startPolling();
    await Promise.resolve();
    await Promise.resolve();
    expect(getPublishStatusMock).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(10_000);
    expect(getPublishStatusMock).toHaveBeenCalledTimes(2);

    await vi.advanceTimersByTimeAsync(10_000);
    expect(getPublishStatusMock).toHaveBeenCalledTimes(3);

    stop();
  });

  it('est idempotent', async () => {
    vi.useFakeTimers();
    getPublishStatusMock.mockResolvedValue({ last_publish_at: null, pending_count: 0, pending_paths: [] });

    const stop1 = publishStatus.startPolling();
    const stop2 = publishStatus.startPolling();
    await Promise.resolve();
    await Promise.resolve();
    expect(getPublishStatusMock).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(10_000);
    expect(getPublishStatusMock).toHaveBeenCalledTimes(2);

    stop1();
    stop2();
  });

  it('stop() arrête le polling', async () => {
    vi.useFakeTimers();
    getPublishStatusMock.mockResolvedValue({ last_publish_at: null, pending_count: 0, pending_paths: [] });

    const stop = publishStatus.startPolling();
    await Promise.resolve();
    stop();

    await vi.advanceTimersByTimeAsync(5 * 60 * 1000);
    expect(getPublishStatusMock).toHaveBeenCalledTimes(1);
  });
});
