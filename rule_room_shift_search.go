package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search es la regla de negocio de leer room_shift: con room_id en el filtro, solo los turnos de esa sala; en
// SeesOwnRecords, además solo los turnos del propio ocupante (D16).
func (p *RoomShift) Search(a crud.CurrentUser, filter *RoomShift, m *Module) ([]storage.Condition, error) {
	var conds []storage.Condition
	if filter.RoomId != "" {
		conds = append(conds, storage.Eq(RoomShift_.RoomId, filter.RoomId))
	}
	own, restricted, err := m.ownOccupantID(a)
	if err != nil {
		return nil, err
	}
	if restricted {
		if own == "" {
			return []storage.Condition{storage.Eq(RoomShift_.Id, "")}, nil
		}
		conds = append(conds, storage.Eq(RoomShift_.OccupantId, own))
	}
	return conds, nil
}
