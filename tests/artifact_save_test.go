package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/crud"
	"webtyp.com/msgtype"
	"webtyp.com/view"
)

// Editar en el mapa algo que ya existe se guarda: agrandar la cuadrícula vuelve a guardar los pisos ya creados. Antes
// el mapa lo mandaba como creación (view.Saver), el servidor lo rechazaba («field written only by the server») y el
// cambio se perdía; lo mismo pasaba al cambiar un espacio o vincular el equipo de red de un PC.
func TestMap_EditingAnExistingRecordIsSaved(t *testing.T) {
	env := newTestEnv("tenantA")
	if _, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1", Position: 1, Cols: 10, Rows: 8, HabitableCells: "1,1,2,1"}); err != nil {
		t.Fatal(err)
	}
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	got := &notices{}
	m.UseNotifier(got)
	m.Init(nil)

	m.ResizeGrid(24, 16)

	stored, err := env.mod.ListFloors("tenantA")
	if err != nil || len(stored) != 1 || stored[0].Cols != 24 || stored[0].Rows != 16 {
		t.Fatalf("stored floor after resize: %+v (err %v), want 24x16", stored, err)
	}
	for _, typ := range got.types {
		if typ == msgtype.Error {
			t.Fatalf("notices: %v, editing an existing floor must not fail", got.types)
		}
	}
}
