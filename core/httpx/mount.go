package httpx

import "net/http"

// Mount serves h at prefix and everything under it, with prefix stripped, so
// h registers its routes without it: "GET /{id}" serves prefix+"/{id}". The
// bare prefix reaches h as "/", so register it as "GET /{$}".
//
// Both prefix and prefix+"/" are registered, so neither one is redirected.
// Plain http.StripPrefix would hand h an empty path for the bare prefix, and
// ServeMux redirects an empty path to "/", dropping the prefix.
func Mount(mux *http.ServeMux, prefix string, h http.Handler) {
	stripped := http.StripPrefix(prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// StripPrefix already copied r.URL, so changing it here is safe.
		if r.URL.Path == "" {
			r.URL.Path = "/"
			r.URL.RawPath = ""
		}
		h.ServeHTTP(w, r)
	}))
	mux.Handle(prefix, stripped)
	mux.Handle(prefix+"/", stripped)
}
