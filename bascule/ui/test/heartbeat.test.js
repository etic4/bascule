import assert from 'node:assert/strict';
import { beforeEach, test } from 'node:test';
import { HEARTBEAT_MS, IDLE_LIMIT_MS, startHeartbeat } from '../static/heartbeat.js';

let status, pings, left, target, storage;

beforeEach((t) => {
  t.mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1e12 });
  [status, pings, left, target] = [204, 0, 0, new EventTarget()];
  const data = new Map();
  storage = { getItem: (k) => data.get(k) ?? null, setItem: (k, v) => data.set(k, v) };
});

const start = (options) => startHeartbeat({
  ping: async () => { pings++; if (status === 0) throw new Error('réseau'); return status; },
  leave: async () => { left++; },
  target, storage, ...options,
});

async function beat(t, count = 1) {
  for (let i = 0; i < count; i++) {
    t.mock.timers.tick(HEARTBEAT_MS);
    await new Promise(setImmediate);
  }
}

const idleBeats = IDLE_LIMIT_MS / HEARTBEAT_MS;

test('un battement par minute', async (t) => {
  start();
  await beat(t, 3);
  assert.deepEqual([pings, left], [3, 0]);
});

test('une longue inactivité ferme la session', async (t) => {
  start();
  await beat(t, idleBeats);
  assert.equal(left, 0);
  await beat(t, 3);
  assert.equal(left, 1);
  assert.equal(pings, idleBeats);
});

test('l’activité repousse la déconnexion', async (t) => {
  start();
  await beat(t, idleBeats);
  target.dispatchEvent(new Event('keydown'));
  await beat(t, idleBeats);
  assert.equal(left, 0);
});

test('l’activité d’un autre onglet compte aussi', async (t) => {
  start();
  const other = new EventTarget();
  start({ target: other });
  await beat(t, idleBeats);
  other.dispatchEvent(new Event('click'));
  await beat(t, 5);
  assert.equal(left, 0);
});

test('une session expirée fait quitter la page', async (t) => {
  start();
  status = 401;
  await beat(t, 2);
  assert.deepEqual([pings, left], [1, 1]);
});

test('une panne passagère est ignorée', async (t) => {
  start();
  for (status of [0, 500]) await beat(t);
  assert.deepEqual([pings, left], [2, 0]);
});
