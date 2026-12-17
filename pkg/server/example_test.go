package server_test

import (
	"fmt"
	"net/http/httptest"

	"github.com/lubasinkal/v-star/pkg/server"
)

func ExampleServer_Handler() {
	// Handler is an ordinary http.Handler, so it can be embedded anywhere.
	srv := server.New(":0", server.WithCacheSize(100))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))
	fmt.Println(rec.Code, rec.Body.String())
	// Output: 200 {"status":"ok"}
}
