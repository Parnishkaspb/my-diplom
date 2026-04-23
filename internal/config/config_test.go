package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	keys := []string{
		"APP_PORT",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"DB_SSLMODE",
		"AUTH_COOKIE_NAME",
		"SESSION_TTL_HOURS",
	}

	unset := func(t *testing.T) {
		t.Helper()
		prev := make(map[string]struct {
			val string
			ok  bool
		}, len(keys))
		for _, k := range keys {
			v, ok := os.LookupEnv(k)
			prev[k] = struct {
				val string
				ok  bool
			}{val: v, ok: ok}
			_ = os.Unsetenv(k)
		}
		t.Cleanup(func() {
			for _, k := range keys {
				if p, ok := prev[k]; ok && p.ok {
					_ = os.Setenv(k, p.val)
				} else {
					_ = os.Unsetenv(k)
				}
			}
		})
	}

	tests := []struct {
		name         string
		envContent   string
		envOverrides map[string]string
		wantErr      string
	}{
		{
			name: "success",
			envContent: strings.Join([]string{
				"APP_PORT=18080",
				"DB_HOST=127.0.0.1",
				"DB_PORT=5432",
				"DB_USER=postgres",
				"DB_PASSWORD=postgres",
				"DB_NAME=app",
				"DB_SSLMODE=disable",
				"AUTH_COOKIE_NAME=session_token",
				"SESSION_TTL_HOURS=24",
			}, "\n"),
		},
		{
			name: "missing required key",
			envContent: strings.Join([]string{
				"APP_PORT=18080",
				"DB_HOST=127.0.0.1",
				"DB_PORT=5432",
				"DB_USER=postgres",
				"DB_PASSWORD=postgres",
				"DB_NAME=app",
				"DB_SSLMODE=disable",
				"SESSION_TTL_HOURS=24",
			}, "\n"),
			wantErr: "AUTH_COOKIE_NAME is required",
		},
		{
			name: "invalid ttl",
			envContent: strings.Join([]string{
				"APP_PORT=18080",
				"DB_HOST=127.0.0.1",
				"DB_PORT=5432",
				"DB_USER=postgres",
				"DB_PASSWORD=postgres",
				"DB_NAME=app",
				"DB_SSLMODE=disable",
				"AUTH_COOKIE_NAME=session_token",
				"SESSION_TTL_HOURS=0",
			}, "\n"),
			wantErr: "invalid SESSION_TTL_HOURS",
		},
		{
			name: "env variable in process is prioritized over file",
			envContent: strings.Join([]string{
				"APP_PORT=18080",
				"DB_HOST=127.0.0.1",
				"DB_PORT=5432",
				"DB_USER=postgres",
				"DB_PASSWORD=postgres",
				"DB_NAME=app",
				"DB_SSLMODE=disable",
				"AUTH_COOKIE_NAME=session_token",
				"SESSION_TTL_HOURS=24",
			}, "\n"),
			envOverrides: map[string]string{
				"APP_PORT": "19090",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unset(t)
			dir := t.TempDir()
			envPath := filepath.Join(dir, ".env")
			if err := os.WriteFile(envPath, []byte(tt.envContent), 0o644); err != nil {
				t.Fatalf("write env: %v", err)
			}

			for k, v := range tt.envOverrides {
				t.Setenv(k, v)
			}

			oldWD, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd: %v", err)
			}
			defer func() { _ = os.Chdir(oldWD) }()
			if err := os.Chdir(dir); err != nil {
				t.Fatalf("chdir: %v", err)
			}

			cfg, err := Load()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}

			wantPort := "18080"
			if v, ok := tt.envOverrides["APP_PORT"]; ok {
				wantPort = v
			}
			if cfg.AppPort != wantPort {
				t.Fatalf("unexpected app port: %s", cfg.AppPort)
			}
			if got := cfg.DSN(); got != "postgres://postgres:postgres@127.0.0.1:5432/app?sslmode=disable" {
				t.Fatalf("unexpected DSN: %s", got)
			}
		})
	}

	t.Run("missing env file", func(t *testing.T) {
		unset(t)
		dir := t.TempDir()

		oldWD, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd: %v", err)
		}
		defer func() { _ = os.Chdir(oldWD) }()
		if err := os.Chdir(dir); err != nil {
			t.Fatalf("chdir: %v", err)
		}

		_, err = Load()
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
}
