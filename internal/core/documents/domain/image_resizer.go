package domain

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
)

type ImageResizer interface {
	ProcessImage(srcPath string, variantsDir string, docID string) ([]DocumentVariant, int, int, error)
}

type DefaultImageResizer struct{}

func NewDefaultImageResizer() *DefaultImageResizer {
	return &DefaultImageResizer{}
}

func (r *DefaultImageResizer) ProcessImage(srcPath string, variantsDir string, docID string) ([]DocumentVariant, int, int, error) {
	img, err := imaging.Open(srcPath, imaging.AutoOrientation(true))
	if err != nil {
		return nil, 0, 0, fmt.Errorf("open image for processing: %w", err)
	}

	bounds := img.Bounds()
	origW := bounds.Dx()
	origH := bounds.Dy()

	if err := os.MkdirAll(variantsDir, 0755); err != nil {
		return nil, 0, 0, fmt.Errorf("create variants directory: %w", err)
	}

	var variants []DocumentVariant
	now := time.Now()

	// 1. THUMB : max 300px (toujours généré, sans upscaling)
	thumbW, thumbH := calculateFitDimensions(origW, origH, 300)
	var thumbImg image.Image
	if origW <= 300 && origH <= 300 {
		thumbImg = img
	} else {
		thumbImg = imaging.Fit(img, 300, 300, imaging.Lanczos)
	}
	thumbPath := filepath.Join(variantsDir, fmt.Sprintf("%s_thumb.jpg", docID))
	if err := imaging.Save(thumbImg, thumbPath, imaging.JPEGQuality(85)); err != nil {
		return nil, 0, 0, fmt.Errorf("save thumb variant: %w", err)
	}
	thumbSize := getFileSize(thumbPath)
	variants = append(variants, DocumentVariant{
		ID:          uuid.New().String(),
		DocumentID:  docID,
		VariantType: VariantThumb,
		FilePath:    thumbPath,
		FileSize:    thumbSize,
		Width:       thumbW,
		Height:      thumbH,
		CreatedAt:   now,
	})

	// 2. MEDIUM : max 800px (généré UNIQUEMENT si W > 800 ou H > 800)
	if origW > 800 || origH > 800 {
		medW, medH := calculateFitDimensions(origW, origH, 800)
		medImg := imaging.Fit(img, 800, 800, imaging.Lanczos)
		medPath := filepath.Join(variantsDir, fmt.Sprintf("%s_medium.jpg", docID))
		if err := imaging.Save(medImg, medPath, imaging.JPEGQuality(88)); err != nil {
			return nil, 0, 0, fmt.Errorf("save medium variant: %w", err)
		}
		medSize := getFileSize(medPath)
		variants = append(variants, DocumentVariant{
			ID:          uuid.New().String(),
			DocumentID:  docID,
			VariantType: VariantMedium,
			FilePath:    medPath,
			FileSize:    medSize,
			Width:       medW,
			Height:      medH,
			CreatedAt:   now,
		})
	}

	// 3. ORIGINAL : brut ou max 1920px
	origVarPath := filepath.Join(variantsDir, fmt.Sprintf("%s_original.jpg", docID))
	var finalOrigW, finalOrigH int
	if origW > 1920 || origH > 1920 {
		finalOrigW, finalOrigH = calculateFitDimensions(origW, origH, 1920)
		origScaled := imaging.Fit(img, 1920, 1920, imaging.Lanczos)
		if err := imaging.Save(origScaled, origVarPath, imaging.JPEGQuality(92)); err != nil {
			return nil, 0, 0, fmt.Errorf("save original scaled variant: %w", err)
		}
	} else {
		finalOrigW, finalOrigH = origW, origH
		if err := imaging.Save(img, origVarPath, imaging.JPEGQuality(95)); err != nil {
			return nil, 0, 0, fmt.Errorf("save original variant: %w", err)
		}
	}
	origSize := getFileSize(origVarPath)
	variants = append(variants, DocumentVariant{
		ID:          uuid.New().String(),
		DocumentID:  docID,
		VariantType: VariantOriginal,
		FilePath:    origVarPath,
		FileSize:    origSize,
		Width:       finalOrigW,
		Height:      finalOrigH,
		CreatedAt:   now,
	})

	return variants, origW, origH, nil
}

func calculateFitDimensions(w, h, maxDim int) (int, int) {
	if w <= 0 || h <= 0 {
		return maxDim, maxDim
	}
	if w <= maxDim && h <= maxDim {
		return w, h
	}
	ratio := float64(w) / float64(h)
	if ratio >= 1.0 {
		newW := maxDim
		newH := int(float64(newW) / ratio)
		if newH < 1 {
			newH = 1
		}
		return newW, newH
	}
	newH := maxDim
	newW := int(float64(newH) * ratio)
	if newW < 1 {
		newW = 1
	}
	return newW, newH
}

func getFileSize(p string) int64 {
	fi, err := os.Stat(p)
	if err != nil {
		return 0
	}
	return fi.Size()
}
