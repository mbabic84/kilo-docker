package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeGiteaHost(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"https without trailing slash", "https://gitea.com", "https://gitea.com", false},
		{"trims whitespace and slash", "  https://gitea.com/  ", "https://gitea.com", false},
		{"http with trailing slash", "http://host/", "http://host", false},
		{"keeps path and port", "http://host:3000/gitea/", "http://host:3000/gitea", false},
		{"missing scheme", "gitea.com", "", true},
		{"rejects non-http scheme", "ftp://gitea.com", "", true},
		{"rejects scheme only", "https://", "", true},
		{"rejects userinfo", "https://user:pass@gitea.com", "", true},
		{"rejects query", "https://gitea.com?token=x", "", true},
		{"rejects fragment", "https://gitea.com#frag", "", true},
		{"rejects empty", "", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeGiteaHost(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("normalizeGiteaHost(%q) = %q, want error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeGiteaHost(%q) error = %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("normalizeGiteaHost(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestIsTruthy(t *testing.T) {
	for _, value := range []string{"1", "true", "TRUE", "yes", "y", "on"} {
		if !isTruthy(value) {
			t.Errorf("isTruthy(%q) = false, want true", value)
		}
	}
	for _, value := range []string{"", "0", "false", "no", "off", "random"} {
		if isTruthy(value) {
			t.Errorf("isTruthy(%q) = true, want false", value)
		}
	}
}

func TestMaskToken(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"abc", "***"},
		{"12345678", "********"},
		{"abcdefghij", "abcd****ghij"},
	}
	for _, tc := range tests {
		if got := maskToken(tc.in); got != tc.want {
			t.Errorf("maskToken(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestWithEnvReplacesExisting(t *testing.T) {
	env := []string{"PATH=/bin", "FOO=old", "BAR=keep"}
	got := withEnv(env, "FOO", "new")

	found := 0
	for _, entry := range got {
		if strings.HasPrefix(entry, "FOO=") {
			found++
			if entry != "FOO=new" {
				t.Errorf("FOO entry = %q, want FOO=new", entry)
			}
		}
	}
	if found != 1 {
		t.Errorf("FOO appears %d times, want 1", found)
	}
	if !containsEntry(got, "BAR=keep") || !containsEntry(got, "PATH=/bin") {
		t.Errorf("unrelated entries were dropped: %v", got)
	}
}

func containsEntry(env []string, want string) bool {
	for _, entry := range env {
		if entry == want {
			return true
		}
	}
	return false
}

func TestReadSecretValueFromPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString("secret-value\n"); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()

	oldStdin := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = oldStdin })
	defer func() { _ = r.Close() }()

	got, err := readSecretValue()
	if err != nil {
		t.Fatalf("readSecretValue() error = %v", err)
	}
	if got != "secret-value" {
		t.Errorf("readSecretValue() = %q, want secret-value", got)
	}
}

func TestFormatSecretListMasksValues(t *testing.T) {
	lines := formatSecretList(map[string]string{
		"OPENROUTER_API_KEY": "sk-very-secret-value",
		"empty":              "",
		"ainstruct-token":    "managed-pat",
	})
	joined := strings.Join(lines, "\n")

	if strings.Contains(joined, "sk-very-secret-value") || strings.Contains(joined, "managed-pat") {
		t.Errorf("secret list leaked a raw value:\n%s", joined)
	}
	if !strings.Contains(joined, "OPENROUTER_API_KEY") || !strings.Contains(joined, "sk-v****alue") {
		t.Errorf("expected masked OPENROUTER_API_KEY entry, got:\n%s", joined)
	}
	if !strings.Contains(joined, "[not set]") {
		t.Errorf("expected empty value to render as [not set], got:\n%s", joined)
	}
	if !strings.Contains(joined, "ainstruct-token") || !strings.Contains(joined, "(managed)") {
		t.Errorf("expected managed Ainstruct entry, got:\n%s", joined)
	}
}

func TestSecretFileRefUsesRuntimeDir(t *testing.T) {
	useSecretsRuntimeDir(t, filepath.Join(string(filepath.Separator), "run", "kilo", "secrets"))
	if got, want := secretFileRef("context7-token"), "{file:/run/kilo/secrets/context7-token}"; got != want {
		t.Errorf("secretFileRef() = %q, want %q", got, want)
	}
}

func TestRunSecretsMigrateSkipsUninitializedContainer(t *testing.T) {
	err := runSecretsMigrate(func() (string, string, error) {
		return "", "", errNoUserConfig
	})
	if err != nil {
		t.Fatalf("runSecretsMigrate() error = %v, want nil", err)
	}
}

func TestRunSecretsMigratePropagatesConfigError(t *testing.T) {
	want := errors.New("boom")
	err := runSecretsMigrate(func() (string, string, error) {
		return "", "", want
	})
	if !errors.Is(err, want) {
		t.Fatalf("runSecretsMigrate() error = %v, want %v", err, want)
	}
}
