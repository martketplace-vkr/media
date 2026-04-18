package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	repository "github.com/martketplace-vkr/media/internal/repository/pg/media"
)

const defaultDirectory = "uploads"

var safePathPart = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

type Storage interface {
	UploadFile(ctx context.Context, key *string, reader io.Reader) error
	PublicURL(key string) string
}

type Repository interface {
	Insert(ctx context.Context, file repository.File) (repository.File, error)
}

type Service struct {
	storage    Storage
	repository Repository
}

type UploadRequest struct {
	Filename    string
	ContentType string
	Content     []byte
	Directory   string
}

type UploadResponse struct {
	FileURL     string
	Key         string
	Filename    string
	ContentType string
	Size        int64
}

func New(storage Storage, repository Repository) *Service {
	return &Service{
		storage:    storage,
		repository: repository,
	}
}

func (s *Service) Upload(ctx context.Context, req UploadRequest) (UploadResponse, error) {
	if len(req.Content) == 0 {
		return UploadResponse{}, errors.New("file content is required")
	}

	filename := sanitizeFilename(req.Filename)
	ext := strings.ToLower(filepath.Ext(filename))
	contentType := normalizeContentType(req.ContentType, req.Content, ext)
	key, err := buildObjectKey(req.Directory, ext)
	if err != nil {
		return UploadResponse{}, err
	}

	if err := s.storage.UploadFile(ctx, &key, bytes.NewReader(req.Content)); err != nil {
		return UploadResponse{}, err
	}

	fileURL := s.storage.PublicURL(key)
	size := int64(len(req.Content))

	if s.repository != nil {
		if _, err := s.repository.Insert(ctx, repository.File{
			URL:      fileURL,
			Filename: filename,
			Ext:      strings.TrimPrefix(ext, "."),
			Size:     size,
		}); err != nil {
			return UploadResponse{}, err
		}
	}

	return UploadResponse{
		FileURL:     fileURL,
		Key:         key,
		Filename:    filename,
		ContentType: contentType,
		Size:        size,
	}, nil
}

func buildObjectKey(directory string, ext string) (string, error) {
	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	dir := sanitizeDirectory(directory)
	now := time.Now().UTC()
	return path.Join(dir, now.Format("2006"), now.Format("01"), hex.EncodeToString(random)+ext), nil
}

func sanitizeDirectory(directory string) string {
	directory = strings.Trim(strings.ToLower(directory), "/ ")
	if directory == "" {
		return defaultDirectory
	}

	parts := strings.Split(directory, "/")
	safeParts := make([]string, 0, len(parts))
	for _, part := range parts {
		part = sanitizePathPart(part)
		if part != "" && part != "." && part != ".." {
			safeParts = append(safeParts, part)
		}
	}

	if len(safeParts) == 0 {
		return defaultDirectory
	}

	return path.Join(safeParts...)
}

func sanitizeFilename(filename string) string {
	filename = strings.TrimSpace(filepath.Base(filename))
	if filename == "" || filename == "." || filename == string(filepath.Separator) {
		return "file"
	}

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	name = sanitizePathPart(name)
	if name == "" {
		name = "file"
	}

	return name + strings.ToLower(ext)
}

func sanitizePathPart(value string) string {
	value = strings.Trim(value, ". ")
	value = safePathPart.ReplaceAllString(value, "-")
	return strings.Trim(value, "-")
}

func normalizeContentType(contentType string, content []byte, ext string) string {
	contentType = strings.TrimSpace(contentType)
	if contentType != "" {
		return contentType
	}

	if ext != "" {
		if detected := mime.TypeByExtension(ext); detected != "" {
			return detected
		}
	}

	return http.DetectContentType(content)
}
