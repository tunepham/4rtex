package server

import (
	"log"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

// startupFootprint applies the target footprint at startup: the stored footprint
// setting when it is valid, else ARTEX_FOOTPRINT. The mode is read at each
// prompt build, so no agent rebuild is needed.
func startupFootprint(pg *db.DB) string {
	v, ok, err := pg.GetSetting(settingFootprint)
	if err != nil {
		log.Printf("[footprint] read %s setting: %v; using ARTEX_FOOTPRINT", settingFootprint, err)
	}
	if ok {
		if mode, valid := agent.SetFootprintMode(v); valid {
			log.Printf("[footprint] target footprint active: %s", mode)
			return mode
		}
		log.Printf("[footprint] stored %s=%q is not leave or clean; using ARTEX_FOOTPRINT", settingFootprint, v)
	}
	mode, _ := agent.SetFootprintMode(agent.FootprintFromEnv())
	log.Printf("[footprint] target footprint active: %s", mode)
	return mode
}
