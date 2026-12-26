import { fileURLToPath, URL } from 'node:url'

import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

// The dev server forwards /api to the Go backend, so browser and API share one origin
// and the session cookie works without CORS. VITE_API_PROXY picks the backend (default :8080).
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const api = env.VITE_API_PROXY || 'http://localhost:8080'

  return {
    plugins: [tanstackRouter({ target: 'react', autoCodeSplitting: true }), react(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      proxy: { '/api': { target: api, changeOrigin: false } },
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
