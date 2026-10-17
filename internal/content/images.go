package content

import "path/filepath"

// ImagesDir returns the directory under contentDir where post image files
// live. Posts reference these in Markdown via absolute URLs —
// `![alt](/images/name.png)` — because relative paths resolve against the
// article URL /blog/{slug} and would not work. The web layer serves this
// directory at /images/.... Images are content, not static assets: they are
// seeded on the first install, never clobbered by later install.sh runs, and
// synced by update.sh like everything else under content/.
func ImagesDir(contentDir string) string {
	return filepath.Join(contentDir, "images")
}
