package testutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/beaverdam/beaverdam/internal/storage"
)

const (
	azuriteAccount   = "devstoreaccount1"
	azuriteKey       = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="
	azuriteContainer = "assets"
)

// SetupAzurite starts an Azurite container and returns a configured Storage client.
// The "assets" container is created automatically.
func SetupAzurite(t *testing.T) storage.Storage {
	t.Helper()
	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "mcr.microsoft.com/azure-storage/azurite",
		Cmd:          []string{"azurite-blob", "--blobHost", "0.0.0.0", "--loose"},
		ExposedPorts: []string{"10000/tcp"},
		WaitingFor:   wait.ForLog("Azurite Blob service is starting"),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start azurite: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "10000/tcp")
	endpoint := fmt.Sprintf("http://%s:%s/%s", host, port.Port(), azuriteAccount)

	// Create the blob container.
	cred, err := azblob.NewSharedKeyCredential(azuriteAccount, azuriteKey)
	if err != nil {
		t.Fatalf("azurite cred: %v", err)
	}
	client, err := azblob.NewClientWithSharedKeyCredential(endpoint+"/", cred, nil)
	if err != nil {
		t.Fatalf("azurite client: %v", err)
	}
	if _, err := client.CreateContainer(ctx, azuriteContainer, nil); err != nil {
		t.Logf("azurite container create (may already exist): %v", err)
	}

	stor, err := storage.NewAzurite(azuriteAccount, azuriteKey, azuriteContainer, endpoint)
	if err != nil {
		t.Fatalf("new azurite storage: %v", err)
	}
	return stor
}
