package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

const (
	MaxFileSize25MB = 25 * 1024 * 1024 // 25 Мегабайт

	CategoryScans      = "scans"
	CategoryDocuments  = "documents"
	CategoryFacsimiles = "private/facsimiles" // Защищенная категория 152-ФЗ
)

var (
	ErrFileTooLarge        = errors.New("storage: file exceeds maximum allowed size of 25MB")
	ErrUnsupportedFileType = errors.New("storage: unsupported file type; only JPEG, PNG and PDF are allowed")
	ErrPathTraversal       = errors.New("storage: path traversal detected")
	ErrFileNotFound        = errors.New("storage: file not found")
	ErrPrivateAccessDenied = errors.New("storage: access to private facsimile files is strictly forbidden via public API")
)

// StoredFileInfo метаданные сохраненного файла
type StoredFileInfo struct {
	ID           string `json:"id"`
	Category     string `json:"category"`
	RelativePath string `json:"relative_path"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	IsPrivate    bool   `json:"is_private"`
}

// StorageProvider интерфейс файлового хранилища (Local / S3)
type StorageProvider interface {
	Save(ctx context.Context, category, originalName string, r io.Reader) (*StoredFileInfo, error)
	Open(ctx context.Context, relativePath string) (io.ReadCloser, error)
	Delete(ctx context.Context, relativePath string) error
	GetAbsolutePath(relativePath string) (string, error)
}

// LocalStorage локальный адаптер хранилища для Windows / 1-Click Portable Bundle
type LocalStorage struct {
	baseDir string
}

// NewLocalStorage инициализирует локальное хранилище в указанной базовой директории
func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	cleanBase, err := filepath.Abs(filepath.Clean(baseDir))
	if err != nil {
		return nil, fmt.Errorf("storage: failed to resolve base dir: %w", err)
	}

	// Создаем базовые поддиректории
	subdirs := []string{
		filepath.Join(cleanBase, CategoryScans),
		filepath.Join(cleanBase, CategoryDocuments),
		filepath.Join(cleanBase, CategoryFacsimiles),
	}

	for _, dir := range subdirs {
		if err := os.MkdirAll(dir, 0750); err != nil {
			return nil, fmt.Errorf("storage: failed to create directory %s: %w", dir, err)
		}
	}

	return &LocalStorage{baseDir: cleanBase}, nil
}

// Save сохраняет файл с валидацией размера, Magic Bytes и защитой от Path Traversal
func (l *LocalStorage) Save(ctx context.Context, category, originalName string, r io.Reader) (*StoredFileInfo, error) {
	// 1. Ограничение чтения 25 МБ + 1 байт для детекции превышения
	limitedReader := io.LimitReader(r, MaxFileSize25MB+1)

	// 2. Читаем первые 512 байт для валидации Magic Bytes
	headerBuf := make([]byte, 512)
	n, err := io.ReadFull(limitedReader, headerBuf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, fmt.Errorf("storage: failed to read file header: %w", err)
	}
	headerBuf = headerBuf[:n]

	// Валидация MIME по magic bytes
	detectedMime, ext, err := validateMagicBytes(headerBuf)
	if err != nil {
		return nil, err
	}

	// 3. Формируем безопасное имя и путь на диске
	fileID := uuid.New().String()
	safeFilename := fmt.Sprintf("%s%s", fileID, ext)

	// Санитизируем категорию
	safeCategory := filepath.Clean(category)
	if strings.Contains(safeCategory, "..") {
		return nil, ErrPathTraversal
	}

	targetDir := filepath.Join(l.baseDir, safeCategory)
	if !strings.HasPrefix(targetDir, l.baseDir) {
		return nil, ErrPathTraversal
	}

	if err := os.MkdirAll(targetDir, 0750); err != nil {
		return nil, fmt.Errorf("storage: failed to create target directory: %w", err)
	}

	targetPath := filepath.Join(targetDir, safeFilename)

	// 4. Записываем файл на диск
	dst, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0640)
	if err != nil {
		return nil, fmt.Errorf("storage: failed to create destination file: %w", err)
	}
	defer dst.Close()

	// Сначала пишем уже считанный заголовок
	writtenHeader, err := dst.Write(headerBuf)
	if err != nil {
		_ = os.Remove(targetPath)
		return nil, fmt.Errorf("storage: failed to write header: %w", err)
	}

	// Затем дописываем остаток
	writtenRest, err := io.Copy(dst, limitedReader)
	if err != nil {
		_ = os.Remove(targetPath)
		return nil, fmt.Errorf("storage: failed to stream file: %w", err)
	}

	totalSize := int64(writtenHeader) + writtenRest
	if totalSize > MaxFileSize25MB {
		_ = os.Remove(targetPath)
		return nil, ErrFileTooLarge
	}

	relPath, err := filepath.Rel(l.baseDir, targetPath)
	if err != nil {
		return nil, fmt.Errorf("storage: failed to resolve relative path: %w", err)
	}

	// Нормализуем слеши под Unix-формат для кроссплатформенности
	relPath = filepath.ToSlash(relPath)
	isPrivate := strings.HasPrefix(safeCategory, "private")

	return &StoredFileInfo{
		ID:           fileID,
		Category:     safeCategory,
		RelativePath: relPath,
		OriginalName: originalName,
		MimeType:     detectedMime,
		SizeBytes:    totalSize,
		IsPrivate:    isPrivate,
	}, nil
}

// Open открывает файл для чтения с проверкой Path Traversal
func (l *LocalStorage) Open(ctx context.Context, relativePath string) (io.ReadCloser, error) {
	absPath, err := l.GetAbsolutePath(relativePath)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}

	return file, nil
}

// Delete безопасно удаляет файл
func (l *LocalStorage) Delete(ctx context.Context, relativePath string) error {
	absPath, err := l.GetAbsolutePath(relativePath)
	if err != nil {
		return err
	}

	err = os.Remove(absPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("storage: failed to delete file: %w", err)
	}
	return nil
}

// GetAbsolutePath вычисляет абсолютный путь с жесткой защитой от Path Traversal
func (l *LocalStorage) GetAbsolutePath(relativePath string) (string, error) {
	cleanRel := filepath.Clean(filepath.FromSlash(relativePath))
	if strings.Contains(cleanRel, "..") {
		return "", ErrPathTraversal
	}

	absPath := filepath.Join(l.baseDir, cleanRel)
	if !strings.HasPrefix(absPath, l.baseDir) {
		return "", ErrPathTraversal
	}

	return absPath, nil
}

// validateMagicBytes проверяет сигнатуры JPEG, PNG, PDF
func validateMagicBytes(buf []byte) (mimeType string, ext string, err error) {
	if len(buf) < 4 {
		return "", "", ErrUnsupportedFileType
	}

	// JPEG: FF D8 FF
	if len(buf) >= 3 && buf[0] == 0xFF && buf[1] == 0xD8 && buf[2] == 0xFF {
		return "image/jpeg", ".jpg", nil
	}

	// PNG: 89 50 4E 47 0D 0A 1A 0A
	if len(buf) >= 8 && bytes.Equal(buf[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "image/png", ".png", nil
	}

	// PDF: %PDF-
	if len(buf) >= 5 && bytes.Equal(buf[:5], []byte("%PDF-")) {
		return "application/pdf", ".pdf", nil
	}

	// Проверка через детектор стандартной библиотеки Go
	sniffed := http.DetectContentType(buf)
	if sniffed == "image/jpeg" {
		return "image/jpeg", ".jpg", nil
	}
	if sniffed == "image/png" {
		return "image/png", ".png", nil
	}
	if sniffed == "application/pdf" {
		return "application/pdf", ".pdf", nil
	}

	return "", "", ErrUnsupportedFileType
}
