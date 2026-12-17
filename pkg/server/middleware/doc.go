// Package middleware provides small HTTP middleware components used by the
// optional server package: CORS, request logging, FIFO response caching and a
// concurrency limiter with a bounded wait.
//
// Middleware composes with CreateStack; each component also has a Wrap method
// for direct use. The cache only stores HTTP 200 responses and is safe for
// concurrent requests.
package middleware
