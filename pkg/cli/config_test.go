package cli_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/teslamotors/vehicle-command/pkg/cli"
)

func TestDomainCLI(t *testing.T) {
	var d cli.DomainList
	if d.Set("DoesNotExist") == nil {
		t.Error("Expected error when parsing invalid domain name")
	}
	// Uppercase
	if err := d.Set("VCSEC"); err != nil {
		t.Errorf("Unexpected error when parsing VCSEC: %s", err)
	}
	// Mixed case
	if err := d.Set("infoTainMenT"); err != nil {
		t.Errorf("Unexpected error when parsing mixed-case domain name: %s", err)
	}
	if s := d.String(); s != "VCSEC,INFOTAINMENT" {
		t.Errorf("Unexpected string conversion result: %s", s)
	}
}

func TestKeyringDirectoryPrecedence(t *testing.T) {
	home, envDir, flagDir := t.TempDir(), t.TempDir(), t.TempDir()
	testCases := []struct {
		name string
		env  string
		args []string
		want string
	}{
		{name: "default", want: filepath.Join(home, ".tesla_keys")},
		{name: "environment", env: envDir, want: envDir},
		{name: "flag overrides environment", env: envDir, args: []string{"-keyring-file-dir", flagDir}, want: flagDir},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HOME", home)
			t.Setenv(cli.EnvTeslaKeyringType, "file")
			t.Setenv(cli.EnvTeslaKeyringPass, "password")
			t.Setenv(cli.EnvTeslaKeyringPath, test.env)

			// RegisterCommandLineFlags uses the global flag set.
			original := flag.CommandLine
			defer func() { flag.CommandLine = original }()
			flag.CommandLine = flag.NewFlagSet(t.Name(), flag.ContinueOnError)

			config, err := cli.NewConfig(cli.FlagOAuth)
			if err != nil {
				t.Fatal(err)
			}
			config.RegisterCommandLineFlags()
			if err := flag.CommandLine.Parse(test.args); err != nil {
				t.Fatal(err)
			}
			config.ReadFromEnvironment()
			config.KeyringTokenName = "test"
			if err := config.SaveTokenToKeyring("token"); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(test.want, "oauthtoken.test")); err != nil {
				t.Errorf("token was not saved in the expected directory: %s", err)
			}
		})
	}
}
