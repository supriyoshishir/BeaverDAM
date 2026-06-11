package storage

import (
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/sas"
)

// NewAzurite creates a storage client that connects to the local Azurite emulator.
//
// Azurite defaults:
//
//	accountName = "devstoreaccount1"
//	accountKey  = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="
//	endpoint    = "http://127.0.0.1:10000/devstoreaccount1"
func NewAzurite(accountName, accountKey, containerName, endpoint string) (*AzureBlobStorage, error) {
	cred, err := azblob.NewSharedKeyCredential(accountName, accountKey)
	if err != nil {
		return nil, fmt.Errorf("azurite credential: %w", err)
	}
	// Azurite expects the service URL to include the account path segment.
	serviceURL := endpoint + "/"
	client, err := azblob.NewClientWithSharedKeyCredential(serviceURL, cred, nil)
	if err != nil {
		return nil, fmt.Errorf("azurite client: %w", err)
	}
	return &AzureBlobStorage{
		client:        client,
		cred:          cred,
		containerName: containerName,
		serviceURL:    serviceURL,
		// Azurite listens on HTTP; SAS tokens must allow HTTP.
		sasProtocol: sas.ProtocolHTTPSandHTTP,
	}, nil
}
