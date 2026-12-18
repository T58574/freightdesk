package storage_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"

	"doclogista/backend/internal/storage"
)

func setupTestStorage(t *testing.T) (*storage.LocalStorage, func()) {
	tmpDir, err := os.MkdirTemp("", "doclogista_test_storage_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	store, err := storage.NewLocalStorage(tmpDir)
	if err != nil {
		t.Fatalf("Failed to init storage: %v", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}

	return store, cleanup
}

func TestStorage_SaveValidFiles(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	ctx := context.Background()

	// 1. Valid JPEG
	jpegData := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x01}, 100)...)
	info, err := store.Save(ctx, storage.CategoryScans, "passport.jpg", bytes.NewReader(jpegData))
	if err != nil {
		t.Fatalf("Save JPEG failed: %v", err)
	}
	if info.MimeType != "image/jpeg" {
		t.Errorf("Expected image/jpeg, got %s", info.MimeType)
	}

	// 2. Valid PNG
	pngData := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0x02}, 100)...)
	infoPNG, err := store.Save(ctx, storage.CategoryScans, "sts.png", bytes.NewReader(pngData))
	if err != nil {
		t.Fatalf("Save PNG failed: %v", err)
	}
	if infoPNG.MimeType != "image/png" {
		t.Errorf("Expected image/png, got %s", infoPNG.MimeType)
	}

	// 3. Valid PDF
	pdfData := append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte{0x20}, 200)...)
	infoPDF, err := store.Save(ctx, storage.CategoryDocuments, "contract.pdf", bytes.NewReader(pdfData))
	if err != nil {
		t.Fatalf("Save PDF failed: %v", err)
	}
	if infoPDF.MimeType != "application/pdf" {
		t.Errorf("Expected application/pdf, got %s", infoPDF.MimeType)
	}

	// 4. Verify Open
	rc, err := store.Open(ctx, info.RelativePath)
	if err != nil {
		t.Fatalf("Open saved file failed: %v", err)
	}
	defer rc.Close()
	content, _ := io.ReadAll(rc)
	if !bytes.Equal(content, jpegData) {
		t.Fatalf("Read content mismatch")
	}
}

func TestStorage_RejectUnsupportedType(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Malicious/executable script pretending to be a JPG
	fakeData := []byte("#!/bin/bash\nrm -rf /")
	_, err := store.Save(context.Background(), storage.CategoryScans, "exploit.sh", bytes.NewReader(fakeData))
	if err == nil {
		t.Fatal("Expected error for non-image/pdf file, got nil")
	}
	if err != storage.ErrUnsupportedFileType {
		t.Errorf("Expected ErrUnsupportedFileType, got %v", err)
	}
}

func TestStorage_PathTraversalProtection(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	jpegData := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x01}, 50)...)

	// Attempt path traversal via category
	_, err := store.Save(context.Background(), "../../evil", "hack.jpg", bytes.NewReader(jpegData))
	if err == nil {
		t.Fatal("Expected path traversal error, got nil")
	}
	if err != storage.ErrPathTraversal {
		t.Errorf("Expected ErrPathTraversal, got %v", err)
	}

	// Attempt path traversal via Open
	_, err = store.Open(context.Background(), "../../windows/system32/cmd.exe")
	if err == nil {
		t.Fatal("Expected path traversal error on Open, got nil")
	}
	if err != storage.ErrPathTraversal {
		t.Errorf("Expected ErrPathTraversal, got %v", err)
	}
}

func TestStorage_FileSizeLimit(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Generate stream > 25MB (25MB + 100KB)
	hugeSize := int64(25*1024*1024 + 100*1024)
	header := []byte("%PDF-1.4\n")
	hugeReader := io.MultiReader(bytes.NewReader(header), io.LimitReader(&zeroReader{}, hugeSize-int64(len(header))))

	_, err := store.Save(context.Background(), storage.CategoryDocuments, "huge.pdf", hugeReader)
	if err == nil {
		t.Fatal("Expected file too large error, got nil")
	}
	if err != storage.ErrFileTooLarge {
		t.Errorf("Expected ErrFileTooLarge, got %v", err)
	}
}

type zeroReader struct{}

func (z *zeroReader) Read(p []byte) (n int, err error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}
