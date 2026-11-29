//go:build browser

package tests

import (
	"testing"

	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

type mockCaller struct{}

func (c *mockCaller) Call(op router.Operation, args model.Encodable, res model.Decodable, cb func(error)) {
	if cb != nil {
		cb(nil)
	}
}

func (c *mockCaller) Dispatch(op router.Operation, args model.Encodable) {}

var _ router.Caller = (*mockCaller)(nil)

func TestUI_Screens(t *testing.T) {
	fake := view.NewRecords().Caller(&mockCaller{})
	screens := ui.Screens(view.BrowserDeps{Caller: fake}, ui.Steps{})
	if len(screens) != 1 {
		t.Fatalf("len(screens) = %d, want 1", len(screens))
	}
	// Una sola pantalla, «Ocupación»: pisos, espacios y equipamiento se configuran en el mismo mapa, sin listas
	// aparte en el menú.
	occ := screens[0]
	if err := occ.Validate(); err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	if occ.ID != ui.OccupancyID || occ.PrimaryCard == nil || occ.Help == "" || len(occ.Children) != 0 {
		t.Fatalf("want the «Occupancy» leaf (a Main card with Help), got %+v", occ.ID)
	}
}
