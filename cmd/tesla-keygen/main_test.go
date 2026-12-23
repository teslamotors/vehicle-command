package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestMain allows tests to run tesla-keygen by executing the test binary.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_TESLA_KEYGEN") != "" {
		main() // Calls os.Exit
	}
	os.Exit(m.Run())
}

// keygen runs tesla-keygen with a file-backed keyring in home, and returns what it writes to stdout.
func keygen(home, password string, args ...string) (string, error) {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = []string{
		"RUN_TESLA_KEYGEN=1",
		"HOME=" + home,
		"TESLA_KEYRING_TYPE=file",
		"TESLA_KEYRING_PASSWORD=" + password,
	}
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	return string(output), err
}

func TestCreateKeepsExistingKey(t *testing.T) {
	home := t.TempDir()
	args := []string{"-key-name", "test", "-keyring-file-dir", filepath.Join(home, "keys"), "create"}
	publicKey, err := keygen(home, "password", args...)
	if err != nil {
		// Saving a new key fails for about one key in 256 (#520), so try again.
		publicKey, err = keygen(home, "password", args...)
	}
	if err != nil {
		t.Fatalf("Failed to create key: %s", err)
	}

	if _, err := keygen(home, "wrong password", args...); err == nil {
		t.Error("Expected an error when the existing key cannot be decrypted")
	}

	// An empty session cache is invalid.
	if err := os.WriteFile(filepath.Join(home, ".tesla-cache.json"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	output, err := keygen(home, "password", args...)
	if err != nil {
		t.Errorf("Failed to load existing key: %s", err)
	}
	if output != publicKey {
		t.Errorf("Expected existing public key:\n%s\nbut got:\n%s", publicKey, output)
	}
}

func TestCreateKeepsInvalidKeyFile(t *testing.T) {
	const contents = "-----BEGIN EC PARAMETERS-----\nBggqhkjOPQMBBw==\n-----END EC PARAMETERS-----\n"
	filename := filepath.Join(t.TempDir(), "private.pem")
	if err := os.WriteFile(filename, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := keygen(t.TempDir(), "", "-key-file", filename, "create"); err == nil {
		t.Error("Expected an error when the existing key cannot be parsed")
	}
	if after, err := os.ReadFile(filename); err != nil || string(after) != contents {
		t.Errorf("Key file was modified (error: %v):\n%s", err, after)
	}
}

func TestCreateKeyFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "private.pem")
	args := []string{"-key-file", filename, "create"}
	publicKey, err := keygen(t.TempDir(), "", args...)
	if err != nil {
		t.Fatalf("Failed to create key: %s", err)
	}
	if output, err := keygen(t.TempDir(), "", args...); err != nil || output != publicKey {
		t.Errorf("Expected existing public key:\n%s\nbut got (error: %v):\n%s", publicKey, err, output)
	}
}
