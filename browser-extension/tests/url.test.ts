import { describe, expect, it } from 'vitest'
import {
  extractDomainParts,
  extractItemDomainKey,
  extractPrimaryDomainLabel,
  extractTitlePrefix,
  formatUrlToRoot,
  isSupportedPageUrl,
  normalizeUrlForExactMatch,
} from '@/shared/url'

describe('url utilities (AnGe-Panel parity)', () => {
  it('simplifies website URLs to root origin while preserving non-default port', () => {
    expect(formatUrlToRoot('https://github.com/vercel/next.js/issues/1420?tab=1#top')).toBe('https://github.com')
    expect(formatUrlToRoot('http://192.168.1.10:3005/panel/settings')).toBe('http://192.168.1.10:3005')
    expect(formatUrlToRoot('https://example.com:443/path')).toBe('https://example.com')
    expect(formatUrlToRoot('chrome://extensions')).toBe('')
  })

  it('checks supported http/https URLs strictly', () => {
    expect(isSupportedPageUrl('https://github.com')).toBe(true)
    expect(isSupportedPageUrl('http://localhost:3005')).toBe(true)
    expect(isSupportedPageUrl('chrome://settings')).toBe(false)
    expect(isSupportedPageUrl('edge://favorites')).toBe(false)
    expect(isSupportedPageUrl('javascript:alert(1)')).toBe(false)
    expect(isSupportedPageUrl('about:blank')).toBe(false)
  })

  it('extracts subdomain prefix & primary domain matching main AnGe-Panel behavior', () => {
    expect(extractDomainParts('https://docs.github.com/zh')).toEqual({ prefix: 'docs', domain: 'github' })
    expect(extractDomainParts('https://www.baidu.com/s?wd=1')).toEqual({ prefix: '', domain: 'baidu' })
    expect(extractDomainParts('https://news.bbc.co.uk/world')).toEqual({ prefix: 'news', domain: 'bbc' })

    expect(extractTitlePrefix('https://docs.github.com/zh')).toBe('Docs')
    expect(extractTitlePrefix('https://www.github.com/vercel')).toBe('Github')
    expect(extractTitlePrefix('http://192.168.1.10:3005')).toBe('192.168.1.10')

    expect(extractPrimaryDomainLabel('https://docs.github.com/zh')).toBe('Github.com')
    expect(extractPrimaryDomainLabel('https://news.bbc.co.uk/world')).toBe('Bbc.co.uk')
    expect(extractPrimaryDomainLabel('http://192.168.1.10:3005/home')).toBe('192.168.1.10:3005')
  })

  it('computes domain dedup key identical to Go backend extractItemDomainKey', () => {
    expect(extractItemDomainKey('https://www.google.com/search?q=1')).toBe('www.google.com')
    expect(extractItemDomainKey('http://WWW.GOOGLE.COM:80/foo')).toBe('www.google.com')
    expect(extractItemDomainKey('https://mail.google.com:443/mail')).toBe('mail.google.com')
    expect(extractItemDomainKey('http://192.168.3.21:3005/a')).toBe('192.168.3.21:3005')
    expect(extractItemDomainKey('http://192.168.3.21:8080/b')).toBe('192.168.3.21:8080')
  })

  it('normalizes exact URL match without trailing root slash sensitivity', () => {
    expect(normalizeUrlForExactMatch('https://GitHub.com/')).toBe('https://github.com')
    expect(normalizeUrlForExactMatch('https://github.com')).toBe('https://github.com')
    expect(normalizeUrlForExactMatch('https://github.com/a/b')).toBe('https://github.com/a/b')
  })
})
