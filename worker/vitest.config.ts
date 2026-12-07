import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  root: fileURLToPath(new URL('.', import.meta.url)),
  css: {
    postcss: {
      plugins: [],
    },
  },
  plugins: [
    {
      name: 'sql-text',
      enforce: 'pre',
      resolveId(id) {
        if (id === 'node:sqlite' || id === 'sqlite')
          return { id: 'node:sqlite', external: true }
      },
      transform(code, id) {
        if (id.endsWith('.sql'))
          return { code: `export default ${JSON.stringify(code)}`, map: null }
      },
    },
  ],
  test: {
    environment: 'node',
    include: ['test/**/*.test.ts'],
    execArgv: ['--disable-warning=ExperimentalWarning'],
  },
})
