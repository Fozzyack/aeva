package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	for _, tc := range []struct {
		name, rootEnv, backendEnv, want string
		fromBackend, exported, invalid  bool
	}{
		{name: "missing file"},
		{name: "root working directory", rootEnv: `AEVO_TEST_CONFIG='from file'`, want: "from file"},
		{name: "fallback to root", rootEnv: "AEVO_TEST_CONFIG=from-root", fromBackend: true, want: "from-root"},
		{name: "prefer backend file", rootEnv: "AEVO_TEST_CONFIG=from-root", backendEnv: "AEVO_TEST_CONFIG=from-backend", fromBackend: true, want: "from-backend"},
		{name: "preserve exported value", rootEnv: "AEVO_TEST_CONFIG=from-file", exported: true, want: "from-shell"},
		{name: "malformed file", rootEnv: `AEVO_TEST_CONFIG="sensitive-value`, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const key = "AEVO_TEST_CONFIG"
			t.Setenv(key, "from-shell")
			if !tc.exported {
				if err := os.Unsetenv(key); err != nil {
					t.Fatal(err)
				}
			}
			root := t.TempDir()
			backend := filepath.Join(root, "backend")
			if err := os.Mkdir(backend, 0700); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				filepath.Join(root, "docker-compose.yaml"): "services: {}\n",
				filepath.Join(root, ".env"):                tc.rootEnv,
				filepath.Join(backend, ".env"):             tc.backendEnv,
			}
			for path, contents := range files {
				if contents != "" {
					if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			dir := root
			if tc.fromBackend {
				dir = backend
			}
			err := loadDotEnv(dir)
			if tc.invalid {
				if err == nil || strings.Contains(err.Error(), "sensitive-value") {
					t.Fatal("expected a parse error without file contents")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := os.Getenv(key); got != tc.want {
				t.Fatalf("%s = %q; want %q", key, got, tc.want)
			}
		})
	}
}
