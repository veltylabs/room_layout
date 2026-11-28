package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
)

// importEnv arma un espacio con la categoría cat1 y un turno de «Doctor A» los lunes 09:00–13:00.
func importEnv(t *testing.T) (*testEnv, roomlayout.Room) {
	t.Helper()
	env := newTestEnv("tenantA")
	f, _ := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1"})
	r, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "Dental 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.mod.SaveShift("tenantA", roomlayout.RoomShiftForm{RoomId: r.Id, CategoryId: "cat1", OccupantLabel: "Doctor A",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "09:00", End: "13:00"}); err != nil {
		t.Fatal(err)
	}
	return env, r
}

func TestShift_ImportAcceptsRoomOverlapAndScreenRejectsIt(t *testing.T) {
	env, r := importEnv(t)
	clash := roomlayout.RoomShiftForm{RoomId: r.Id, CategoryId: "cat1", OccupantLabel: "Doctor B",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "10:00", End: "12:00"}
	if _, err := env.mod.SaveShift("tenantA", clash); err != roomlayout.ErrRoomOverlap {
		t.Fatalf("the screen must reject the overlap, got: %v", err)
	}
	if _, err := env.mod.ImportShift("tenantA", clash); err != nil {
		t.Fatalf("the import must accept the overlap, got: %v", err)
	}
	shifts, err := env.mod.ListRoomShifts("tenantA", r.Id)
	if err != nil {
		t.Fatal(err)
	}
	conflicts := roomlayout.ShiftConflicts(shifts)
	if len(conflicts) != 1 || conflicts[0].RoomId != r.Id ||
		conflicts[0].First.OccupantLabel != "Doctor A" || conflicts[0].Second.OccupantLabel != "Doctor B" {
		t.Fatalf("expected 1 conflict Doctor A / Doctor B, got %+v", conflicts)
	}
}

func TestShift_ImportStillRejectsOccupantOverlap(t *testing.T) {
	env, r := importEnv(t)
	f, _ := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 2"})
	other, _ := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "Dental 2", IsActive: true})
	_ = r
	if _, err := env.mod.ImportShift("tenantA", roomlayout.RoomShiftForm{RoomId: other.Id, CategoryId: "cat1", OccupantId: "occ1",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "09:00", End: "10:00"}); err != nil {
		t.Fatal(err)
	}
	_, err := env.mod.ImportShift("tenantA", roomlayout.RoomShiftForm{RoomId: r.Id, CategoryId: "cat1", OccupantId: "occ1",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "09:30", End: "11:00"})
	if err != roomlayout.ErrOccupantOverlap {
		t.Fatalf("one person cannot be in two places, expected ErrOccupantOverlap, got: %v", err)
	}
}

func TestShiftConflicts_OnlySameRoomSameDayOverlapping(t *testing.T) {
	list := []roomlayout.RoomShift{
		{Id: "a", RoomId: "r1", DayOfWeek: 1, StartMin: 540, EndMin: 780, IsActive: true},
		{Id: "b", RoomId: "r1", DayOfWeek: 1, StartMin: 780, EndMin: 900, IsActive: true},  // contiguo: no choca
		{Id: "c", RoomId: "r1", DayOfWeek: 2, StartMin: 540, EndMin: 780, IsActive: true},  // otro día
		{Id: "d", RoomId: "r2", DayOfWeek: 1, StartMin: 540, EndMin: 780, IsActive: true},  // otro espacio
		{Id: "e", RoomId: "r1", DayOfWeek: 1, StartMin: 600, EndMin: 660, IsActive: false}, // inactivo
		{Id: "f", RoomId: "r1", DayOfWeek: 1, StartMin: 700, EndMin: 800, IsActive: true},  // choca con a y b
	}
	got := roomlayout.ShiftConflicts(list)
	if len(got) != 2 || got[0].First.Id != "a" || got[0].Second.Id != "f" || got[1].First.Id != "b" || got[1].Second.Id != "f" {
		t.Fatalf("expected conflicts a/f and b/f, got %+v", got)
	}
}
