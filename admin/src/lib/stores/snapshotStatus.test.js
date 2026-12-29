import { describe, it, expect, vi, beforeEach } from 'vitest';

const getSnapshotStatus = vi.fn();
const createSnapshot = vi.fn();
vi.mock('../api.js', () => ({
  getSnapshotStatus: (...args) => getSnapshotStatus(...args),
  createSnapshot: (...args) => createSnapshot(...args),
}));

const { snapshotStatus } = await import('./snapshotStatus.svelte.js');

const at = (id) => ({ last: { id }, error: '', error_at: null });

beforeEach(async () => {
  createSnapshot.mockReset();
  getSnapshotStatus.mockReset().mockResolvedValue(at(1));
  await snapshotStatus.refresh();
});

describe('snapshotStatus', () => {
  it('signale un échec, puis son rétablissement', async () => {
    getSnapshotStatus.mockResolvedValue({ last: { id: 1 }, error: 'disque plein', error_at: '2026-12-29T12:00:00Z' });
    await snapshotStatus.refresh();
    expect(snapshotStatus.last.id).toBe(1);
    expect(snapshotStatus.error).toBe('disque plein');
    getSnapshotStatus.mockResolvedValue(at(2));
    await snapshotStatus.refresh();
    expect(snapshotStatus.error).toBe('');
  });

  it("ne déclare l'historique indisponible que sur une erreur 503", async () => {
    getSnapshotStatus.mockRejectedValue({ status: 500 });
    await snapshotStatus.refresh();
    expect(snapshotStatus.unavailable).toBe(false);
    expect(snapshotStatus.last.id).toBe(1);
    getSnapshotStatus.mockRejectedValue({ status: 503 });
    await snapshotStatus.refresh();
    expect(snapshotStatus.unavailable).toBe(true);
  });

  it('take distingue un nouveau snapshot du dernier existant', async () => {
    createSnapshot.mockResolvedValue({ id: 1 });
    expect(await snapshotStatus.take()).toBe(false);
    createSnapshot.mockResolvedValue({ id: 2 });
    expect(await snapshotStatus.take('avant refonte')).toBe(true);
    expect(createSnapshot).toHaveBeenLastCalledWith('avant refonte');
  });

  it("take transmet l'erreur et rafraîchit l'état", async () => {
    createSnapshot.mockRejectedValue({ status: 500 });
    getSnapshotStatus.mockResolvedValue({ last: { id: 1 }, error: 'disque plein', error_at: null });
    await expect(snapshotStatus.take()).rejects.toEqual({ status: 500 });
    expect(snapshotStatus.error).toBe('disque plein');
  });
});
