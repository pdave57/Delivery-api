package upload

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// Folder constants — keeps Cloudinary media organised
const (
	FolderPhotos     = "deliver-api/photos"
	FolderThumbnails = "deliver-api/thumbnails"
)

// UploadResult is returned on a successful upload
type UploadResult struct {
	URL      string // secure HTTPS URL
	PublicID string // Cloudinary public_id (needed for deletion on re-upload)
}

// Client wraps the Cloudinary SDK
type Client struct {
	cld *cloudinary.Cloudinary
}

// New creates a Client from environment variables:
//
//	CLOUDINARY_CLOUD_NAME
//	CLOUDINARY_API_KEY
//	CLOUDINARY_API_SECRET
func New() (*Client, error) {
	cloudName := os.Getenv("CLOUDINARY_CLOUD_NAME")
	apiKey := os.Getenv("CLOUDINARY_API_KEY")
	apiSecret := os.Getenv("CLOUDINARY_API_SECRET")

	if cloudName == "" || apiKey == "" || apiSecret == "" {
		return nil, errors.New("CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY and CLOUDINARY_API_SECRET must be set")
	}

	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, fmt.Errorf("cloudinary init: %w", err)
	}
	return &Client{cld: cld}, nil
}

// boolPtr is a helper to create *bool from bool literal
func boolPtr(b bool) *bool { return &b }

// UploadBytes uploads pre-processed image bytes to Cloudinary.
//
// Call utils.ProcessUpload first to compress/resize, then call this
// once for the photo variant and once for the thumbnail variant.
//
//   - folder:   FolderPhotos or FolderThumbnails
//   - publicID: unique stable key, e.g. "<userID>_photo" or "<userID>_thumb"
//
// Overwrite:true means re-uploads replace the existing asset — no orphans.
func (c *Client) UploadBytes(
	ctx context.Context,
	data []byte,
	folder string,
	publicID string,
) (*UploadResult, error) {
	params := uploader.UploadParams{
		PublicID:       fmt.Sprintf("%s/%s", folder, publicID),
		Folder:         folder,
		ResourceType:   "image",
		UniqueFilename: boolPtr(false),
		Overwrite:      boolPtr(true),
	}

	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), params)
	if err != nil {
		return nil, fmt.Errorf("cloudinary upload failed: %w", err)
	}

	return &UploadResult{
		URL:      resp.SecureURL,
		PublicID: resp.PublicID,
	}, nil
}

// DeleteImage removes an asset from Cloudinary by its public_id.
// Called before overwriting so old assets don't accumulate.
func (c *Client) DeleteImage(ctx context.Context, publicID string) error {
	_, err := c.cld.Upload.Destroy(ctx, uploader.DestroyParams{
		PublicID:     publicID,
		ResourceType: "image",
	})
	return err
}