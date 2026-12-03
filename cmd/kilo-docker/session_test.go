package main

import (
	"strings"
	"testing"
)

func testSessions() []session {
	return []session{
		{Name: "kilo-b23da34d01be", Workspace: "/home/user/projects/app-tacrCizpOnlineDashboard-test"},
		{Name: "kilo-4627d2ca53d3", Workspace: "/home/user/projects/app-tacrCizpOnlineDashboard"},
	}
}

func TestResolveTargetExactBasenameBeatsPrefix(t *testing.T) {
	got, err := resolveTargetWithSessions("app-tacrCizpOnlineDashboard", testSessions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "kilo-4627d2ca53d3"; got != want {
		t.Errorf("resolveTargetWithSessions() = %q, want %q", got, want)
	}
}

func TestResolveTargetExactBasenameSuffix(t *testing.T) {
	got, err := resolveTargetWithSessions("app-tacrCizpOnlineDashboard-test", testSessions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "kilo-b23da34d01be"; got != want {
		t.Errorf("resolveTargetWithSessions() = %q, want %q", got, want)
	}
}

func TestResolveTargetFullWorkspacePath(t *testing.T) {
	got, err := resolveTargetWithSessions("/home/user/projects/app-tacrCizpOnlineDashboard", testSessions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "kilo-4627d2ca53d3"; got != want {
		t.Errorf("resolveTargetWithSessions() = %q, want %q", got, want)
	}
}

func TestResolveTargetExactContainerName(t *testing.T) {
	got, err := resolveTargetWithSessions("kilo-b23da34d01be", testSessions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "kilo-b23da34d01be"; got != want {
		t.Errorf("resolveTargetWithSessions() = %q, want %q", got, want)
	}
}

func TestResolveTargetNumericIndex(t *testing.T) {
	got, err := resolveTargetWithSessions("2", testSessions())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := "kilo-4627d2ca53d3"; got != want {
		t.Errorf("resolveTargetWithSessions() = %q, want %q", got, want)
	}
}

func TestResolveTargetAmbiguousPrefix(t *testing.T) {
	_, err := resolveTargetWithSessions("app-tacr", testSessions())
	if err == nil {
		t.Fatal("expected ambiguity error, got nil")
	}
	for _, want := range []string{"ambiguous target", "app-tacrCizpOnlineDashboard", "app-tacrCizpOnlineDashboard-test"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err.Error(), want)
		}
	}
}

func TestResolveTargetDuplicateBasenameIsAmbiguous(t *testing.T) {
	sessions := []session{
		{Name: "kilo-aaaaaaaaaaaa", Workspace: "/home/a/project"},
		{Name: "kilo-bbbbbbbbbbbb", Workspace: "/home/b/project"},
	}
	_, err := resolveTargetWithSessions("project", sessions)
	if err == nil {
		t.Fatal("expected ambiguity error, got nil")
	}
	if !strings.Contains(err.Error(), "ambiguous target") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolveTargetNoMatch(t *testing.T) {
	_, err := resolveTargetWithSessions("does-not-exist", testSessions())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no session matches") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResolveTargetEmpty(t *testing.T) {
	_, err := resolveTargetWithSessions("", testSessions())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestResolveTargetIndexOutOfRange(t *testing.T) {
	_, err := resolveTargetWithSessions("99", testSessions())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "no session at index") {
		t.Errorf("unexpected error: %v", err)
	}
}
