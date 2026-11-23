package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// fakeAreas es el doble de Deps.Areas: la especialidad de cada ocupante.
type fakeAreas struct{}

func (fakeAreas) OccupantAreas(tenantID string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{{Key: "occ1", Value: "Traumatología"}}, nil
}

// La lista de profesionales del mapa se filtra por área: occupant_option trae el área de cada ocupante cuando la app
// entrega el lector de áreas; sin él, el área queda vacía.
func TestOccupantOption_CarriesTheArea(t *testing.T) {
	env := newTestEnv("tenantA")
	env.mod = roomlayoutWithAreas(t, env)
	var opts roomlayout.OccupantOptionList
	if err := call("u1", nil, env.mod, "occupant_option", model.Read, &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.OccupantOption{}}, &opts); err != nil {
		t.Fatal(err)
	}
	var occ1, occ2 string
	for _, o := range opts {
		switch o.Id {
		case "occ1":
			occ1 = o.Area
		case "occ2":
			occ2 = o.Area
		}
	}
	if occ1 != "Traumatología" || occ2 != "" {
		t.Fatalf("areas: occ1=%q occ2=%q, want Traumatología and empty", occ1, occ2)
	}
}
