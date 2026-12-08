import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

const proxy = {
  '^/api/': {
    target: process.env.JUDGE_API_TARGET || 'http://127.0.0.1:8080',
    rewrite: (path: string) => path.slice('/api'.length),
  },
}

export default defineConfig({
  plugins: [react()],
  server: { proxy },
  preview: { proxy },
})
