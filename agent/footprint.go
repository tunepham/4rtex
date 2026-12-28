package agent

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
)

// Footprint modes for target systems. leave is the default and adds no prompt
// text; clean tells every agent that can act on a target to remove what the run
// creates there and restore what it changes.
const (
	FootprintLeave = "leave"
	FootprintClean = "clean"
)

// footprintHeader starts the code-owned footprint block, like noiseProfileHeader.
const footprintHeader = "[Target footprint: "

// footprintMode is the mode SetFootprintMode published last. Before any call it
// is unset and ARTEX_FOOTPRINT is read, as the noise profile does.
var footprintMode atomic.Pointer[string]

// FootprintByName returns the mode name (leave or clean, any case and spacing);
// ok is false for any other name, "" included.
func FootprintByName(name string) (mode string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case FootprintLeave:
		return FootprintLeave, true
	case FootprintClean:
		return FootprintClean, true
	}
	return "", false
}

// FootprintFromEnv returns the mode ARTEX_FOOTPRINT names; unset, unknown or
// invalid is leave.
func FootprintFromEnv() string {
	name := strings.TrimSpace(os.Getenv("ARTEX_FOOTPRINT"))
	if mode, ok := FootprintByName(name); ok {
		return mode
	}
	if name != "" {
		slog.Warn("[footprint] unknown target footprint, using leave", "ARTEX_FOOTPRINT", name)
	}
	return FootprintLeave
}

// CurrentFootprint is the mode active for the next prompt build: the last
// SetFootprintMode value, else ARTEX_FOOTPRINT, else leave.
func CurrentFootprint() string {
	if p := footprintMode.Load(); p != nil {
		return *p
	}
	return FootprintFromEnv()
}

// SetFootprintMode stores a valid mode for the next prompt build. An invalid
// name changes nothing and returns false.
func SetFootprintMode(name string) (mode string, ok bool) {
	mode, ok = FootprintByName(name)
	if !ok {
		return "", false
	}
	footprintMode.Store(&mode)
	return mode, true
}

// footprintBlock returns the code-owned target footprint guidance for the
// current mode, or "" when the mode is leave. Read at each prompt build, so a
// changed setting shows in the next prompt.
func footprintBlock() string { return renderFootprint(CurrentFootprint()) }

// renderFootprint renders the block for one mode. It is pure: tests cover both
// modes without touching the environment.
func renderFootprint(mode string) string {
	m, ok := FootprintByName(mode)
	if !ok || m == FootprintLeave {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s%s. Operator setting, not a target fact.]\n", footprintHeader, m)
	b.WriteString("The operator does not allow traces on the systems you test. Keep the target as you found it:\n")
	b.WriteString("- Prefer passive and read-only checks. Make a change on a target only when the intent needs it to prove the result.\n")
	b.WriteString("- Do not leave behind files, uploads, web shells, accounts, credentials, keys, scheduled jobs, services or configuration changes.\n")
	b.WriteString("- Before you create or change anything on a target, write down in your work directory what it is, where it is, and for a change its original value. Plan the cleanup step together with the change.\n")
	b.WriteString("- As soon as the proof is captured, remove every artifact this run created and restore every value this run changed. Use the access path that made it. Delete only what this run created; never delete or change existing target data, existing accounts or target logs.\n")
	b.WriteString("- Verify the cleanup from the tool output and record the cleanup as a fact. If a removal fails or is impossible, record the failed cleanup as an open side effect; do not hide it.\n")
	b.WriteString("- This rule is about target state only. Keep capturing your own traffic and evidence as usual.\n")
	return b.String()
}
