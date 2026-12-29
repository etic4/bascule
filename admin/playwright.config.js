import { defineConfig } from '@playwright/test';
import path from 'path';
import { BASE_URL, PORT } from './e2e/env.js';

const PROJECT_ROOT = path.resolve(import.meta.dirname, '..');

export default defineConfig({
  testDir: './e2e',
  fullyParallel: false,
  retries: 0,
  workers: 1,
  reporter: 'list',
  timeout: 15000,

  use: {
    baseURL: BASE_URL,
    trace: 'on-first-retry',
  },

  globalTeardown: './e2e/global-teardown.js',

  webServer: {
    command: `node ${PROJECT_ROOT}/admin/e2e/start-server.js`,
    port: Number(PORT),
    reuseExistingServer: false,
    timeout: 30000,
  },

  projects: [
    {
      name: 'chromium',
      use: { browserName: 'chromium' },
    },
  ],
});
