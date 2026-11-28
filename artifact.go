package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Tipos de artefacto: lo que se ubica en un espacio del mapa. Un tipo nuevo es un valor nuevo, sin tablas nuevas;
// lo propio de cada tipo vive en el módulo dueño y aquí solo queda su id blando (device_id para los que tienen red).
//
// Ejemplo: a := roomlayout.RoomArtifact{Kind: roomlayout.ArtifactPC, DeviceId: deviceID}
const (
	ArtifactAgenda  = "agenda"
	ArtifactPC      = "pc"
	ArtifactPrinter = "printer"
	ArtifactGastro  = "gastro"
	ArtifactChair   = "chair"
	ArtifactECG     = "ecg"
	ArtifactMonitor = "monitor"
	ArtifactSupply  = "supply"
)

// KindHasNetwork responde si un tipo de artefacto es un equipo de red (tiene IP en device_manager): un PC o una
// impresora. Solo esos se vinculan a su equipo de red, y solo un PC vinculado habilita la entrada de quien trabaja ahí.
//
// Ejemplo: if roomlayout.KindHasNetwork(a.Kind) { … }
func KindHasNetwork(kind string) bool {
	return kind == ArtifactPC || kind == ArtifactPrinter
}

// Estados de un artefacto: operativo, con aviso (naranja) o crítico (rojo).
const (
	ArtifactStatusOk   = "ok"
	ArtifactStatusWarn = "warn"
	ArtifactStatusCrit = "crit"
)

// artifactColumns son las columnas que guarda una edición de un artefacto (todo menos id y tenant).
var artifactColumns = []string{RoomArtifact_.RoomId, RoomArtifact_.Kind, RoomArtifact_.Cell, RoomArtifact_.Status,
	RoomArtifact_.Reason, RoomArtifact_.NextMaintenance, RoomArtifact_.Items, RoomArtifact_.DeviceId, RoomArtifact_.Leased}

// SaveRoomArtifact guarda o actualiza un artefacto ubicado en el mapa de una sala.
//
// Ejemplo: artifact, err := m.SaveRoomArtifact(artifact)
func (m *Module) SaveRoomArtifact(a RoomArtifact) (RoomArtifact, error) {
	store, err := m.storeFor(a.TenantId)
	if err != nil {
		return RoomArtifact{}, err
	}
	isNew := a.Id == ""
	if isNew {
		a.Id = m.deps.IDs.NewID()
	}
	if err := model.ValidateFields(byte(model.Create), &a); err != nil {
		return RoomArtifact{}, err
	}
	err = store.Atomic(func(tx crud.Tx) error {
		if isNew {
			return tx.Create(&a)
		}
		return tx.UpdateFields(&a, a.Id, artifactColumns)
	})
	if err != nil {
		return RoomArtifact{}, err
	}
	return a, nil
}

// ListRoomArtifacts responde los artefactos de un tenant (opcionalmente filtrados por sala).
//
// Ejemplo: list, err := m.ListRoomArtifacts(tenantID, roomID)
func (m *Module) ListRoomArtifacts(tenantID string, roomID string) ([]RoomArtifact, error) {
	store, err := m.storeFor(tenantID)
	if err != nil {
		return nil, err
	}
	var conds []storage.Condition
	if roomID != "" {
		conds = append(conds, storage.Eq(RoomArtifact_.RoomId, roomID))
	}
	rows, err := allRows(store, func() model.Model { return &RoomArtifact{} }, conds...)
	if err != nil {
		return nil, err
	}
	var res []RoomArtifact
	for _, r := range rows {
		res = append(res, *r.(*RoomArtifact))
	}
	return res, nil
}

// DeleteRoomArtifact elimina un artefacto de una sala por su id.
//
// Ejemplo: err := m.DeleteRoomArtifact(tenantID, id)
func (m *Module) DeleteRoomArtifact(tenantID, id string) error {
	store, err := m.storeFor(tenantID)
	if err != nil {
		return err
	}
	if id == "" {
		return ErrNotFound
	}
	return store.Delete(&RoomArtifact{}, id)
}

// UsesDevice responde si el ocupante tiene un turno activo en un espacio donde está el equipo de red deviceID (un
// artefacto del mapa con ese device_id). Es de donde sale el PC habilitado de cada profesional: su asignación en el
// mapa de ocupación, sin otra lista. Cualquier turno activo cuenta (semanal o con fecha): un cambio de día no deja a
// nadie afuera.
//
// Ejemplo: ok, err := m.UsesDevice(tenantID, staffID, deviceID)
func (m *Module) UsesDevice(tenantID, occupantID, deviceID string) (bool, error) {
	if occupantID == "" || deviceID == "" {
		return false, nil
	}
	store, err := m.storeFor(tenantID)
	if err != nil {
		return false, err
	}
	arts, err := allRows(store, func() model.Model { return &RoomArtifact{} }, storage.Eq(RoomArtifact_.DeviceId, deviceID))
	if err != nil {
		return false, err
	}
	for _, a := range arts {
		shifts, err := allRows(store, func() model.Model { return &RoomShift{} },
			storage.Eq(RoomShift_.RoomId, a.(*RoomArtifact).RoomId),
			storage.Eq(RoomShift_.OccupantId, occupantID),
			storage.Eq(RoomShift_.IsActive, true))
		if err != nil {
			return false, err
		}
		if len(shifts) > 0 {
			return true, nil
		}
	}
	return false, nil
}
