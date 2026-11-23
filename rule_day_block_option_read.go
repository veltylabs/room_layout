package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/model"
)

// Read es la regla de negocio de leer day_block_option: devuelve los bloques mañana/tarde de lunes a sábado (D9).
func (p *DayBlockOption) Read(a crud.CurrentUser, filter *DayBlockOption, args crud.ReadArgs, m *Module) (model.ModelSlice, error) {
	list := DayBlockOptionList{}
	for d := 1; d <= 6; d++ {
		ms, me, as, ae, open, err := DayBlocks(m.deps.Hours, m.deps.Zone, m.now(), d)
		if err != nil {
			return nil, err
		}
		list = append(list, &DayBlockOption{
			DayOfWeek:      int64(d),
			MorningStart:   ms,
			MorningEnd:     me,
			AfternoonStart: as,
			AfternoonEnd:   ae,
			IsOpen:         open,
		})
	}
	return &list, nil
}
