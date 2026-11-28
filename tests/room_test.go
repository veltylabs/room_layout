package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/model"
)

func TestRoom_DuplicateNamePerTenant(t *testing.T) {
	env := newTestEnv("tenantA")
	f, err := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantA", Name: "Piso 1"})
	if err != nil {
		t.Fatalf("SaveFloor failed: %v", err)
	}
	r1, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "Dental 1", IsActive: true})
	if err != nil {
		t.Fatalf("SaveRoom r1 failed: %v", err)
	}
	_, err = env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantA", FloorId: f.Id, Name: "dental 1", IsActive: true})
	if model.KindOf(err) != model.ErrorConflict {
		t.Fatalf("expected ErrNameAlreadyExists, got %v", err)
	}
	fB, _ := env.mod.SaveFloor(roomlayout.Floor{TenantId: "tenantB", Name: "Piso 1"})
	if _, err := env.mod.SaveRoom(roomlayout.Room{TenantId: "tenantB", FloorId: fB.Id, Name: "Dental 1", IsActive: true}); err != nil {
		t.Fatalf("same name in another tenant must be allowed: %v", err)
	}
	r1.Notes = "updated"
	if _, err := env.mod.SaveRoom(r1); err != nil {
		t.Fatalf("saving a space with its own name must succeed: %v", err)
	}
}

func TestRoom_DeleteEmptySpace(t *testing.T) {
	env := newTestEnv("tenantA")
	r := roomOf(t, env, "R1")
	err := call("u1", nil, env.mod, "room_space", model.Delete, &crud.DeleteArgs{IDs: []string{r.Id}}, nil)
	if err != nil {
		t.Fatalf("an empty space must be deleted, got: %v", err)
	}
	if _, err := env.mod.GetRoom("tenantA", r.Id); model.KindOf(err) != model.ErrorNotFound {
		t.Fatalf("expected the space gone, got: %v", err)
	}
}

func TestRoom_DeleteInUseOffersDeactivate(t *testing.T) {
	env := newTestEnv("tenantA")
	r := roomOf(t, env, "R1")
	if _, err := env.mod.SaveRoomArtifact(roomlayout.RoomArtifact{TenantId: "tenantA", RoomId: r.Id, Kind: roomlayout.ArtifactPC, Cell: "1,1", Status: roomlayout.ArtifactStatusOk}); err != nil {
		t.Fatal(err)
	}
	err := call("u1", nil, env.mod, "room_space", model.Delete, &crud.DeleteArgs{IDs: []string{r.Id}}, nil)
	if model.KindOf(err) != model.ErrorConflict {
		t.Fatalf("expected ErrRoomInUse (conflict), got: %v", err)
	}
	if err := env.mod.DeleteRoom("tenantA", r.Id); err != roomlayout.ErrRoomInUse {
		t.Fatalf("expected ErrRoomInUse from DeleteRoom, got: %v", err)
	}
}

func TestArtifact_LeasedIsSaved(t *testing.T) {
	env := newTestEnv("tenantA")
	r := roomOf(t, env, "R1")
	a, err := env.mod.SaveRoomArtifact(roomlayout.RoomArtifact{TenantId: "tenantA", RoomId: r.Id, Kind: roomlayout.ArtifactPC, Cell: "1,1", Status: roomlayout.ArtifactStatusOk, Leased: true})
	if err != nil {
		t.Fatal(err)
	}
	list, err := env.mod.ListRoomArtifacts("tenantA", r.Id)
	if err != nil || len(list) != 1 || !list[0].Leased || list[0].Id != a.Id {
		t.Fatalf("expected one leased artifact, got %+v (%v)", list, err)
	}
}
