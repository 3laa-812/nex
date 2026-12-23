// Package media image processing: metadata stripping and thumbnails.
package media

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif" // register GIF decoder
	"image/jpeg"
	_ "image/jpeg" // register JPEG decoder
	"image/png"
	_ "image/png" // register PNG decoder

	"golang.org/x/image/draw"
)

// imageThumbMax is the longest side of a generated thumbnail.
const imageThumbMax = 256

// imageProcessor strips embedded metadata and writes a thumbnail.
type imageProcessor struct {
	repo  ObjectRepo
	store *Store
}

// NewImageProcessor builds an image processor over repo and store.
func NewImageProcessor(repo ObjectRepo, store *Store) ImageProcessor {
	return &imageProcessor{repo: repo, store: store}
}

// Process rewrites the original object without its metadata and writes a
// thumbnail next to it. It updates the row's size and thumbnail key.
func (ip *imageProcessor) Process(ctx context.Context, o Object) error {
	rc, err := ip.store.Get(ctx, o.ObjectKey)
	if err != nil {
		return fmt.Errorf("media: get %s: %w", o.ObjectKey, err)
	}
	defer func() { _ = rc.Close() }()

	img, format, err := image.Decode(rc)
	if err != nil {
		// Not a decodable image: leave the bytes untouched.
		return nil
	}

	// Re-encode to drop EXIF and other embedded metadata. The content type
	// stays the same family; JPEG and PNG are re-encoded in place.
	var buf bytes.Buffer
	var contentType string
	switch format {
	case "jpeg":
		contentType = "image/jpeg"
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
			return fmt.Errorf("media: encode jpeg %s: %w", o.ObjectKey, err)
		}
	case "png":
		contentType = "image/png"
		if err := png.Encode(&buf, img); err != nil {
			return fmt.Errorf("media: encode png %s: %w", o.ObjectKey, err)
		}
	default:
		// GIF and other formats: skip stripping, keep original bytes.
		return nil
	}

	newSize := int64(buf.Len())
	if err := ip.store.Put(ctx, o.ObjectKey, contentType, bytes.NewReader(buf.Bytes()), newSize); err != nil {
		return fmt.Errorf("media: put stripped %s: %w", o.ObjectKey, err)
	}
	if err := ip.repo.UpdateSizeBytes(ctx, o.ID, newSize); err != nil {
		return fmt.Errorf("media: update size %s: %w", o.ID, err)
	}

	// Thumbnail: scale down to fit imageThumbMax on the longest side.
	thumbKey := o.ObjectKey + ".thumb.jpg"
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w > imageThumbMax || h > imageThumbMax {
		scale := float64(imageThumbMax) / float64(maxInt(w, h))
		nw := int(float64(w) * scale)
		nh := int(float64(h) * scale)
		if nw < 1 {
			nw = 1
		}
		if nh < 1 {
			nh = 1
		}
		dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.CatmullRom.Scale(dst, dst.Bounds(), img, bounds, draw.Src, nil)
		img = dst
	}
	var tbuf bytes.Buffer
	if err := jpeg.Encode(&tbuf, img, &jpeg.Options{Quality: 80}); err != nil {
		return fmt.Errorf("media: encode thumbnail %s: %w", thumbKey, err)
	}
	if err := ip.store.Put(ctx, thumbKey, "image/jpeg", bytes.NewReader(tbuf.Bytes()), int64(tbuf.Len())); err != nil {
		return fmt.Errorf("media: put thumbnail %s: %w", thumbKey, err)
	}
	if err := ip.repo.SetThumbnail(ctx, o.ID, thumbKey); err != nil {
		return fmt.Errorf("media: set thumbnail %s: %w", o.ID, err)
	}
	return nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
