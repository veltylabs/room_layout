package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// ownOccupantID devuelve el occupant_id del usuario que llama cuando usa el módulo en SeesOwnRecords (D16).
// Con cualquier otro uso devuelve ("", false, nil): sin restricción de propios. En SeesOwnRecords sin ocupante
// vinculado devuelve ("", true, nil) para fallar cerrado.
func (m *Module) ownOccupantID(a crud.CurrentUser) (occupantID string, restricted bool, err error) {
	if a.Use != model.SeesOwnRecords {
		return "", false, nil
	}
	if m.deps.OccupantByUser == nil || a.UserID == "" {
		return "", true, nil
	}
	id, _, _, found, err := m.deps.OccupantByUser.StaffByUser(m.tenantID, a.UserID)
	if err != nil {
		return "", true, err
	}
	if !found {
		return "", true, nil
	}
	return id, true, nil
}

// checkOwnShift rechaza crear, cambiar o borrar un turno ajeno cuando el usuario usa el módulo en SeesOwnRecords (D16).
func (m *Module) checkOwnShift(a crud.CurrentUser, occupantID string) error {
	own, restricted, err := m.ownOccupantID(a)
	if err != nil {
		return err
	}
	if !restricted {
		return nil
	}
	if own == "" || occupantID != own {
		return ErrNotOwnShift
	}
	return nil
}

// ownRoomIDs devuelve los ids de espacios donde occupantID tiene al menos un turno activo.
func (m *Module) ownRoomIDs(occupantID string) ([]string, error) {
	if occupantID == "" {
		return nil, nil
	}
	var ids []string
	err := m.store.ReadAll(func() model.Model { return &RoomShift{} }, crud.Query{
		Conditions: []storage.Condition{
			storage.Eq(RoomShift_.OccupantId, occupantID),
			storage.Eq(RoomShift_.IsActive, true),
		},
	}, func(row model.Model) {
		sh := row.(*RoomShift)
		if !containsString(ids, sh.RoomId) {
			ids = append(ids, sh.RoomId)
		}
	})
	return ids, err
}
