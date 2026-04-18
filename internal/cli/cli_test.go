package cli

import (
	"context"
	"io"
	"strings"
	"testing"
)

func TestExecute_DefaultView(t *testing.T) {
	called := false
	err := Execute(
		context.Background(),
		[]string{"ccmon"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			called = true
			if cfg.View != ViewSession {
				t.Fatalf("expected default view %q, got %q", ViewSession, cfg.View)
			}
			if cfg.ShowVersion {
				t.Fatalf("expected ShowVersion=false")
			}
			return nil
		},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !called {
		t.Fatalf("expected run handler to be called")
	}
}

func TestExecute_ViewSessionAccepted(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--view", "session"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.View != ViewSession {
				t.Fatalf("expected view %q, got %q", ViewSession, cfg.View)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestExecute_ViewDailyAccepted(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--view", "daily"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.View != ViewDaily {
				t.Fatalf("expected view %q, got %q", ViewDaily, cfg.View)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestExecute_VersionPrintsAndSkipsRun(t *testing.T) {
	var out strings.Builder
	called := false
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--version"},
		"v1.2.3",
		&out,
		io.Discard,
		func(Config) error {
			called = true
			return nil
		},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if called {
		t.Fatalf("expected run handler not to be called when --version is set")
	}
	if got := out.String(); !strings.Contains(got, "v1.2.3") {
		t.Fatalf("expected version output, got %q", got)
	}
}

func TestExecute_UnknownFlagHasClearError(t *testing.T) {
	// We should see something like "got unknown flag: flag provided but not defined: -wat. Run 'ccmon --help' for usage"
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--wat"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(Config) error { return nil },
	)

	if err == nil {
		t.Fatalf("expected an error for unknown flag")
	}
	if !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("expected unknown flag message, got %v", err)
	}
	if !strings.Contains(err.Error(), "--help") {
		t.Fatalf("expected help hint in error message, got %v", err)
	}
}

func TestExecute_InvalidViewRejected(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--view", "weekly"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(Config) error { return nil },
	)

	if err == nil {
		t.Fatalf("expected an error for invalid --view")
	}
	if !strings.Contains(err.Error(), "unknown view") {
		t.Fatalf("expected invalid view error, got %v", err)
	}
}

func TestExecute_DefaultPlanIsPro(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.Plan == nil {
				t.Fatal("expected Plan to be set")
			}
			if cfg.Plan.Name != "Pro" {
				t.Fatalf("expected Plan.Name = \"Pro\", got %q", cfg.Plan.Name)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecute_PlanProFlag(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--plan", "pro"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.Plan.Name != "Pro" {
				t.Fatalf("expected \"Pro\", got %q", cfg.Plan.Name)
			}
			if cfg.Plan.TokenLimit != 44_000 {
				t.Fatalf("expected 44000 tokens, got %d", cfg.Plan.TokenLimit)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecute_PlanCustomWithTokenLimit(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--plan", "custom", "--custom-limit-tokens", "50000"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.Plan.Name != "Custom" {
				t.Fatalf("expected \"Custom\", got %q", cfg.Plan.Name)
			}
			if cfg.Plan.TokenLimit != 50_000 {
				t.Fatalf("expected 50000 tokens, got %d", cfg.Plan.TokenLimit)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecute_PlanCustomWithoutTokenLimitUsesDefault(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--plan", "custom"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(cfg Config) error {
			if cfg.Plan.Name != "Custom" {
				t.Fatalf("expected \"Custom\", got %q", cfg.Plan.Name)
			}
			if cfg.Plan.TokenLimit != 19_000 {
				t.Fatalf("expected default 19000 tokens, got %d", cfg.Plan.TokenLimit)
			}
			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecute_InvalidPlanReturnsError(t *testing.T) {
	err := Execute(
		context.Background(),
		[]string{"ccmon", "--plan", "enterprise"},
		"v1.2.3",
		io.Discard,
		io.Discard,
		func(Config) error { return nil },
	)
	if err == nil {
		t.Fatal("expected error for invalid plan name")
	}
	if !strings.Contains(err.Error(), "unknown plan") {
		t.Fatalf("expected \"unknown plan\" in error, got %v", err)
	}
}
