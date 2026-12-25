//go:build !release

package web

import "net/http"

// Vite serves the development UI without a prebuilt web/build directory.
func Register(_ *http.ServeMux) {}
