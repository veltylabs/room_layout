package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
)

type fakeOccupantByUser struct {
	userToOcc []struct{ user, occ string }
}

func (f fakeOccupantByUser) StaffByUser(_, userID string) (string, string, string, bool, error) {
	for _, p := range f.userToOcc {
		if p.user == userID {
			return p.occ, "", "", true, nil
		}
	}
	return "", "", "", false, nil
}

func newOwnRecordsModule(t *testing.T, links fakeOccupantByUser) (*roomlayout.Module, string, string, string, string) {
	t.Helper()
	db := orm.New(mem.New())
	zone, _ := time.LoadZone("America/Santiago")
	mod, err := roomlayout.New(db, roomlayout.Deps{
		IDs:            &simpleIDs{},
		Categories:     newFakeCategories(),
		Occupants:      newFakeOccupants(),
		OccupantByUser: links,
		Hours:          newFakeHours(),
		TenantID:       "t1",
		Zone:           zone,
	})
	if err != nil {
		t.Fatal(err)
	}
	floor, err := mod.SaveFloor(roomlayout.Floor{TenantId: "t1", Name: "Piso 1"})
	if err != nil {
		t.Fatal(err)
	}
	box1, err := mod.SaveRoom(roomlayout.Room{TenantId: "t1", FloorId: floor.Id, Name: "Box 1", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	box2, err := mod.SaveRoom(roomlayout.Room{TenantId: "t1", FloorId: floor.Id, Name: "Box 2", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	sh1, err := mod.SaveShift("t1", roomlayout.RoomShiftForm{
		RoomId: box1.Id, CategoryId: "cat1", OccupantId: "occ1",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "08:00", End: "12:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	sh2, err := mod.SaveShift("t1", roomlayout.RoomShiftForm{
		RoomId: box2.Id, CategoryId: "cat1", OccupantId: "occ2",
		DayOfWeek: roomlayout.WeekdayMonday, Start: "08:00", End: "12:00",
	})
	if err != nil {
		t.Fatal(err)
	}
	return mod, box1.Id, box2.Id, sh1.Id, sh2.Id
}

func TestOwnRecords_SeesOnlyOwnRoomsAndShifts(t *testing.T) {
	mod, box1ID, _, sh1ID, _ := newOwnRecordsModule(t, fakeOccupantByUser{
		userToOcc: []struct{ user, occ string }{{user: "u-doc1", occ: "occ1"}},
	})
	doc := crud.LoopbackActingAsUse(nil, "u-doc1", model.SeesOwnRecords, nil, mod)

	var rooms roomlayout.RoomList
	var err error
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_space", Action: model.Read}, &crud.ReadArgs{}, &rooms, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 1 || rooms[0].Id != box1ID {
		t.Fatalf("practitioner must see only Box 1 (%s), got %d rooms: %+v", box1ID, len(rooms), rooms)
	}

	var shifts roomlayout.RoomShiftList
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Read}, &crud.ReadArgs{}, &shifts, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	if len(shifts) != 1 || shifts[0].Id != sh1ID {
		t.Fatalf("practitioner must see only own shift (%s), got %d shifts", sh1ID, len(shifts))
	}

	var occs roomlayout.OccupantOptionList
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "occupant_option", Action: model.Read}, &crud.ReadArgs{Filter: &roomlayout.OccupantOption{}}, &occs, func(e error) { err = e })
	if err != nil {
		t.Fatal(err)
	}
	if len(occs) != 1 || occs[0].Id != "occ1" {
		t.Fatalf("practitioner must see only themselves in occupant_option, got %+v", occs)
	}

	// Un usuario sin ocupante vinculado falla cerrado: 0 salas y 0 turnos.
	unlinked := crud.LoopbackActingAsUse(nil, "u-nobody", model.SeesOwnRecords, nil, mod)
	var noRooms roomlayout.RoomList
	unlinked.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_space", Action: model.Read}, &crud.ReadArgs{}, &noRooms, func(e error) { err = e })
	if err != nil || len(noRooms) != 0 {
		t.Fatalf("unlinked user must see 0 rooms, got %d (err=%v)", len(noRooms), err)
	}
}

func TestOwnRecords_WritesOnlyOwnShifts(t *testing.T) {
	mod, box1ID, box2ID, sh1ID, sh2ID := newOwnRecordsModule(t, fakeOccupantByUser{
		userToOcc: []struct{ user, occ string }{{user: "u-doc1", occ: "occ1"}},
	})
	doc := crud.LoopbackActingAsUse(nil, "u-doc1", model.SeesOwnRecords, nil, mod)

	// Puede crear su propio turno.
	var err error
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Create}, &crud.CreateArgs{
		Records: []model.Model{&roomlayout.RoomShift{
			RoomId: box1ID, CategoryId: "cat1", OccupantId: "occ1",
			DayOfWeek: 2, StartMin: 480, EndMin: 720,
		}},
	}, nil, func(e error) { err = e })
	if err != nil {
		t.Fatalf("creating own shift must succeed, got %v", err)
	}

	// No puede crear un turno para otro profesional.
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Create}, &crud.CreateArgs{
		Records: []model.Model{&roomlayout.RoomShift{
			RoomId: box2ID, CategoryId: "cat1", OccupantId: "occ2",
			DayOfWeek: 2, StartMin: 480, EndMin: 720,
		}},
	}, nil, func(e error) { err = e })
	if err == nil {
		t.Fatal("creating another occupant's shift must be refused")
	}

	// Puede actualizar su propio turno.
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Update}, &crud.UpdateArgs{
		IDs: []string{sh1ID}, Fields: []string{roomlayout.RoomShift_.EndMin},
		Record: &roomlayout.RoomShift{EndMin: 780},
	}, nil, func(e error) { err = e })
	if err != nil {
		t.Fatalf("updating own shift must succeed, got %v", err)
	}

	// No puede actualizar ni borrar el turno de otro.
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Update}, &crud.UpdateArgs{
		IDs: []string{sh2ID}, Fields: []string{roomlayout.RoomShift_.EndMin},
		Record: &roomlayout.RoomShift{EndMin: 780},
	}, nil, func(e error) { err = e })
	if err == nil {
		t.Fatal("updating another occupant's shift must be refused")
	}

	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Delete}, &crud.DeleteArgs{
		IDs: []string{sh2ID},
	}, nil, func(e error) { err = e })
	if err == nil {
		t.Fatal("deleting another occupant's shift must be refused")
	}

	// Puede borrar su propio turno.
	doc.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_shift", Action: model.Delete}, &crud.DeleteArgs{
		IDs: []string{sh1ID},
	}, nil, func(e error) { err = e })
	if err != nil {
		t.Fatalf("deleting own shift must succeed, got %v", err)
	}

	// Un manager (WorksWithAllRecords) sigue viendo todas las salas.
	mgr := crud.LoopbackActingAsUse(nil, "u-mgr", model.WorksWithAllRecords, nil, mod)
	var allRooms roomlayout.RoomList
	mgr.Call(router.Operation{Module: roomlayout.ModelName, Entity: "room_space", Action: model.Read}, &crud.ReadArgs{}, &allRooms, func(e error) { err = e })
	if err != nil || len(allRooms) != 2 {
		t.Fatalf("manager must see all 2 rooms, got %d (err=%v)", len(allRooms), err)
	}
}
