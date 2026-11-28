package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read es la regla de negocio de leer board_room: el tablero de salas, opcionalmente filtrado por categoría y tipo de artefacto.
func (p *BoardRoom) Read(a crud.CurrentUser, filter *BoardRoom, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	own, restricted, err := m.ownOccupantID(a)
	if err != nil {
		return nil, err
	}
	var ownRooms []string
	if restricted {
		if ownRooms, err = m.ownRoomIDs(own); err != nil {
			return nil, err
		}
		if len(ownRooms) == 0 {
			return &BoardRoomList{}, nil
		}
	}
	board, err := m.ListBoard(m.tenantID, filter.CategoryId, filter.ArtifactKind)
	if err != nil {
		return nil, err
	}
	list := BoardRoomList{}
	for i := range board {
		if restricted && !containsString(ownRooms, board[i].RoomId) {
			continue
		}
		list = append(list, &board[i])
	}
	return &list, nil
}
