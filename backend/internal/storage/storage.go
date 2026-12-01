package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var keyRe = regexp.MustCompile(`^(original|processed|cache|exports|tmp)/[A-Za-z0-9._/-]+$`)

// Local is a filesystem storage driver rooted at a controlled directory.
type Local struct {
	Root string
}

func NewLocal(root string) (*Local, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &Local{Root: abs}, nil
}

// GuardKey validates a storage key and resolves it to an absolute path that
// must remain under Root. Keys never derive from user filenames.
func (l *Local) GuardKey(key string) (string, error) {
	if strings.Contains(key, "..") || strings.ContainsAny(key, "\\\x00") || strings.HasPrefix(key, "/") {
		return "", fmt.Errorf("invalid storage key: %q", key)
	}
	if !keyRe.MatchString(key) {
		return "", fmt.Errorf("invalid storage key: %q", key)
	}
	full := filepath.Join(l.Root, key)
	rel, err := filepath.Rel(l.Root, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("storage key escapes root: %q", key)
	}
	return full, nil
}

// Put writes data atomically (temp file + rename) with an optional size limit.
func (l *Local) Put(key string, data []byte, maxBytes int64) error {
	if maxBytes > 0 && int64(len(data)) > maxBytes {
		return fmt.Errorf("data exceeds limit %d bytes", maxBytes)
	}
	full, err := l.GuardKey(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), "."+filepath.Base(full)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, full)
}

func (l *Local) Get(key string) ([]byte, error) {
	full, err := l.GuardKey(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

func (l *Local) Open(key string) (*os.File, error) {
	full, err := l.GuardKey(key)
	if err != nil {
		return nil, err
	}
	return os.Open(full)
}

func (l *Local) Exists(key string) bool {
	full, err := l.GuardKey(key)
	if err != nil {
		return false
	}
	_, err = os.Stat(full)
	return err == nil
}

func (l *Local) Delete(key string) error {
	full, err := l.GuardKey(key)
	if err != nil {
		return err
	}
	return os.Remove(full)
}

// Key generators. All use uuid or content hash, never user filenames.

func OriginalKey(ext string) string {
	id := uuid.NewString()
	return fmt.Sprintf("original/%s/%s%s", id[:2], id, ext)
}

func ProcessedKey(hash string) string {
	return fmt.Sprintf("processed/%s/%s.svg", hash[:2], hash)
}

func TmpKey(name string) string {
	return fmt.Sprintf("tmp/%s/%s", uuid.NewString(), name)
}

func ExportKey(prefix, version, filename string) string {
	return fmt.Sprintf("exports/%s/%s/%s", prefix, version, filename)
}

func CacheCollectionKey(prefix string) string {
	return fmt.Sprintf("cache/iconify/json/%s.json", prefix)
}

func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}