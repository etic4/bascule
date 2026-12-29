import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';

// Environnement de test Node : stubber window avec un EventTarget minimal.
// addEventListener / removeEventListener / dispatchEvent sont fournis nativement.
globalThis.window = new EventTarget();

const pingMock = vi.fn();
const logoutMock = vi.fn();
const autoSaveMock = vi.fn();

vi.mock('../api.js', () => ({
  ping: (...args) => pingMock(...args),
}));
vi.mock('./auth.svelte.js', () => ({
  logout: (...args) => logoutMock(...args),
}));
vi.mock('./editor.svelte.js', () => ({
  autoSaveIfDirty: (...args) => autoSaveMock(...args),
}));

const {
  startHeartbeat,
  stopHeartbeat,
  __test,
} = await import('./heartbeat.svelte.js');

beforeEach(() => {
  pingMock.mockReset();
  logoutMock.mockReset();
  autoSaveMock.mockReset();
  pingMock.mockResolvedValue(null);
  logoutMock.mockResolvedValue(undefined);
  autoSaveMock.mockResolvedValue(undefined);
  stopHeartbeat();
});

afterEach(() => {
  stopHeartbeat();
  vi.useRealTimers();
});

describe('startHeartbeat / stopHeartbeat', () => {
  it('est idempotent : deux appels ne doublent pas l’intervalle', async () => {
    vi.useFakeTimers();
    startHeartbeat();
    startHeartbeat();

    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();
    expect(pingMock).toHaveBeenCalledTimes(1);
  });

  it('envoie un ping à chaque tick tant que l’activité est récente', async () => {
    vi.useFakeTimers();
    startHeartbeat();

    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();
    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();

    expect(pingMock).toHaveBeenCalledTimes(2);
    expect(logoutMock).not.toHaveBeenCalled();
  });

  it('un mousemove repousse le seuil d’inactivité', async () => {
    vi.useFakeTimers();
    startHeartbeat();
    // Simule activité pendant plusieurs ticks — jamais de logout.
    for (let i = 0; i < 3; i++) {
      await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
      await Promise.resolve();
      window.dispatchEvent(new Event('mousemove'));
    }
    expect(logoutMock).not.toHaveBeenCalled();
    expect(pingMock).toHaveBeenCalledTimes(3);
  });
});

describe('idle timeout', () => {
  it('dépasser IDLE_LIMIT_MS déclenche autoSaveIfDirty puis logout', async () => {
    vi.useFakeTimers();
    startHeartbeat();

    // Force lastActivity loin dans le passé.
    __test.setLastActivity(Date.now() - __test.IDLE_LIMIT_MS - 1000);

    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();
    await Promise.resolve();

    expect(autoSaveMock).toHaveBeenCalledTimes(1);
    expect(logoutMock).toHaveBeenCalledTimes(1);
    // autoSaveIfDirty doit être appelé AVANT logout.
    expect(autoSaveMock.mock.invocationCallOrder[0])
      .toBeLessThan(logoutMock.mock.invocationCallOrder[0]);
    // Le heartbeat doit s’être arrêté : pas de ping.
    expect(pingMock).not.toHaveBeenCalled();
    expect(__test.isRunning).toBe(false);
  });
});

describe('ping 401', () => {
  it('déclenche un logout local immédiat', async () => {
    vi.useFakeTimers();
    pingMock.mockRejectedValueOnce({ status: 401, message: 'expired' });
    startHeartbeat();

    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();
    await Promise.resolve();

    expect(logoutMock).toHaveBeenCalledTimes(1);
    expect(__test.isRunning).toBe(false);
  });

  it('autres erreurs (réseau, 5xx) sont avalées sans logout', async () => {
    vi.useFakeTimers();
    pingMock.mockRejectedValue({ status: 500, message: 'boom' });
    startHeartbeat();

    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();
    await vi.advanceTimersByTimeAsync(__test.HEARTBEAT_MS);
    await Promise.resolve();

    expect(logoutMock).not.toHaveBeenCalled();
    expect(__test.isRunning).toBe(true);
  });
});
