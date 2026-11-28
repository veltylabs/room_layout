package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
)

// Read es la regla de negocio de leer occupant_option: los ocupantes que entrega el lector de ocupantes de la app, con
// su área si la app entrega el lector de áreas.
func (p *OccupantOption) Read(a crud.CurrentUser, filter *OccupantOption, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	own, restricted, err := m.ownOccupantID(a)
	if err != nil {
		return nil, err
	}
	opts, err := m.deps.Occupants.OccupantOptions(m.tenantID)
	if err != nil {
		return nil, err
	}
	var areas []fmt.KeyValue
	if m.deps.Areas != nil {
		if areas, err = m.deps.Areas.OccupantAreas(m.tenantID); err != nil {
			return nil, err
		}
	}
	list := OccupantOptionList{}
	for _, kv := range opts {
		if restricted && (own == "" || kv.Key != own) {
			continue
		}
		o := &OccupantOption{Id: kv.Key, Label: kv.Value}
		for _, a := range areas {
			if a.Key == kv.Key {
				o.Area = a.Value
				break
			}
		}
		list = append(list, o)
	}
	return &list, nil
}
