package cli

import (
	"testing"

	"github.com/99designs/keyring"

	"github.com/teslamotors/vehicle-command/internal/authentication"
)

func testKeyringConfig(t *testing.T) *Config {
	t.Helper()
	password := "test"
	return &Config{
		KeyringKeyName: "test-key",
		password:       &password,
		Backend: keyring.Config{
			AllowedBackends:  []keyring.BackendType{keyring.FileBackend},
			ServiceName:      keyringServiceName,
			FileDir:          t.TempDir(),
			FilePasswordFunc: func(string) (string, error) { return password, nil },
		},
	}
}

// A P-256 scalar whose big.Int encoding is shorter than 32 bytes is still a valid key.
// BitLen ignores the leading zero byte, so the byte-length check used to reject it.
func TestSaveKeyToKeyringAcceptsScalarWithLeadingZeroByte(t *testing.T) {
	scalar := make([]byte, 32)
	copy(scalar[1:], []byte{
		0xd5, 0x0a, 0xf9, 0xaa, 0x67, 0xd9, 0x77, 0xd0,
		0x2d, 0x78, 0xcb, 0xad, 0x72, 0xb2, 0xe9, 0x1d,
		0x2f, 0x76, 0x44, 0x03, 0x84, 0xbb, 0x84, 0xdc,
		0x34, 0x7b, 0x97, 0xb5, 0x9b, 0x59, 0xa5,
	})
	key := authentication.UnmarshalECDHPrivateKey(scalar)
	if key == nil {
		t.Fatal("test scalar is not a valid P-256 key")
	}

	c := testKeyringConfig(t)
	if err := c.saveKeyToKeyring(key); err != nil {
		t.Fatalf("saveKeyToKeyring rejected a valid key: %v", err)
	}

	loaded, err := c.LoadKeyFromKeyring()
	if err != nil {
		t.Fatalf("LoadKeyFromKeyring: %v", err)
	}
	if string(loaded.PublicBytes()) != string(key.PublicBytes()) {
		t.Fatalf("stored key does not round-trip")
	}
}

func TestSaveKeyToKeyringAcceptsOrdinaryScalar(t *testing.T) {
	scalar := make([]byte, 32)
	for i := range scalar {
		scalar[i] = byte(i + 1)
	}
	key := authentication.UnmarshalECDHPrivateKey(scalar)
	if key == nil {
		t.Fatal("test scalar is not a valid P-256 key")
	}

	c := testKeyringConfig(t)
	if err := c.saveKeyToKeyring(key); err != nil {
		t.Fatalf("saveKeyToKeyring rejected a valid key: %v", err)
	}
}

func TestSaveKeyToKeyringRejectsZeroScalar(t *testing.T) {
	key := authentication.UnmarshalECDHPrivateKey(make([]byte, 32))
	if key == nil {
		t.Skip("zero scalar is rejected before it reaches the keyring")
	}

	c := testKeyringConfig(t)
	if err := c.saveKeyToKeyring(key); err == nil {
		t.Fatal("saveKeyToKeyring accepted a zero scalar")
	}
}
