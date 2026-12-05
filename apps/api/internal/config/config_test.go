package config

import (
	"slices"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/postgres")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "sb_publishable_test")
	t.Setenv("SUPABASE_SECRET_KEY", "sb_secret_test")
	t.Setenv("ALLOWED_ORIGINS", "")
	t.Setenv("CONTACT_EMAIL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if !slices.Equal(cfg.AllowedOrigins, []string{"http://localhost:3000"}) {
		t.Errorf("AllowedOrigins = %v, want [http://localhost:3000]", cfg.AllowedOrigins)
	}
	if cfg.ContactEmail != "" {
		t.Errorf("ContactEmail = %q, want it optional", cfg.ContactEmail)
	}
}

func TestLoadContactEmail(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/postgres")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "sb_publishable_test")
	t.Setenv("SUPABASE_SECRET_KEY", "sb_secret_test")
	t.Setenv("CONTACT_EMAIL", "hello@pouch.example")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ContactEmail != "hello@pouch.example" {
		t.Errorf("ContactEmail = %q, want hello@pouch.example", cfg.ContactEmail)
	}
}

func TestLoadSplitsAllowedOrigins(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/postgres")
	t.Setenv("SUPABASE_URL", "https://example.supabase.co")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "sb_publishable_test")
	t.Setenv("SUPABASE_SECRET_KEY", "sb_secret_test")
	t.Setenv("ALLOWED_ORIGINS", "https://pouch-web.onrender.com, http://localhost:3000,")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://pouch-web.onrender.com", "http://localhost:3000"}
	if !slices.Equal(cfg.AllowedOrigins, want) {
		t.Errorf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, want)
	}
}

func TestLoadMissingRequired(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("SUPABASE_PUBLISHABLE_KEY", "")
	t.Setenv("SUPABASE_SECRET_KEY", "")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() error = nil, want missing env error")
	}
	if got, want := err.Error(), "missing required env: DATABASE_URL, SUPABASE_URL, SUPABASE_PUBLISHABLE_KEY, SUPABASE_SECRET_KEY"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}
