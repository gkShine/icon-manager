package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGuardKeyRejectsTraversal(t *testing.T) {
	l, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bad := []string{
		"../etc/passwd",
		"original/../../etc/passwd",
		"/etc/passwd",
		"original/..\\..\\x",
		"secret/file.txt",
		"original/file\x00.txt",
		"",
	}
	for _, k := range bad {
		if _, err := l.GuardKey(k); err == nil {
			t.Errorf("expected rejection for key %q", k)
		}
	}
	good := []string{"original/ab/uuid.svg", "processed/ab/hash.svg", "cache/iconify/json/lucide.json", "exports/gokuai/1.0.0/gokuai.json", "tmp/uuid/x.json"}
	for _, k := range good {
		full, err := l.GuardKey(k)
		if err != nil {
			t.Errorf("expected acceptance for key %q: %v", k, err)
			continue
		}
		if !filepath.IsAbs(full) {
			t.Errorf("expected absolute path for %q", k)
		}
	}
}

func TestPutGetAtomic(t *testing.T) {
	root := t.TempDir()
	l, err := NewLocal(root)
	if err != nil {
		t.Fatal(err)
	}
	key := "original/ab/test.svg"
	data := []byte("<svg></svg>")
	if err := l.Put(key, data, 0); err != nil {
		t.Fatal(err)
	}
	got, err := l.Get(key)
	if err != nil || string(got) != string(data) {
		t.Fatalf("get mismatch: %v %q", err, got)
	}
	if !l.Exists(key) {
		t.Error("expected exists")
	}
	// size limit enforced
	if err := l.Put(key, data, 2); err == nil {
		t.Error("expected size limit rejection")
	}
	// no leftover temp files
	entries, _ := os.ReadDir(filepath.Join(root, "original", "ab"))
	for _, e := range entries {
		if e.Name() != "test.svg" {
			t.Errorf("unexpected leftover file %q", e.Name())
		}
	}
	if err := l.Delete(key); err != nil {
		t.Fatal(err)
	}
	if l.Exists(key) {
		t.Error("expected deleted")
	}
}

func TestKeyGeneratorsNeverUseUserFilename(t *testing.T) {
	k := OriginalKey(".svg")
	if _, err := (&Local{Root: "/tmp"}).GuardKey(k); err != nil {
		t.Errorf("generated key invalid: %v", err)
	}
	if SHA256Hex([]byte("abc")) != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Error("sha256 mismatch")
	}
}