import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The platform's web app (platform-plan step 7). In development the page calls /api, which Vite
// forwards to the API on :8080 — one origin for the app and its API. Generated sites are never
// served from here: they come from SITES_URL, another origin.
export default defineConfig({
  plugins: [react()],
  build: { outDir: 'dist', emptyOutDir: true },
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    proxy: { '/api': { target: 'http://127.0.0.1:8080', rewrite: (p) => p.replace(/^\/api/, '') } },
    // @archdoc/app links to the engine beside this repository.
    fs: { allow: ['.', '../../archdoc/web'] },
  },
  // The link is kept as this package's own path, so the app's stylesheets find their fonts in this
  // node_modules — not the engine's, which CI and the production build do not install.
  resolve: { preserveSymlinks: true },
})
