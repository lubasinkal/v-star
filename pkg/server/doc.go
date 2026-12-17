// Package server exposes v-star calculations as JSON over HTTP.
//
// The package is optional: calculation packages never import it. For embedding,
// use New with functional options and pass Handler to your own http.Server:
//
//	srv := server.New(":8080", server.WithCacheSize(500))
//	http.ListenAndServe(":8080", srv.Handler())
//
// Use WithRoute, WithMiddleware and WithLogger to host your own endpoints and
// cross-cutting behaviour around the built-in routes.
//
// For a standalone process, StartWithGracefulShutdown handles SIGINT/SIGTERM.
// Endpoints: GET /health and POST /value, /simulate, /annuity, /reserve,
// /profit, /valuation. All request and response bodies are JSON.
package server
