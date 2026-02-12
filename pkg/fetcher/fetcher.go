package fetcher

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

func UrlToPath(dir string, u *url.URL) string {
	path := u.Path
	if path == "" || strings.HasSuffix(path, "/") {
		path = filepath.Join(path, "index.html")
	}
	return filepath.Join(dir, u.Host, path)
}

func SaveFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
