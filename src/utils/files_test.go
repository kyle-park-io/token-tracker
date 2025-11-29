package utils

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kyle-park-io/token-tracker/logger"

	"github.com/spf13/viper"
)

// go test -v -run TestFileExists
func TestFileExists(t *testing.T) {

	filePath := "/home/kyle/code/token-tracker/src/json/test/block/block.json"
	exists, err := FileExists(filePath)
	if err != nil {
		t.Error(err)
	}

	if !exists {
		t.Log("File isn't exists!")
	} else {
		t.Log("File exists!")
	}
}

// go test -v -run TestEnsureFileExists
func TestEnsureFileExists(t *testing.T) {
	// Initialize logger for testing
	tmpDir := t.TempDir()
	viper.Set("LOG_PATH", tmpDir)
	logger.InitLogger()

	filePath := filepath.Join(tmpDir, "test_file.json")

	// Test when file does not exist
	err := EnsureFileExists(filePath)
	if err != nil {
		t.Error(err)
	}

	// Verify file was created
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Error("File was not created")
	}

	t.Log("Successfully ensure file exists.")
}
