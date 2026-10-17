package web

import (
	"net/http"
)

// newImagesHandler serves regular files under dir, mounted at /images/ by
// newMux. It is a plain http.FileServer with one deliberate tweak:
// http.FileServer lists a directory's contents when a request maps to one,
// so bare /images/ (or /images/subdir) requests get a 404 instead of a
// listing. http.Dir.Open rejects any path containing "..", so requests
// cannot escape dir. A missing or empty dir is not a startup error — a site
// with no images yet just 404s image requests.
func newImagesHandler(dir string) http.Handler {
	fs := http.Dir(dir)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The /images/ prefix has already been stripped by the mux.
		f, err := fs.Open(r.URL.Path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()

		stat, err := f.Stat()
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if stat.IsDir() {
			http.NotFound(w, r)
			return
		}

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	})
}
