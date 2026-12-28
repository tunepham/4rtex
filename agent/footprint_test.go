package agent

import (
	"strings"
	"testing"
)

func TestRenderFootprint(t *testing.T) {
	for _, mode := range []string{"", "leave", "LEAVE", "off", "unknown"} {
		if got := renderFootprint(mode); got != "" {
			t.Errorf("renderFootprint(%q) = %q, want empty", mode, got)
		}
	}
	got := renderFootprint(" Clean ")
	if !strings.HasPrefix(got, footprintHeader+"clean. Operator setting, not a target fact.]") {
		t.Errorf("clean block header missing: %q", got)
	}
	for _, want := range []string{
		"remove every artifact this run created",
		"restore every value this run changed",
		"never delete or change existing target data, existing accounts or target logs",
		"record the cleanup as a fact",
		"failed cleanup as an open side effect",
		"traffic and evidence as usual",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("clean block missing %q in:\n%s", want, got)
		}
	}
}

func TestFootprintModeResolution(t *testing.T) {
	t.Setenv("ARTEX_FOOTPRINT", "")
	footprintMode.Store(nil)
	t.Cleanup(func() { footprintMode.Store(nil); SetFootprintMode(FootprintLeave) })

	if got := CurrentFootprint(); got != FootprintLeave {
		t.Fatalf("with no env and no setting: %q, want leave", got)
	}
	t.Setenv("ARTEX_FOOTPRINT", " CLEAN ")
	if got := FootprintFromEnv(); got != FootprintClean {
		t.Fatalf("ARTEX_FOOTPRINT=CLEAN: %q, want clean", got)
	}
	t.Setenv("ARTEX_FOOTPRINT", "loud")
	if got := FootprintFromEnv(); got != FootprintLeave {
		t.Fatalf("ARTEX_FOOTPRINT=loud: %q, want leave", got)
	}
	if mode, ok := SetFootprintMode(" Clean "); !ok || mode != FootprintClean || CurrentFootprint() != FootprintClean {
		t.Fatalf("SetFootprintMode(clean) = (%q, %v), current %q", mode, ok, CurrentFootprint())
	}
	if _, ok := SetFootprintMode("loud"); ok || CurrentFootprint() != FootprintClean {
		t.Fatalf("SetFootprintMode(loud) changed the mode to %q", CurrentFootprint())
	}
}

func TestPromptBuildersFootprintBlock(t *testing.T) {
	builders := map[string]func() string{
		"planner": func() string { return plannerSystem("goal", "/data", "/work") },
		"worker":  func() string { return workerSystem("", "", "/data", "/run") },
		"pentest": func() string { return chatSystem("pentest", "/data", "/work") },
		"chat":    func() string { return chatSystem("assistant", "/data", "/work") },
	}
	orchestrators := map[string]func() string{
		"mainagent": func() string { return mainAgentSystem("goal", "/data", "/work") },
		"auto":      func() string { return chatSystem("auto", "/data", "/work") },
	}
	t.Setenv("ARTEX_FOOTPRINT", "clean")
	SetFootprintMode(FootprintLeave)
	t.Cleanup(func() { SetFootprintMode(FootprintLeave) })
	for name, build := range builders {
		if got := build(); strings.Contains(got, footprintHeader) {
			t.Errorf("%s with footprint leave contains the footprint block", name)
		}
	}
	SetFootprintMode(FootprintClean)
	for name, build := range builders {
		if got := build(); !strings.Contains(got, footprintHeader+"clean.") {
			t.Errorf("%s with footprint clean is missing the footprint block", name)
		}
	}
	for name, build := range orchestrators {
		if got := build(); strings.Contains(got, footprintHeader) {
			t.Errorf("orchestrator %s should not receive the footprint block", name)
		}
	}
}
