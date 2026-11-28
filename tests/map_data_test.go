package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/view"
)

// El mapa abre con lo que hay en el servidor: pisos con sus celdas, boxes y equipos.
func TestMap_LoadsServerData(t *testing.T) {
	env := newTestEnv("tenantA")
	f, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1", Position: 1, Cols: 20, Rows: 14, HabitableCells: "1,1,2,1"})
	if err != nil {
		t.Fatal(err)
	}
	rm, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "Box 1", RoomType: "box", Cells: "1,1,1,1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.mod.SaveRoomArtifact(roomlayout.RoomArtifact{TenantId: "tenantA", RoomId: rm.Id, Kind: "pc", Cell: "1,1", Status: "ok"}); err != nil {
		t.Fatal(err)
	}

	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	m.Init(nil)

	if len(m.Floors) != 1 || len(m.Floors[0].HabitableCells) != 2 || m.Floors[0].HabitableCells[1] != "2,1" {
		t.Fatalf("floors: %+v", m.Floors)
	}
	if m.Cols != 20 || m.Rows != 14 {
		t.Fatalf("grid: %dx%d, want 20x14", m.Cols, m.Rows)
	}
	if len(m.Rooms) != 1 || len(m.Rooms[0].Cells) != 1 || m.Rooms[0].Cells[0] != "1,1" {
		t.Fatalf("rooms: %+v", m.Rooms)
	}
	if len(m.Artifacts) != 1 || m.Artifacts[0].FloorID != f.Id {
		t.Fatalf("artifacts: %+v", m.Artifacts)
	}
}

// Un piso nuevo queda guardado en el servidor al crearlo, con el id que pone el servidor.
func TestMap_AddFloorIsSaved(t *testing.T) {
	env := newTestEnv("tenantA")
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	notices := &notices{}
	m.UseNotifier(notices)
	m.Init(nil)

	m.AddFloor("Piso 1")

	stored, err := env.mod.ListFloors("tenantA")
	if err != nil || len(stored) != 1 || stored[0].Name != "Piso 1" {
		t.Fatalf("stored floors: %+v (err %v)", stored, err)
	}
	// En un mapa vacío el primer piso nace con cuadrícula: si no, no hay dónde dibujar la planta.
	if stored[0].Cols != int64(ui.DefaultGridCols) || stored[0].Rows != int64(ui.DefaultGridRows) {
		t.Fatalf("first floor grid: %d × %d, want %d × %d", stored[0].Cols, stored[0].Rows, ui.DefaultGridCols, ui.DefaultGridRows)
	}
	if len(m.Floors) != 1 || m.Floors[0].ID != stored[0].Id {
		t.Fatalf("map floors: %+v, want the server's id %q", m.Floors, stored[0].Id)
	}
	if len(notices.types) != 1 || notices.types[0] != msgtype.Success {
		t.Fatalf("notices: %v, want one success from the platform", notices.types)
	}
}

// notices hace de plataforma: guarda el tipo de cada aviso.
type notices struct{ types []msgtype.Type }

func (n *notices) Notify(t msgtype.Type, _ string, _ view.Duration) { n.types = append(n.types, t) }

// Celdas guardadas en un formato que no es el de roomlayout.EncodeArea se avisan como error.
func TestMap_BadCellsAreAnError(t *testing.T) {
	env := newTestEnv("tenantA")
	if _, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1", HabitableCells: "A1,B1"}); err != nil {
		t.Fatal(err)
	}
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	notices := &notices{}
	m.UseNotifier(notices)
	m.Init(nil)

	if len(notices.types) != 1 || notices.types[0] != msgtype.Error {
		t.Fatalf("notices: %v, want one error", notices.types)
	}
}

// La cuadrícula no se achica por debajo de lo dibujado: no cambia, avisa y no guarda nada.
func TestMap_GridNeverHidesWhatIsDrawn(t *testing.T) {
	env := newTestEnv("tenantA")
	if _, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1", Cols: 22, Rows: 38, HabitableCells: "1,1,22,38"}); err != nil {
		t.Fatal(err)
	}
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	notices := &notices{}
	m.UseNotifier(notices)
	m.Init(nil)

	m.ResizeGrid(19, 27)

	stored, _ := env.mod.ListFloors("tenantA")
	if m.Cols != 22 || m.Rows != 38 || stored[0].Cols != 22 || stored[0].Rows != 38 {
		t.Fatalf("grid %dx%d, stored %dx%d; want 22x38 kept", m.Cols, m.Rows, stored[0].Cols, stored[0].Rows)
	}
	if len(notices.types) != 1 || notices.types[0] != msgtype.Warning {
		t.Fatalf("notices: %v, want one warning", notices.types)
	}
}

// El mapa abre con los turnos semanales guardados: son los que llenan la semana de cada espacio (antes la pantalla
// vivía con turnos solo en memoria y no leía ninguno).
func TestMap_LoadsWeeklyShifts(t *testing.T) {
	env := newTestEnv("tenantA")
	r := roomOf(t, env, "B2")
	if err := env.mod.SetRoomCategories("tenantA", r.Id, []string{"cat1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.mod.SaveShift("tenantA", roomlayout.RoomShiftForm{RoomId: r.Id, CategoryId: "cat1", OccupantId: "occ1", DayOfWeek: roomlayout.WeekdayMonday, Start: "09:00", End: "13:00"}); err != nil {
		t.Fatal(err)
	}
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	m.Init(nil)
	if len(m.Shifts) != 1 || m.Shifts[0].RoomID != r.Id || m.Shifts[0].DayOfWeek != 1 || m.Shifts[0].StartMin != roomlayout.MorningStartMin {
		t.Fatalf("map shifts: %+v, want Monday morning in B2", m.Shifts)
	}
}

// Al abrir en Operación, la barra superior se dibuja antes de que vuelvan los datos del servidor; al llegar salas y
// turnos (reload), debe actualizar el porcentaje de ocupación y los bloques libres en lugar de quedar en 0%.
func TestMap_OperationToolbarUpdatesAfterReload(t *testing.T) {
	env := newTestEnv("tenantA")
	r := roomOf(t, env, "B2")
	if err := env.mod.SetRoomCategories("tenantA", r.Id, []string{"cat1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := env.mod.SaveShift("tenantA", roomlayout.RoomShiftForm{RoomId: r.Id, CategoryId: "cat1", OccupantId: "occ1", DayOfWeek: roomlayout.WeekdayMonday, Start: "09:00", End: "13:00"}); err != nil {
		t.Fatal(err)
	}

	real := view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod))
	dc := &deferredCaller{inner: real}
	m := ui.NewMap(dc)
	el := m.Render() // en el navegador Render corre mientras reload() aún espera al servidor
	dc.flush()

	got := el.String()
	if !containsStr(got, "<strong>8%</strong>") || !containsStr(got, "<strong>11</strong>") {
		t.Fatalf("toolbar did not update after reload; want 8%% and 11 free blocks, got HTML:\n%s", got)
	}
}

// deferredCaller simula llamadas RPC asíncronas: encola las respuestas hasta flush().
type deferredCaller struct {
	inner router.Caller
	queue []func()
}

func (d *deferredCaller) Call(op router.Operation, args model.Encodable, res model.Decodable, cb func(error)) {
	d.queue = append(d.queue, func() { d.inner.Call(op, args, res, cb) })
}

func (d *deferredCaller) Dispatch(op router.Operation, args model.Encodable) {
	d.inner.Dispatch(op, args)
}

func (d *deferredCaller) flush() {
	for len(d.queue) > 0 {
		fn := d.queue[0]
		d.queue = d.queue[1:]
		fn()
	}
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Un espacio quitado del mapa (desactivado) no se dibuja ni se cuenta: antes seguía en la lista de «Espacios».
func TestMap_SkipsDeactivatedRooms(t *testing.T) {
	env := newTestEnv("tenantA")
	f, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1", Position: 1, Cols: 10, Rows: 8, HabitableCells: "1,1,4,4"})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"B1", "B2"} {
		if _, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: code, RoomType: "box", Cells: "1,1,1,1", IsActive: true}); err != nil {
			t.Fatal(err)
		}
	}
	rooms, _ := env.mod.ListRooms("tenantA", false)
	if err := env.mod.DeactivateRoom("tenantA", rooms[1].Id); err != nil {
		t.Fatal(err)
	}
	m := ui.NewMap(view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod)))
	m.Init(nil)
	if len(m.Rooms) != 1 {
		t.Fatalf("map rooms: %+v, want only the active one", m.Rooms)
	}
}

// El diálogo «Asignar profesional» guarda los turnos por view.Saver: el turno debe declarar su etiqueta (Item), o
// asignar desde el mapa falla siempre con «row type room_shift has no Item()».
func TestMap_AssignShiftThroughTheScreenSaver(t *testing.T) {
	env := newTestEnv("tenantA")
	f, _ := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1"})
	rm, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "Box 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	caller := view.NewRecords().Caller(crud.LoopbackActingAs(nil, "u1", env.mod))
	saver := view.NewCallerLister(caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomShiftList{} }).(view.Saver)
	var got error
	saver.Save([]model.Model{&roomlayout.RoomShift{RoomId: rm.Id, CategoryId: "cat1", OccupantId: "occ1", DayOfWeek: 1, StartMin: 540, EndMin: 780}},
		func(err error) { got = err })
	if got != nil {
		t.Fatalf("assigning a shift from the map: %v", got)
	}
}
