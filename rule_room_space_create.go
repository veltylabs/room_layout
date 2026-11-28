package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Create es la regla de negocio de crear room_space: el nombre recortado y, si el espacio nace activo, que ningún otro
// espacio activo se llame igual (D19).
func (p *Room) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if a.Use == model.SeesOwnRecords {
		return crud.RuleAnswer{}, ErrNotOwnShift
	}
	name, err := trimmed(Room_.Name, p.Name)
	if err != nil {
		return crud.RuleAnswer{}, err
	}
	if p.IsActive {
		if err := checkNameFree(tx, name, ""); err != nil {
			return crud.RuleAnswer{}, err
		}
	}
	p.Name = name
	p.UpdatedAt = m.now()
	return crud.ApplyAndPublish(), nil
}
