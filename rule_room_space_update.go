package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Update es la regla de negocio de actualizar room_space: si cambia el nombre se recorta; si cambia el nombre o se
// reactiva, ningún otro espacio activo puede llamarse igual (D19).
func (next *Room) Update(a crud.CurrentUser, tx crud.Tx, old *Room, fields []string, m *Module) (crud.RuleAnswer, error) {
	if a.Use == model.SeesOwnRecords {
		return crud.RuleAnswer{}, ErrNotOwnShift
	}
	name, active := old.Name, old.IsActive
	if containsString(fields, Room_.Name) {
		trimmedName, err := trimmed(Room_.Name, next.Name)
		if err != nil {
			return crud.RuleAnswer{}, err
		}
		next.Name, name = trimmedName, trimmedName
	}
	if containsString(fields, Room_.IsActive) {
		active = next.IsActive
	}
	if active && (containsString(fields, Room_.Name) || containsString(fields, Room_.IsActive)) {
		if err := checkNameFree(tx, name, old.Id); err != nil {
			return crud.RuleAnswer{}, err
		}
	}
	if err := tx.UpdateFields(&Room{UpdatedAt: m.now()}, old.Id, []string{Room_.UpdatedAt}); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
