package quota

import "sync"

// Bucket 是一个简单的令牌桶，按容量限制瞬时请求速率。
type Bucket struct {
	mu      sync.Mutex
	tokens  int
	cap     int
	refill  int
}

// NewBucket 构造一个容量为 cap、每次补充 refill 个令牌的桶。
func NewBucket(cap, refill int) *Bucket {
	if cap <= 0 {
		cap = 64
	}
	if refill <= 0 {
		refill = 1
	}
	return &Bucket{tokens: cap, cap: cap, refill: refill}
}

// Take 尝试取 n 个令牌；不足则返回 false 且不扣减。
func (b *Bucket) Take(n int) bool {
	if n <= 0 {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tokens < n {
		return false
	}
	b.tokens -= n
	return true
}

// Refill 把令牌补充到不超过容量。
func (b *Bucket) Refill() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens += b.refill
	if b.tokens > b.cap {
		b.tokens = b.cap
	}
}

// Tokens 返回当前可用令牌数。
func (b *Bucket) Tokens() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}

// Cap 返回桶容量。
func (b *Bucket) Cap() int { return b.cap }

// Drain 把令牌清零并返回清掉的个数。
func (b *Bucket) Drain() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	taken := b.tokens
	b.tokens = 0
	return taken
}

// Fill 把令牌补满到容量。
func (b *Bucket) Fill() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tokens = b.cap
}
