package usenet_webdav

import (
	"mime"
	"os"
	"path"
	"strings"

	usenet_pool "github.com/MunifTanjim/stremthru/internal/usenet/pool"
)

const statusDownloaded = "downloaded"

// pathError wraps an error in os.PathError so webdav's handlePropfindError
// skips the response gracefully instead of trying to write a 500 status
// after headers have already been sent.
func pathError(op, path string, err error) error {
	return &os.PathError{Op: op, Path: path, Err: err}
}

func splitPath(name string) []string {
	name = strings.Trim(name, "/")
	if name == "" {
		return nil
	}
	return strings.Split(name, "/")
}

// stripNZBExtension removes .nzb extension (case-insensitive) from name
func stripNZBExtension(name string) string {
	if len(name) > 4 && strings.EqualFold(name[len(name)-4:], ".nzb") {
		return name[:len(name)-4]
	}
	return name
}

// knownContentType is the content type that the file name tells: the system
// MIME table first, then the video types that usenet streams are served with.
// It is empty when the name tells nothing.
func knownContentType(name string) string {
	if ctype := mime.TypeByExtension(path.Ext(name)); ctype != "" {
		return ctype
	}
	if ctype := usenet_pool.GetContentType(name); ctype != "application/octet-stream" {
		return ctype
	}
	return ""
}
