package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blockblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/sas"
	"github.com/google/uuid"
)

// AzureBlobStorage implements Storage backed by Azure Blob Storage (or Azurite).
type AzureBlobStorage struct {
	client        *azblob.Client
	cred          *azblob.SharedKeyCredential
	containerName string
	serviceURL    string
	sasProtocol   sas.Protocol
}

// NewAzure creates a storage client pointing at real Azure Blob Storage.
func NewAzure(accountName, accountKey, containerName string) (*AzureBlobStorage, error) {
	cred, err := azblob.NewSharedKeyCredential(accountName, accountKey)
	if err != nil {
		return nil, fmt.Errorf("azure credential: %w", err)
	}
	serviceURL := fmt.Sprintf("https://%s.blob.core.windows.net/", accountName)
	client, err := azblob.NewClientWithSharedKeyCredential(serviceURL, cred, nil)
	if err != nil {
		return nil, fmt.Errorf("azure client: %w", err)
	}
	return &AzureBlobStorage{
		client:        client,
		cred:          cred,
		containerName: containerName,
		serviceURL:    serviceURL,
		sasProtocol:   sas.ProtocolHTTPS,
	}, nil
}

// ── Storage interface ─────────────────────────────────────────────────────────

func (s *AzureBlobStorage) GenerateUploadURL(
	ctx context.Context, _ uuid.UUID, path, _ string, expiresIn time.Duration,
) (string, error) {
	return s.sasURL(path, sas.BlobPermissions{Create: true, Write: true}, expiresIn)
}

func (s *AzureBlobStorage) GenerateDownloadURL(
	ctx context.Context, _ uuid.UUID, path string, expiresIn time.Duration,
) (string, error) {
	return s.sasURL(path, sas.BlobPermissions{Read: true}, expiresIn)
}

func (s *AzureBlobStorage) DeleteBlob(ctx context.Context, _ uuid.UUID, path string) error {
	_, err := s.blobClient(path).Delete(ctx, nil)
	return err
}

func (s *AzureBlobStorage) GetBlobMetadata(ctx context.Context, _ uuid.UUID, path string) (*BlobMetadata, error) {
	resp, err := s.blobClient(path).GetProperties(ctx, nil)
	if err != nil {
		return nil, err
	}
	m := &BlobMetadata{}
	if resp.ContentType != nil {
		m.ContentType = *resp.ContentType
	}
	if resp.ContentLength != nil {
		m.ContentLength = *resp.ContentLength
	}
	if resp.ETag != nil {
		m.ETag = string(*resp.ETag)
	}
	if resp.LastModified != nil {
		m.LastModified = *resp.LastModified
	}
	return m, nil
}

func (s *AzureBlobStorage) CopyBlob(ctx context.Context, _ uuid.UUID, srcPath, dstPath string) error {
	srcURL := fmt.Sprintf("%s%s/%s", s.serviceURL, s.containerName, srcPath)
	_, err := s.blobClient(dstPath).StartCopyFromURL(ctx, srcURL, nil)
	return err
}

func (s *AzureBlobStorage) UploadBlob(ctx context.Context, _ uuid.UUID, path string, data []byte, contentType string) error {
	_, err := s.blobClient(path).UploadBuffer(ctx, data, &blockblob.UploadBufferOptions{
		HTTPHeaders: &blob.HTTPHeaders{BlobContentType: &contentType},
	})
	return err
}

func (s *AzureBlobStorage) DownloadBlob(ctx context.Context, _ uuid.UUID, path string) (io.ReadCloser, int64, error) {
	resp, err := s.blobClient(path).DownloadStream(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	var size int64
	if resp.ContentLength != nil {
		size = *resp.ContentLength
	}
	return resp.Body, size, nil
}

// ── Private helpers ───────────────────────────────────────────────────────────

func (s *AzureBlobStorage) blobClient(path string) *blockblob.Client {
	return s.client.ServiceClient().NewContainerClient(s.containerName).NewBlockBlobClient(path)
}

func (s *AzureBlobStorage) sasURL(path string, perms sas.BlobPermissions, expiresIn time.Duration) (string, error) {
	now := time.Now().UTC()
	sasQP, err := sas.BlobSignatureValues{
		Protocol:      s.sasProtocol,
		StartTime:     now,
		ExpiryTime:    now.Add(expiresIn),
		Permissions:   perms.String(),
		ContainerName: s.containerName,
		BlobName:      path,
	}.SignWithSharedKey(s.cred)
	if err != nil {
		return "", fmt.Errorf("sign SAS: %w", err)
	}
	return fmt.Sprintf("%s%s/%s?%s", s.serviceURL, s.containerName, path, sasQP.Encode()), nil
}
