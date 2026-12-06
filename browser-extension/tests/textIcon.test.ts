import { describe, expect, it } from 'vitest'
import { buildTextIconInfo, extractTextIconGlyph, pickStableIconBgColor } from '@/shared/textIcon'

describe('textIcon fallback generator', () => {
  it('extracts concise Chinese & English glyphs cleanly', () => {
    expect(extractTextIconGlyph('开发文档中心', 'https://docs.example.com')).toBe('开发')
    expect(extractTextIconGlyph('【置顶】路由器管理', 'http://192.168.1.1')).toBe('置顶')
    expect(extractTextIconGlyph('GitHub — vercel/next.js', 'https://github.com')).toBe('GI')
    expect(extractTextIconGlyph('', 'https://docs.cloudflare.com')).toBe('CL')
  })

  it('produces stable background color per domain and valid ItemIconInfo shape', () => {
    const c1 = pickStableIconBgColor('https://github.com/a')
    const c2 = pickStableIconBgColor('https://github.com/b')
    expect(c1).toBe(c2)

    const info = buildTextIconInfo('GitHub', 'https://github.com')
    expect(info.itemType).toBe(1)
    expect(info.src).toBe('')
    expect(info.text).toBe('GI')
    expect(info.backgroundColor).toMatch(/^#[0-9A-F]{6}$/i)
  })
})
