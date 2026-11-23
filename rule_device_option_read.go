package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read es la regla de negocio de leer device_option: los equipos de red que entrega el lector de equipos de la app,
// para elegir cuál es un PC del mapa. Sin lector, la lista está vacía (la app no vincula equipos de red).
func (p *DeviceOption) Read(a crud.CurrentUser, filter *DeviceOption, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	list := DeviceOptionList{}
	if m.deps.Devices == nil {
		return &list, nil
	}
	opts, err := m.deps.Devices.DeviceOptions(m.tenantID)
	if err != nil {
		return nil, err
	}
	for _, kv := range opts {
		list = append(list, &DeviceOption{Id: kv.Key, Label: kv.Value})
	}
	return &list, nil
}
