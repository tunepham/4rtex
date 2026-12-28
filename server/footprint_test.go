package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

func TestPutSettingsFootprintRejectedBeforeWrite(t *testing.T) {
	prev := agent.CurrentFootprint()
	t.Cleanup(func() { agent.SetFootprintMode(prev) })
	agent.SetFootprintMode(agent.FootprintLeave)

	for _, body := range []string{`{"footprint":"loud"}`, `{"footprint":""}`, `{"footprint":1}`, `{"footprint":"clean\u0000"}`} {
		s, raw := settingsTestServer(t)
		rec := httptest.NewRecorder()
		s.putSettings(rec, httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("PUT %s: status = %d, want 400: %s", body, rec.Code, rec.Body)
		}
		var n int
		if err := raw.QueryRow(`SELECT COUNT(*) FROM settings`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("PUT %s stored %d settings rows", body, n)
		}
		if got := agent.CurrentFootprint(); got != agent.FootprintLeave {
			t.Errorf("PUT %s switched the footprint to %q", body, got)
		}
	}
}

func TestStartupFootprintPrecedence(t *testing.T) {
	prev := agent.CurrentFootprint()
	t.Cleanup(func() { agent.SetFootprintMode(prev) })
	_, raw := settingsTestServer(t)
	pg := &db.DB{DB: raw}

	t.Setenv("ARTEX_FOOTPRINT", "clean")
	if got := startupFootprint(pg); got != agent.FootprintClean {
		t.Fatalf("no setting: %q, want env clean", got)
	}
	if err := pg.SetSetting(settingFootprint, "leave"); err != nil {
		t.Fatal(err)
	}
	if got := startupFootprint(pg); got != agent.FootprintLeave {
		t.Fatalf("stored leave: %q, want leave", got)
	}
	if err := pg.SetSetting(settingFootprint, "loud"); err != nil {
		t.Fatal(err)
	}
	if got := startupFootprint(pg); got != agent.FootprintClean {
		t.Fatalf("stored loud: %q, want env clean", got)
	}
}
