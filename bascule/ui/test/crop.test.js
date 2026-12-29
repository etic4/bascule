import assert from 'node:assert/strict';
import { test } from 'node:test';
import { dragCrop } from '../static/crop.js';

const image = { width: 400, height: 200 };
const start = { x: 100, y: 50, width: 200, height: 100 };

test('le cadre déplacé garde sa taille et reste dans l\'image', () => {
  assert.deepEqual(dragCrop(start, 'move', 10, -20, image), { x: 110, y: 30, width: 200, height: 100 });
  assert.deepEqual(dragCrop(start, 'move', 999, 999, image), { x: 200, y: 100, width: 200, height: 100 });
  assert.deepEqual(dragCrop(start, 'move', -999, -999, image), { x: 0, y: 0, width: 200, height: 100 });
});

test('un coin tiré laisse le coin opposé en place', () => {
  assert.deepEqual(dragCrop(start, 'se', 20, 10, image), { x: 100, y: 50, width: 220, height: 110 });
  assert.deepEqual(dragCrop(start, 'nw', 20, 10, image), { x: 120, y: 60, width: 180, height: 90 });
  assert.deepEqual(dragCrop(start, 'ne', 20, 10, image), { x: 100, y: 60, width: 220, height: 90 });
  assert.deepEqual(dragCrop(start, 'sw', 20, 10, image), { x: 120, y: 50, width: 180, height: 110 });
});

test('le cadre ne sort pas de l\'image et garde une taille minimale', () => {
  assert.deepEqual(dragCrop(start, 'se', 999, 999, image), { x: 100, y: 50, width: 300, height: 150 });
  assert.deepEqual(dragCrop(start, 'nw', -999, -999, image), { x: 0, y: 0, width: 300, height: 150 });
  assert.deepEqual(dragCrop(start, 'nw', 999, 999, image), { x: 280, y: 130, width: 20, height: 20 });
  assert.deepEqual(dragCrop(start, 'se', -999, -999, image), { x: 100, y: 50, width: 20, height: 20 });
});
