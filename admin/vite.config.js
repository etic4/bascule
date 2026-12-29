import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";

export default defineConfig({
  plugins: [svelte()],
  base: '/',
  clearScreen: false,
  server: {
    port: 1420,
    strictPort: true,
    fs: { allow: ['..'] }, // style, icônes et traductions viennent de bascule/ui
    proxy: {
      '/admin': 'http://localhost:8090',
      '/api': 'http://localhost:8090',
      '/css': 'http://localhost:8090',
      '/static': 'http://localhost:8090',
      '/medias': 'http://localhost:8090',
    }
  },
  test: {
    environment: 'node',
    exclude: ['e2e/**', 'node_modules/**'],
  },
});
