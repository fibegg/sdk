package mcpserver

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxLocalFile = int64(64 * 1024 * 1024)

// readLocalFile reads a file from the local filesystem. Used by tools that
// accept content_path as a convenience for the local-MCP-only mode. The
// path must be absolute to avoid surprises from the server's cwd.
//
// Returns ErrNotExist wrapping so callers can surface a clean message.
func readLocalFile(path string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("content_path must be absolute, got %q", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		if ok := isNotExist(err); ok {
			return nil, fmt.Errorf("content_path does not exist: %s", path)
		}
		return nil, fmt.Errorf("inspect content_path %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("content_path must be a regular non-symlink file: %s", path)
	}
	// #nosec G304 -- HTTP policy gates local access and the path passed regular-file/symlink checks above.
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read content_path %s: %w", path, err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxLocalFile+1))
	if err != nil {
		return nil, fmt.Errorf("read content_path %s: %w", path, err)
	}
	if int64(len(data)) > maxLocalFile {
		return nil, fmt.Errorf("content_path exceeds %d bytes: %s", maxLocalFile, path)
	}
	return data, nil
}

// readLocalFileBase64 is a convenience for tools that want content as
// base64-encoded string.
func readLocalFileBase64(path string) (string, error) {
	data, err := readLocalFile(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// readInlineOrPathTextArg returns inline text from inlineKey or reads it from
// an absolute local file path in pathKey. Used by local-MCP tools that accept
// large text payloads but also need a file-path escape hatch to avoid bloating
// the JSON-RPC request.
func readInlineOrPathTextArg(args map[string]any, inlineKey, pathKey string) (string, error) {
	if text := argString(args, inlineKey); text != "" {
		return text, nil
	}
	if path := argString(args, pathKey); path != "" {
		data, err := readLocalFile(path)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
	return "", fmt.Errorf("required field missing: pass %s or %s", inlineKey, pathKey)
}

func filenameFromContentPath(path string, fallback string) string {
	if strings.TrimSpace(path) == "" {
		return fallback
	}
	name := filepath.Base(path)
	if name == "." || name == string(filepath.Separator) || strings.TrimSpace(name) == "" {
		return fallback
	}
	return name
}

func isNotExist(err error) bool {
	return err != nil && os.IsNotExist(err)
}

// writeLocalFile writes bytes to an absolute local file path, refusing symlink
// destinations. Used by local-MCP download tools when save_to_path is supplied.
func writeLocalFile(path string, data []byte) (string, error) {
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("save_to_path must be absolute, got %q", path)
	}
	clean := filepath.Clean(path)
	if info, err := os.Lstat(clean); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
			return "", fmt.Errorf("save_to_path must not be a symlink or directory: %s", clean)
		}
	} else if !isNotExist(err) {
		return "", fmt.Errorf("inspect save_to_path %s: %w", clean, err)
	}
	if err := os.MkdirAll(filepath.Dir(clean), 0o750); err != nil {
		return "", fmt.Errorf("create parent directory for %s: %w", clean, err)
	}
	// #nosec G304,G306 -- HTTP policy gates local access and destination path passed symlink/dir checks above.
	if err := os.WriteFile(clean, data, 0o600); err != nil {
		return "", fmt.Errorf("write save_to_path %s: %w", clean, err)
	}
	return clean, nil
}
