package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"net/http"
	"sync"
)

const defaultCacheSize = 1000

// cachedResponse holds a serialized successful response for cache hits.
type cachedResponse struct {
	header     http.Header
	statusCode int
	body       []byte
}

// responseRecorder captures handler output without importing net/http/httptest
// into production code.
type responseRecorder struct {
	header      http.Header
	body        bytes.Buffer
	statusCode  int
	wroteHeader bool
}

func newResponseRecorder() *responseRecorder {
	return &responseRecorder{header: make(http.Header), statusCode: http.StatusOK}
}

func (r *responseRecorder) Header() http.Header { return r.header }

func (r *responseRecorder) WriteHeader(statusCode int) {
	if r.wroteHeader {
		return
	}
	r.statusCode = statusCode
	r.wroteHeader = true
}

func (r *responseRecorder) Write(p []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	return r.body.Write(p)
}

// Cache caches successful (HTTP 200) responses for idempotent handlers.
// Entries are evicted in FIFO order when the size limit is reached.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]*cachedResponse
	order   []string
	maxSize int
	maxBody int64
}

// NewCache creates a cache holding at most maxSize entries. Non-positive
// sizes use a default of 1000.
func NewCache(maxSize int) *Cache {
	if maxSize <= 0 {
		maxSize = defaultCacheSize
	}
	return &Cache{
		entries: make(map[string]*cachedResponse),
		maxSize: maxSize,
		maxBody: 1 << 20, // 1 MB
	}
}

// Wrap returns an http.Handler that caches responses for identical requests.
// Hits are indicated with an X-Cache: hit header.
func (c *Cache) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, c.maxBody))
		r.Body.Close()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Restore the body for downstream handlers.
		r.Body = io.NopCloser(bytes.NewReader(body))
		key := cacheKey(r.URL.Path, body)

		c.mu.RLock()
		entry, ok := c.entries[key]
		c.mu.RUnlock()
		if ok {
			copyHeaders(w.Header(), entry.header)
			w.Header().Set("X-Cache", "hit")
			w.WriteHeader(entry.statusCode)
			w.Write(entry.body)
			return
		}

		rec := newResponseRecorder()
		next.ServeHTTP(rec, r)

		copyHeaders(w.Header(), rec.header)
		w.Header().Set("X-Cache", "miss")
		w.WriteHeader(rec.statusCode)
		w.Write(rec.body.Bytes())

		if rec.statusCode == http.StatusOK {
			c.set(key, &cachedResponse{
				header:     cloneHeaders(rec.header),
				statusCode: rec.statusCode,
				body:       bytes.Clone(rec.body.Bytes()),
			})
		}
	})
}

func (c *Cache) set(key string, entry *cachedResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.entries[key]; ok {
		return
	}
	if len(c.entries) >= c.maxSize {
		oldest := c.order[0]
		delete(c.entries, oldest)
		c.order = c.order[1:]
	}
	c.entries[key] = entry
	c.order = append(c.order, key)
}

func cacheKey(path string, body []byte) string {
	h := sha256.Sum256(body)
	return path + ":" + hex.EncodeToString(h[:])
}

func copyHeaders(dst, src http.Header) {
	maps.Copy(dst, src)
}

func cloneHeaders(src http.Header) http.Header {
	dst := make(http.Header, len(src))
	for k, v := range src {
		dst[k] = append([]string(nil), v...)
	}
	return dst
}
