package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/model"
)

// El PC habilitado de cada profesional sale de su asignación en el mapa: quien tiene turno en un espacio usa el PC
// que está en ese espacio (artefacto con device_id), y no el de otro espacio (D5, ROOM_MAP_MASTER_PLAN).
func TestUsesDevice_FromShiftAndArtifact(t *testing.T) {
	env := newTestEnv("tenantA")
	box2 := roomOf(t, env, "B2")
	box3 := roomOf(t, env, "B3")
	if err := env.mod.SetRoomCategories("tenantA", box2.Id, []string{"cat1"}); err != nil {
		t.Fatal(err)
	}
	for _, a := range []roomlayout.RoomArtifact{
		{TenantId: "tenantA", RoomId: box2.Id, Kind: roomlayout.ArtifactPC, Code: "PC-01", Cell: "B2", Status: roomlayout.ArtifactStatusOk, DeviceId: "pc-box2"},
		{TenantId: "tenantA", RoomId: box3.Id, Kind: roomlayout.ArtifactPC, Code: "PC-02", Cell: "B5", Status: roomlayout.ArtifactStatusOk, DeviceId: "pc-box3"},
	} {
		if _, err := env.mod.SaveRoomArtifact(a); err != nil {
			t.Fatal(err)
		}
	}
	err := call("u1", nil, env.mod, "room_shift", model.Create, &crud.CreateArgs{Records: []model.Model{&roomlayout.RoomShift{
		RoomId: box2.Id, CategoryId: "cat1", OccupantId: "occ1", DayOfWeek: 1, StartMin: 540, EndMin: 780,
	}}}, nil)
	if err != nil {
		t.Fatalf("shift: %v", err)
	}

	cases := []struct {
		occupant, device string
		want             bool
	}{
		{"occ1", "pc-box2", true},  // trabaja en el Box 2: su PC
		{"occ1", "pc-box3", false}, // otro box
		{"occ2", "pc-box2", false}, // sin turno en el Box 2
	}
	for _, c := range cases {
		got, err := env.mod.UsesDevice("tenantA", c.occupant, c.device)
		if err != nil || got != c.want {
			t.Errorf("UsesDevice(%s, %s) = %v %v, want %v", c.occupant, c.device, got, err, c.want)
		}
	}
}
