import { defineConfig } from 'vite'
import type { Plugin } from 'vite'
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

// The engine's app is reached through node_modules, which the watcher ignores, and is known by that
// path (preserveSymlinks, below). So its real folder is watched, and each change is told under the
// linked path: else a reload serves the copy loaded first, and an engine change is never seen.
function watchEngineApp(): Plugin {
  const at = (p: string) => decodeURIComponent(new URL(p, import.meta.url).pathname)
  const real = at('../../archdoc/web/app')
  const linked = at('node_modules/@archdoc/app')
  return {
    name: 'watch-engine-app',
    apply: 'serve',
    configureServer(server) {
      // Vite's type leaves out the emitter chokidar's watcher is.
      const watcher = server.watcher as typeof server.watcher & { emit(event: 'change', file: string): boolean }
      watcher.add(real)
      watcher.on('change', (file) => {
        if (file.startsWith(real + '/')) watcher.emit('change', linked + file.slice(real.length))
      })
    },
  }
}

// The tab's icons are the engine's files, named from index.html. A build takes each into assets/; the
// development server leaves the link as written, which from / would name the app's page. So, in
// development only, they name the engine's folder where Vite serves it (fs.allow, below) — before Vite
// reads the page, which would otherwise resolve the link against a deeper page's path.
function engineBrandInDevelopment(): Plugin {
  const brand = decodeURIComponent(new URL('../../archdoc/web/brand/', import.meta.url).pathname)
  return { name: 'engine-brand-in-development', apply: 'serve', transformIndexHtml: { order: 'pre', handler: (html) => html.replaceAll('"../../archdoc/web/brand/', `"/@fs${brand}`) } }
}

export default defineConfig({
  plugins: [
    react(),
    watchEngineApp(),
    engineBrandInDevelopment(),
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
