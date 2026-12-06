import { fileURLToPath } from 'node:url'
import { resolve, dirname } from 'node:path'
import { rmSync, cpSync, existsSync, mkdirSync } from 'node:fs'
import { build } from 'vite'
import vue from '@vitejs/plugin-vue'

const __dirname = dirname(fileURLToPath(import.meta.url))
const root = resolve(__dirname, '..')
const distDir = resolve(root, 'dist')

rmSync(distDir, { recursive: true, force: true })
mkdirSync(distDir, { recursive: true })

// 1. 构建 Popup Vue 3 页面
await build({
  root,
  base: './',
  plugins: [vue()],
  resolve: {
    alias: { '@': resolve(root, 'src') },
  },
  build: {
    outDir: distDir,
    emptyOutDir: false,
    rollupOptions: {
      input: {
        popup: resolve(root, 'popup.html'),
      },
    },
  },
})

// 2. 构建 Background Service Worker（单一独立 ES Module）
await build({
  root,
  publicDir: false,
  resolve: {
    alias: { '@': resolve(root, 'src') },
  },
  build: {
    outDir: distDir,
    emptyOutDir: false,
    lib: {
      entry: resolve(root, 'src/background/index.ts'),
      formats: ['es'],
      fileName: () => 'background.js',
    },
    rollupOptions: {
      output: {
        inlineDynamicImports: true,
      },
    },
  },
})

// 3. 构建 Content Script（单一独立经典 IIFE，绝不产生外部 import chunk）
await build({
  root,
  publicDir: false,
  resolve: {
    alias: { '@': resolve(root, 'src') },
  },
  build: {
    outDir: distDir,
    emptyOutDir: false,
    lib: {
      entry: resolve(root, 'src/content/bridge.content.ts'),
      name: 'AnGePanelBridgeContent',
      formats: ['iife'],
      fileName: () => 'bridge.content.js',
    },
    rollupOptions: {
      output: {
        inlineDynamicImports: true,
      },
    },
  },
})

// 确保 public 清单与图标完整拷贝
const publicDir = resolve(root, 'public')
if (existsSync(publicDir)) {
  cpSync(publicDir, distDir, { recursive: true })
}

console.log('[AnGe-Panel Extension] Build complete:', distDir)
