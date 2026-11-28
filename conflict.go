package roomlayout

// ShiftConflict son dos turnos activos del mismo espacio que se pisan: el mismo día de la semana (los dos semanales) o la
// misma fecha (los dos con fecha) y horas que se cruzan. Solo ImportShift los crea (D15); el mapa los muestra en rojo.
type ShiftConflict struct {
	RoomId        string
	First, Second RoomShift
}

// ShiftConflicts responde los pares de turnos que se pisan, en el orden de la lista recibida (First antes que Second).
// Un turno semanal y uno con fecha no se comparan: la pantalla no deja crear ese choque y la fecha puede ser la de una
// ocurrencia movida.
//
// Ejemplo: for _, c := range roomlayout.ShiftConflicts(shifts) { … c.RoomId, c.First.OccupantLabel, c.Second.OccupantLabel }
func ShiftConflicts(shifts []RoomShift) []ShiftConflict {
	var out []ShiftConflict
	for i := 0; i < len(shifts); i++ {
		a := shifts[i]
		if !a.IsActive {
			continue
		}
		for j := i + 1; j < len(shifts); j++ {
			b := shifts[j]
			if !b.IsActive || a.RoomId != b.RoomId || a.StartMin >= b.EndMin || b.StartMin >= a.EndMin {
				continue
			}
			sameDay := a.SpecificDate == 0 && b.SpecificDate == 0 && a.DayOfWeek == b.DayOfWeek ||
				a.SpecificDate != 0 && a.SpecificDate == b.SpecificDate
			if sameDay {
				out = append(out, ShiftConflict{RoomId: a.RoomId, First: a, Second: b})
			}
		}
	}
	return out
}
