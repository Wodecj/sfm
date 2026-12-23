import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

function readPanelVersion() {
  try {
    const meta = JSON.parse(fs.readFileSync(path.resolve(__dirname, '../version.json'), 'utf8'))
    if (meta && meta.version) return String(meta.version)
  } catch {
    // Standalone checkout fallback
  }
  try {
    const pkg = JSON.parse(fs.readFileSync(path.resolve(__dirname, 'package.json'), 'utf8'))
    if (pkg && pkg.version) return String(pkg.version).replace(/\.0$/, '')
  } catch {
    // ignore
  }
  return 'dev'
}

export default defineConfig({
  plugins: [
    vue(),
    {
      name: 'sfm-stamp-panel-version',
      transformIndexHtml(html) {
        return html.replace(/__SFM_PANEL_VERSION__/g, readPanelVersion())
      },
    },
  ],
  resolve: {
    alias: {
      pfetch: path.resolve(__dirname, 'src/lib/pfetch.js'),
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    sourcemap: false,
    assetsInlineLimit: 0,
  },
  server: {
    host: '127.0.0.1',
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:23333',
        changeOrigin: true,
      },
    },
  },
})
