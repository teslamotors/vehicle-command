package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/99designs/keyring"

	"github.com/teslamotors/vehicle-command/pkg/protocol"
)

func testConfig(t *testing.T) *Config {
	t.Helper()
	return &Config{
		Flags:          FlagPrivateKey,
		KeyringKeyName: "testkey",
		Backend: keyring.Config{
			ServiceName:      "com.tesla.auth.test",
			FileDir:          t.TempDir(),
			FilePasswordFunc: func(string) (string, error) { return "password", nil },
			AllowedBackends:  []keyring.BackendType{keyring.FileBackend},
		},
	}
}

// A key file the user named explicitly must not be quietly replaced by a keyring key: the caller
// would sign with a key it did not ask for.
func TestPrivateKeyDoesNotFallBackWhenTheNamedFileIsUnreadable(t *testing.T) {
	cfg := testConfig(t)
	key := protocol.UnmarshalECDHPrivateKey(bytes.Repeat([]byte{1}, 32))
	if key == nil {
		t.Fatal("could not build a test key")
	}
	if err := cfg.SavePrivateKey(key); err != nil {
		t.Fatalf("SavePrivateKey: %v", err)
	}

	badFile := filepath.Join(t.TempDir(), "not-a-key")
	if err := os.WriteFile(badFile, []byte("this is not a key"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg.KeyFilename = badFile
	cfg.skey = nil

	skey, err := cfg.PrivateKey()
	if err == nil {
		t.Fatalf("PrivateKey returned a key from the keyring after the named file failed to load")
	}
	if skey != nil {
		t.Fatalf("PrivateKey returned a key alongside the error")
	}
}

// A key file that does not exist is the documented path to the keyring.
func TestPrivateKeyFallsBackWhenTheNamedFileIsAbsent(t *testing.T) {
	cfg := testConfig(t)
	key := protocol.UnmarshalECDHPrivateKey(bytes.Repeat([]byte{2}, 32))
	if key == nil {
		t.Fatal("could not build a test key")
	}
	if err := cfg.SavePrivateKey(key); err != nil {
		t.Fatalf("SavePrivateKey: %v", err)
	}

	cfg.KeyFilename = filepath.Join(t.TempDir(), "missing")
	cfg.skey = nil

	skey, err := cfg.PrivateKey()
	if err != nil {
		t.Fatalf("PrivateKey: %v", err)
	}
	if skey == nil {
		t.Fatal("PrivateKey returned no key")
	}
}
