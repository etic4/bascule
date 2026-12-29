import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

// Mock du module api avant l'import du store — le store capture `getGitStatus`
// au moment de l'import.
const getGitStatusMock = vi.fn();
vi.mock('../api.js', () => ({
  getGitStatus: (...args) => getGitStatusMock(...args),
}));

const { gitStatus } = await import('./gitStatus.svelte.js');

function pushStatus(overrides = {}) {
  return {
    enabled: true,
    hasRemote: true,
    hasUpstream: true,
    lastCommitAt: '2026-12-26T05:00:00Z',
    lastPushAt: null,
    lastPushError: '',
    lastPushErrorAt: null,
    lastFetchError: '',
    lastFetchErrorAt: null,
    ahead: 1,
    ...overrides,
  };
}

beforeEach(() => {
  getGitStatusMock.mockReset();
  gitStatus.stop();
});

afterEach(() => {
  gitStatus.stop();
  vi.useRealTimers();
});

describe('gitStatus.refresh', () => {
  it('populate les champs réactifs avec la réponse API', async () => {
    getGitStatusMock.mockResolvedValue({
      enabled: true,
      hasRemote: true,
      hasUpstream: true,
      lastCommitAt: '2026-04-17T10:00:00Z',
      lastPushAt: '2026-04-17T09:30:00Z',
      lastPushError: '',
      lastPushErrorAt: null,
      lastFetchError: '',
      lastFetchErrorAt: null,
      ahead: 0,
    });

    await gitStatus.refresh();

    expect(gitStatus.enabled).toBe(true);
    expect(gitStatus.hasRemote).toBe(true);
    expect(gitStatus.hasUpstream).toBe(true);
    expect(gitStatus.lastCommitAt).toBe('2026-04-17T10:00:00Z');
    expect(gitStatus.ahead).toBe(0);
    expect(gitStatus.loading).toBe(false);
  });

  it('reste silencieux sur erreur API (pas de crash, loading redevient false)', async () => {
    getGitStatusMock.mockRejectedValue(new Error('boom'));

    await expect(gitStatus.refresh()).resolves.toBeUndefined();
    expect(gitStatus.loading).toBe(false);
  });
});

describe('gitStatus refresh avec suivi de push', () => {
  it('relance après 2 s puis s\'arrête dès que ahead revient à zéro', async () => {
    vi.useFakeTimers();
    getGitStatusMock
      .mockResolvedValueOnce(pushStatus({ ahead: 1 }))
      .mockResolvedValueOnce(pushStatus({ ahead: 0 }));

    await gitStatus.refresh({ trackPush: true });
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(1999);
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(1);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    await vi.advanceTimersByTimeAsync(30000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);
  });

  it('s\'arrête immédiatement quand une erreur de push apparaît', async () => {
    vi.useFakeTimers();
    getGitStatusMock
      .mockResolvedValueOnce(pushStatus())
      .mockResolvedValueOnce(pushStatus({ lastPushError: 'Erreur réseau — remote injoignable' }));

    await gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    await vi.advanceTimersByTimeAsync(30000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);
  });

  it('continue le suivi malgré une erreur de pull indépendante', async () => {
    vi.useFakeTimers();
    const fetchError = 'Conflit local — intervention manuelle requise';
    getGitStatusMock
      .mockResolvedValueOnce(pushStatus({ lastFetchError: fetchError }))
      .mockResolvedValueOnce(pushStatus({ lastFetchError: fetchError }))
      .mockResolvedValueOnce(pushStatus({ ahead: 0, lastFetchError: fetchError }));

    await gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(3);

    await vi.advanceTimersByTimeAsync(10000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(3);
  });

  it('s\'arrête sur erreur API pendant le suivi', async () => {
    vi.useFakeTimers();
    getGitStatusMock
      .mockResolvedValueOnce(pushStatus())
      .mockRejectedValueOnce(new Error('boom'));

    await gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    await vi.advanceTimersByTimeAsync(30000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);
  });

  it('borne un push persistant à 15 relances sur 30 s', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue(pushStatus());

    await gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(28000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(15);
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(16);

    await vi.advanceTimersByTimeAsync(10000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(16);
  });

  it('inclut les délais réseau dans la fenêtre maximale de 30 s', async () => {
    vi.useFakeTimers();
    let resolveInitial;
    getGitStatusMock.mockImplementationOnce(() => new Promise(resolve => { resolveInitial = resolve; }));

    const refreshing = gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(30001);
    resolveInitial(pushStatus());
    await refreshing;

    await vi.advanceTimersByTimeAsync(10000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);
  });

  it('réinitialise la fenêtre sans dupliquer les timers lors de mutations concurrentes', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue(pushStatus());

    await gitStatus.refresh({ trackPush: true });
    await vi.advanceTimersByTimeAsync(10000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(6);

    await Promise.all([
      gitStatus.refresh({ trackPush: true }),
      gitStatus.refresh({ trackPush: true }),
    ]);
    expect(getGitStatusMock).toHaveBeenCalledTimes(8);

    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(9);
    await vi.advanceTimersByTimeAsync(26000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(22);
    await vi.advanceTimersByTimeAsync(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(23);

    await vi.advanceTimersByTimeAsync(10000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(23);
  });

  it('stop() annule le timer de suivi', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue(pushStatus());

    await gitStatus.refresh({ trackPush: true });
    gitStatus.stop();
    await vi.advanceTimersByTimeAsync(30000);

    expect(getGitStatusMock).toHaveBeenCalledTimes(1);
  });

  it('stop() invalide une relance déjà en vol', async () => {
    vi.useFakeTimers();
    let resolveFollowup;
    getGitStatusMock
      .mockResolvedValueOnce(pushStatus())
      .mockImplementationOnce(() => new Promise(resolve => { resolveFollowup = resolve; }));

    await gitStatus.refresh({ trackPush: true });
    vi.advanceTimersByTime(2000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    gitStatus.stop();
    resolveFollowup(pushStatus());
    await Promise.resolve();
    await Promise.resolve();
    await vi.advanceTimersByTimeAsync(30000);

    expect(getGitStatusMock).toHaveBeenCalledTimes(2);
  });
});

describe('gitStatus.startPolling', () => {
  it('appelle refresh immédiatement puis à chaque intervalle', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue({ enabled: true });

    const stop = gitStatus.startPolling();
    // Laisser la microtask initiale s'exécuter.
    await Promise.resolve();
    await Promise.resolve();
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(5 * 60 * 1000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    await vi.advanceTimersByTimeAsync(5 * 60 * 1000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(3);

    stop();
  });

  it('est idempotent : un second appel ne double pas le polling', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue({ enabled: true });

    const stop1 = gitStatus.startPolling();
    const stop2 = gitStatus.startPolling();
    await Promise.resolve();
    await Promise.resolve();
    // Premier appel déclenche un refresh immédiat, le second est no-op.
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);

    await vi.advanceTimersByTimeAsync(5 * 60 * 1000);
    expect(getGitStatusMock).toHaveBeenCalledTimes(2);

    stop1();
    stop2();
  });

  it('stop() arrête le polling', async () => {
    vi.useFakeTimers();
    getGitStatusMock.mockResolvedValue({ enabled: true });

    const stop = gitStatus.startPolling();
    await Promise.resolve();
    stop();

    await vi.advanceTimersByTimeAsync(30 * 60 * 1000);
    // 1 seul appel initial, rien après stop().
    expect(getGitStatusMock).toHaveBeenCalledTimes(1);
  });
});
