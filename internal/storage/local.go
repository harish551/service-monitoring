package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

type LocalStorage struct {
	Root string
}

func NewLocalStorage(root string) *LocalStorage {
	return &LocalStorage{Root: root}
}

func (s *LocalStorage) EnsureLayout() error {
	for _, dir := range []string{"originals", "thumbnails", "metadata"} {
		if err := os.MkdirAll(filepath.Join(s.Root, dir), 0o755); err != nil {
			return err
		}
	}
	return nil
}

func (s *LocalStorage) SaveOriginal(fileID string, file *multipart.FileHeader) (string, error) {
	path := filepath.Join(s.Root, "originals", fmt.Sprintf("%s-%s", fileID, filepath.Base(file.Filename)))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, nil
}

func (s *LocalStorage) ThumbnailPath(fileID, size string) string {
	path := filepath.Join(s.Root, "thumbnails", fileID, size+".jpg")
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	return path
}

func (s *LocalStorage) ExtractMetadata(path string) (width, height int, checksum string, metadata map[string]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, "", nil, err
	}
	defer f.Close()

	h := sha256.New()
	tee := io.TeeReader(f, h)
	cfg, format, err := image.DecodeConfig(tee)
	if err != nil {
		return 0, 0, "", nil, err
	}

	if _, err := io.Copy(io.Discard, f); err != nil {
		return 0, 0, "", nil, err
	}

	return cfg.Width, cfg.Height, hex.EncodeToString(h.Sum(nil)), map[string]string{
		"format": format,
	}, nil
}

func (s *LocalStorage) GenerateThumbnail(sourcePath, outPath string, maxWidth int) error {
	in, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer in.Close()

	src, _, err := image.Decode(in)
	if err != nil {
		return err
	}
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= maxWidth {
		maxWidth = width
	}
	newHeight := int(float64(height) * (float64(maxWidth) / float64(width)))
	if newHeight <= 0 {
		newHeight = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, maxWidth, newHeight))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Over, nil)

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return jpeg.Encode(out, dst, &jpeg.Options{Quality: 85})
}
