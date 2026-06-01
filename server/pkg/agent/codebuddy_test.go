package agent

import (
	"log/slog"
	"testing"
)

func TestBuildCodebuddyArgsBaseline(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{}, slog.Default())
	expected := []string{
		"-p",
		"--output-format", "stream-json",
		"--input-format", "stream-json",
		"--verbose",
		"--dangerously-skip-permissions",
	}

	if len(args) != len(expected) {
		t.Fatalf("expected %d args, got %d: %v", len(expected), len(args), args)
	}
	for i, want := range expected {
		if args[i] != want {
			t.Fatalf("expected args[%d] = %q, got %q", i, want, args[i])
		}
	}
}

func TestBuildCodebuddyArgsWithModel(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{Model: "codebuddy-pro"}, slog.Default())

	var found bool
	for i, a := range args {
		if a == "--model" {
			if i+1 >= len(args) || args[i+1] != "codebuddy-pro" {
				t.Fatalf("expected --model followed by codebuddy-pro, got %v", args)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected --model flag when Model is set, got args=%v", args)
	}
}

func TestBuildCodebuddyArgsWithResume(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{ResumeSessionID: "sess-123"}, slog.Default())

	var found bool
	for i, a := range args {
		if a == "--resume" {
			if i+1 >= len(args) || args[i+1] != "sess-123" {
				t.Fatalf("expected --resume followed by session id, got %v", args)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected --resume flag when ResumeSessionID is set, got args=%v", args)
	}
}

func TestBuildCodebuddyArgsOmitsOptionalWhenEmpty(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{}, slog.Default())
	for _, a := range args {
		if a == "--model" {
			t.Fatalf("expected no --model flag when Model is empty, got args=%v", args)
		}
		if a == "--resume" {
			t.Fatalf("expected no --resume flag when ResumeSessionID is empty, got args=%v", args)
		}
	}
}

func TestBuildCodebuddyArgsPassesThroughCustomArgs(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{
		CustomArgs: []string{"--foo"},
	}, slog.Default())

	if args[len(args)-1] != "--foo" {
		t.Fatalf("expected --foo at end of args, got %v", args)
	}
}

func TestBuildCodebuddyArgsFiltersBlockedCustomArgs(t *testing.T) {
	t.Parallel()

	args := buildCodebuddyArgs(ExecOptions{
		CustomArgs: []string{"--output-format", "text", "--foo"},
	}, slog.Default())

	for i, a := range args {
		if a == "--output-format" && i+1 < len(args) && args[i+1] == "text" {
			t.Fatalf("blocked --output-format text should have been filtered: %v", args)
		}
	}
	if args[len(args)-1] != "--foo" {
		t.Fatalf("expected --foo to pass through, got %v", args)
	}
}

func TestNewCodebuddyBackend(t *testing.T) {
	t.Parallel()

	b, err := New("codebuddy", Config{})
	if err != nil {
		t.Fatalf("New(codebuddy) returned error: %v", err)
	}
	if _, ok := b.(*codebuddyBackend); !ok {
		t.Fatalf("expected *codebuddyBackend, got %T", b)
	}
}
