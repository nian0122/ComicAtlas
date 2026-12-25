import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { fileURLToPath, URL } from 'node:url'

const videoJsElements = new Set([
  'media-i18n',
  'video-player',
  'ca-video-player',
  'media-container',
  'media-buffering-indicator',
  'media-controls',
  'media-controls-backdrop',
  'media-controls-content',
  'media-controls-group',
  'media-play-button',
  'media-seek-button',
  'media-time',
  'media-time-group',
  'media-time-slider',
  'media-slider-track',
  'media-slider-buffer',
  'media-slider-fill',
  'media-slider-thumb',
  'media-slider-preview',
  'media-slider-value',
  'media-mute-button',
  'media-volume-slider',
  'media-captions-button',
  'media-captions-radio-group',
  'media-playback-rate-button',
  'media-playback-rate-radio-group',
  'media-menu',
  'media-menu-content',
  'media-menu-radio-item',
  'media-menu-item-indicator',
  'media-fullscreen-button',
  'media-pip-button',
  'media-hotkey',
  'media-gesture',
  'media-status-announcer',
  'media-seek-indicator',
  'media-seek-indicator-value',
  'media-volume-indicator',
  'media-volume-indicator-fill',
  'media-volume-indicator-value',
])

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [
      vue({
        template: {
          compilerOptions: {
            isCustomElement: (tag) => videoJsElements.has(tag),
          },
        },
      }),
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
