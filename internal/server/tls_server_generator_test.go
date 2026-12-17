package server

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneratePemFiles(t *testing.T) {
	tempDir := t.TempDir()

	certPemFilePath := filepath.Join(tempDir, "cert.pem")
	keyPemFilePath := filepath.Join(tempDir, "key.pem")
	err := generatePemFiles(certPemFilePath, keyPemFilePath, "127.0.0.1:8080")

	require.NoError(t, err)

	assert.FileExists(t, certPemFilePath)
	assert.FileExists(t, keyPemFilePath)
}
