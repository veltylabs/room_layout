package tests

import (
	"testing"

	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// fakeDevices es el doble de Deps.Devices: los equipos de red de la app.
type fakeDevices struct{}

func (fakeDevices) DeviceOptions(tenantID string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{{Key: "pc-box2", Value: "PC Box 2"}}, nil
}

// Al tocar un PC en el mapa se elige su equipo de red: device_option entrega los equipos que da la app, y el artefacto
// guarda el elegido (device_id). Sin lector de equipos, la lista está vacía.
func TestDeviceOption_ChooseTheNetworkDeviceOfAPC(t *testing.T) {
	env := newTestEnvWith("tenantA", fakeDevices{})
	var opts roomlayout.DeviceOptionList
	if err := call("u1", nil, env.mod, "device_option", model.Read, &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.DeviceOption{}}, &opts); err != nil {
		t.Fatal(err)
	}
	if len(opts) != 1 || opts[0].Id != "pc-box2" || opts[0].Label != "PC Box 2" {
		t.Fatalf("device_option = %+v, want the app's PC Box 2", opts)
	}

	box := roomOf(t, env, "B2")
	saved, err := env.mod.SaveRoomArtifact(roomlayout.RoomArtifact{TenantId: "tenantA", RoomId: box.Id, Kind: roomlayout.ArtifactPC, Code: "PC-01", Cell: "B2", Status: roomlayout.ArtifactStatusOk})
	if err != nil {
		t.Fatal(err)
	}
	saved.DeviceId = "pc-box2"
	if _, err := env.mod.SaveRoomArtifact(saved); err != nil {
		t.Fatal(err)
	}
	arts, err := env.mod.ListRoomArtifacts("tenantA", box.Id)
	if err != nil || len(arts) != 1 || arts[0].DeviceId != "pc-box2" {
		t.Fatalf("artifact device_id after linking: %+v %v", arts, err)
	}

	var none roomlayout.DeviceOptionList
	if err := call("u1", nil, newTestEnv("tenantA").mod, "device_option", model.Read, &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.DeviceOption{}}, &none); err != nil || len(none) != 0 {
		t.Fatalf("without a device reader: %+v %v, want an empty list", none, err)
	}
}
