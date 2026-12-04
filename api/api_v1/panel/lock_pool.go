package panel

import (
	"sync"
	"time"
)

const previewSVGSandboxCSP = "sandbox; default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'self'"

type refCountedMutex struct {
	mu   sync.Mutex
	refs int
}

// keyedLockPool 带引用计数的按键互斥锁池：释放且无等待者时回收 key，避免整表重建导致正在持有的锁互斥失效。
type keyedLockPool[K comparable] struct {
	mu    sync.Mutex
	locks map[K]*refCountedMutex
}

func (p *keyedLockPool[K]) Lock(key K) func() {
	p.mu.Lock()
	if p.locks == nil {
		p.locks = make(map[K]*refCountedMutex)
	}
	entry, ok := p.locks[key]
	if !ok {
		entry = &refCountedMutex{}
		p.locks[key] = entry
	}
	entry.refs++
	p.mu.Unlock()

	entry.mu.Lock()

	var once sync.Once
	return func() {
		once.Do(func() {
			entry.mu.Unlock()
			p.mu.Lock()
			entry.refs--
			if entry.refs <= 0 && p.locks[key] == entry {
				delete(p.locks, key)
			}
			p.mu.Unlock()
		})
	}
}

// pruneRateWindowMap 清理过期窗口并在仍超硬上限时淘汰最早过期的条目，防止伪造 IP 耗尽内存。
func pruneRateWindowMap(hits map[string]igoutuRateWindow, now time.Time, maxSize int) {
	if len(hits) <= maxSize {
		return
	}
	for k, v := range hits {
		if now.After(v.resetAt) {
			delete(hits, k)
		}
	}
	if len(hits) <= maxSize {
		return
	}
	// 极端情况下窗口内仍有超限活跃键：淘汰一部分最早重置的条目维持有界内存
	toDrop := len(hits) - maxSize/2
	for k := range hits {
		delete(hits, k)
		toDrop--
		if toDrop <= 0 {
			break
		}
	}
}
