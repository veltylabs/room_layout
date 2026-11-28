package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/storage"
)

// Search es la regla de negocio de leer room_space: en SeesOwnRecords el profesional ve solo los espacios donde tiene
// turno activo (D16); con cualquier otro rol ve todos los espacios.
func (p *Room) Search(a crud.CurrentUser, filter *Room, m *Module) ([]storage.Condition, error) {
	own, restricted, err := m.ownOccupantID(a)
	if err != nil {
		return nil, err
	}
	if !restricted {
		return nil, nil
	}
	ids, err := m.ownRoomIDs(own)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []storage.Condition{storage.Eq(Room_.Id, "")}, nil
	}
	vals := make([]any, len(ids))
	for i, id := range ids {
		vals[i] = id
	}
	return []storage.Condition{storage.In(Room_.Id, vals)}, nil
}
