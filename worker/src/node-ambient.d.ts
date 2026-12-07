interface ImportMeta {
  readonly url: string
}

declare const Buffer: {
  from(input: string | Uint8Array): Uint8Array
}

declare module 'node:crypto' {
  interface Hash {
    update(data: string): Hash
    digest(encoding: 'hex'): string
  }
  export function createHash(algorithm: string): Hash
  export function timingSafeEqual(a: Uint8Array, b: Uint8Array): boolean
}

declare module 'node:fs' {
  export function readFileSync(path: URL | string, encoding: 'utf8'): string
}
