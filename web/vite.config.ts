import { readFileSync } from 'node:fs'
import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv, type Plugin } from 'vite'

// The public job pages (made by the backend, internal/application/site) use the app's two fonts under fixed names.
const FONTS: Record<string, string> = {
  'fonts/geist.woff2': '@fontsource-variable/geist/files/geist-latin-wght-normal.woff2',
  'fonts/newsreader.woff2': '@fontsource-variable/newsreader/files/newsreader-latin-wght-normal.woff2',
}
const font = (name: string) => readFileSync(new URL(`./node_modules/${FONTS[name]}`, import.meta.url))

const publicFonts: Plugin = {
  name: 'public-fonts',
  configureServer(server) {
    server.middlewares.use((req, res, next) => {
      const name = (req.url ?? '').slice(1)
      if (!(name in FONTS)) return next()
      res.setHeader('Content-Type', 'font/woff2')
      res.end(font(name))
    })
  },
  generateBundle() {
    if (this.environment.name !== 'client') return
    for (const fileName of Object.keys(FONTS)) this.emitFile({ type: 'asset', fileName, source: font(fileName) })
  },
}

// The dev server forwards /api to the Go backend, so browser and API share one origin
// and the session cookie works without CORS. VITE_API_PROXY picks the backend (default :8080).
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const api = env.VITE_API_PROXY || 'http://localhost:8080'

  return {
    plugins: [tanstackRouter({ target: 'react', autoCodeSplitting: true }), react(), tailwindcss(), publicFonts],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      proxy: {
        '/api': { target: api, changeOrigin: false },
        // public pages made by the backend, like in deploy/Caddyfile
        '^/(job-openings(/.*)?|sitemap\\.xml)(\\?.*)?$': { target: api, changeOrigin: false },
      },
    },
    build: {
      sourcemap: true,
      rolldownOptions: {
        output: {
          // the resume writer's code editor: its core is a file of its own, loaded beside the rest and cached longer
          codeSplitting: {
            groups: [
              {
                name: 'editor-core',
                test: /node_modules[\\/](@codemirror[\\/](state|view)|style-mod|w3c-keyname|crelt)[\\/]/,
              },
            ],
          },
        },
      },
    },
  }
})
