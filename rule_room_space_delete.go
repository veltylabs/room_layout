package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Delete es la regla de negocio de borrar room_space: solo un espacio sin turnos ni equipos (si no, ErrRoomInUse: se
// desactiva); sus categorías habilitadas se borran en la misma transacción (D21). El receptor es la fila guardada.
func (p *Room) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if a.Use == model.SeesOwnRecords {
		return crud.RuleAnswer{}, ErrNotOwnShift
	}
	if err := checkRoomUnused(tx, p.Id); err != nil {
		return crud.RuleAnswer{}, err
	}
	if err := deleteRoomCategories(tx, p.Id); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
