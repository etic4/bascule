import { defineConfig } from '@playwright/test';
import { BASE_URL, PORT } from './env.js';

export default defineConfig({
  testDir: '.',
  fullyParallel: false,
  retries: 0,
  workers: 1,
  reporter: 'list',
  timeout: 15000,

  use: {
    baseURL: BASE_URL,
    trace: 'on-first-retry',
  },

  globalTeardown: './global-teardown.js',

  webServer: {
    command: 'node start-server.js',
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
