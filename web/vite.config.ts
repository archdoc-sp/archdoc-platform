import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The platform's web app (platform-plan step 7). In development the page calls /api, which Vite
// forwards to the API on :8080 — one origin for the app and its API. A run's documentation is
// rendered here, by the shared app, from data the API serves (web/src/hosted.ts).
// The page runs under the app's Content-Security-Policy (serve.Policy in the engine): it renders a
// stranger's repository, sanitised, and this is the second line. Built pages only: in development
// Vite needs an inline script of its own.
const policy =
  "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
  "font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-src 'none'"

export default defineConfig({
  plugins: [
    react(),
    {
      name: 'content-security-policy',
      apply: 'build',
      transformIndexHtml: (html) => html.replace('<head>', `<head>\n    <meta http-equiv="Content-Security-Policy" content="${policy}" />`),
    },
  ],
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
  // Nor is it pre-bundled, as a dependency would be: the engine beside this repository changes, and
  // the development server would keep serving the copy it bundled first. Its own dependencies are.
  optimizeDeps: { exclude: ['@archdoc/app'], include: ['@tanstack/react-router', '@xyflow/react', 'dompurify', 'marked'] },
})
