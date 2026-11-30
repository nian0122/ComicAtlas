import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [
      vue(),
      {
        name: 'management-entry',
        configureServer(server) {
          server.middlewares.use('/manage-entry', (_request, response) => {
            response.writeHead(302, { Location: '/manage' })
            response.end()
          })
        },
      },
    ],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      host: '127.0.0.1',
      port: Number(env.VITE_DEV_PORT || 5178),
      // 并行工作树与测试产物会频繁替换临时文件；监听它们会让开发服务器因 EBUSY 退出。
      watch: {
        ignored: [
          '**/.git/**',
          '**/node_modules/**',
          '**/.agents/**',
          '**/test-results/**',
          '**/playwright-report/**',
          // 原子写入会在源文件旁生成隐藏临时目录，监听它们会让 Vite 因 EBUSY 退出。
          '**/.*.tmpdir/**',
          '**/*.tmp',
        ],
      },
      proxy: {
        '/api/v1': env.VITE_BACKEND_PROXY_TARGET || 'http://127.0.0.1:19180',
      },
    },
  }
})
