import path from 'path'
import type { PluginOption } from 'vite'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import { VitePWA } from 'vite-plugin-pwa'
import { createSvgIconsPlugin } from 'vite-plugin-svg-icons'

function setupPlugins(env: ImportMetaEnv): PluginOption[] {
  return [
    vue(),
    env.VITE_GLOB_APP_PWA === 'true' && VitePWA({
      injectRegister: 'auto',
      manifest: {
        name: 'AnGe-Panel',
        short_name: 'AnGe-Panel',
        icons: [
          { src: 'pwa-192x192.png', sizes: '192x192', type: 'image/png' },
          { src: 'pwa-512x512.png', sizes: '512x512', type: 'image/png' },
        ],
      },
    }),
    createSvgIconsPlugin({
      iconDirs: [path.resolve(process.cwd(), 'src/assets/svg-icons')],
      symbolId: '[name]',
    }),
  ]
}

export default defineConfig((env) => {
  const viteEnv = loadEnv(env.mode, process.cwd()) as unknown as ImportMetaEnv

  return {
    resolve: {
      alias: {
        '@': path.resolve(process.cwd(), 'src'),
      },
    },
    plugins: setupPlugins(viteEnv),
    server: {
      host: '0.0.0.0',
      port: 3005,
      strictPort: true,
      open: false,
      proxy: {
        '/api': {
          target: viteEnv.VITE_APP_API_BASE_URL,
          changeOrigin: true,
          rewrite: path => path.replace('/api/', '/api/'),
        },
        '/uploads': {
          target: viteEnv.VITE_APP_API_BASE_URL,
          changeOrigin: true,
          rewrite: path => path.replace('/uploads/', '/uploads/'),
        },
      },
    },
    build: {
      reportCompressedSize: false,
      sourcemap: false,
      chunkSizeWarningLimit: 1200,
      commonjsOptions: {
        ignoreTryCatch: false,
      },
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (!id.includes('node_modules'))
              return undefined
            if (
              id.includes('/naive-ui/')
              || id.includes('/vueuc/')
              || id.includes('/vooks/')
              || id.includes('/seemly/')
              || id.includes('/css-render/')
              || id.includes('/@css-render/')
              || id.includes('/treemate/')
              || id.includes('/evtd/')
              || id.includes('/vdirs/')
              || id.includes('/async-validator/')
            )
              return 'vendor-naive'
            if (
              id.includes('/vue/')
              || id.includes('/@vue/')
              || id.includes('/vue-router/')
              || id.includes('/pinia/')
              || id.includes('/vue-i18n/')
              || id.includes('/@intlify/')
            )
              return 'vendor-vue'
            if (id.includes('/vue-draggable-plus/') || id.includes('/sortablejs/'))
              return 'vendor-draggable'
            if (id.includes('/@iconify/'))
              return 'vendor-iconify'
            return undefined
          },
        },
      },
    },
  }
})
