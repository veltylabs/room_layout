package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/fmt"
)

// artifactName nombra un equipo del mapa sin código (D20): su tipo y su espacio («Computador · Dental 1») y, si el
// espacio tiene varios del mismo tipo, su número de orden («Computador 2 · Informaciones»). El orden es el de creación
// (los ids nuevos son mayores).
func (r *RootView) artifactName(a ArtifactData) string {
	same, pos := 0, 0
	for _, o := range r.Artifacts {
		if o.RoomID != a.RoomID || o.Kind != a.Kind {
			continue
		}
		same++
		if o.ID < a.ID || o.ID == a.ID {
			pos++
		}
	}
	name := artifactKindLabel(a.Kind)
	if same > 1 {
		name += " " + fmt.Sprint(pos)
	}
	return name + " · " + r.roomName(a.RoomID)
}

// roomName es el nombre de un espacio activo por su id; "" si no está dibujado en el mapa.
func (r *RootView) roomName(roomID string) string {
	for _, rm := range r.Rooms {
		if rm.ID == roomID {
			return rm.Name
		}
	}
	return ""
}

// shiftConflicts son los turnos semanales que se pisan en un mismo espacio (solo los crea una importación, D15).
func (r *RootView) shiftConflicts() []roomlayout.ShiftConflict {
	list := make([]roomlayout.RoomShift, 0, len(r.Shifts))
	for _, sh := range r.Shifts {
		list = append(list, roomlayout.RoomShift{
			Id: sh.ID, RoomId: sh.RoomID, OccupantId: sh.OccupantID, OccupantLabel: sh.OccupantLabel,
			DayOfWeek: int64(sh.DayOfWeek), StartMin: sh.StartMin, EndMin: sh.EndMin, IsActive: true,
		})
	}
	return roomlayout.ShiftConflicts(list)
}

// outOfHoursShifts devuelve los turnos de espacios con agenda clínica que quedaron fuera del horario
// de atención vigente (p. ej. tras recortar apertura/cierre o cerrar un día en business_calendar; D1, D2).
func (r *RootView) outOfHoursShifts() []ShiftData {
	var out []ShiftData
	for _, sh := range r.Shifts {
		var rm *RoomData
		for i := range r.Rooms {
			if r.Rooms[i].ID == sh.RoomID {
				rm = &r.Rooms[i]
				break
			}
		}
		if rm == nil || !r.roomHasAgenda(rm) {
			continue
		}
		b := r.dayBlock(sh.DayOfWeek)
		if !b.IsOpen {
			out = append(out, sh)
			continue
		}
		openMin := b.MorningStart
		closeMin := b.AfternoonEnd
		if closeMin <= openMin {
			closeMin = b.MorningEnd
		}
		if closeMin <= openMin || sh.StartMin < openMin || sh.EndMin > closeMin {
			out = append(out, sh)
		}
	}
	return out
}

// hasConflict dice si el espacio tiene turnos que se pisan o fuera de horario de atención.
func (r *RootView) hasConflict(roomID string) bool {
	for _, c := range r.shiftConflicts() {
		if c.RoomId == roomID {
			return true
		}
	}
	for _, sh := range r.outOfHoursShifts() {
		if sh.RoomID == roomID {
			return true
		}
	}
	return false
}

// shiftInConflict dice si un turno concreto participa en algún choque activo o queda fuera de horario.
func (r *RootView) shiftInConflict(shiftID string) bool {
	for _, c := range r.shiftConflicts() {
		if c.First.Id == shiftID || c.Second.Id == shiftID {
			return true
		}
	}
	for _, sh := range r.outOfHoursShifts() {
		if sh.ID == shiftID {
			return true
		}
	}
	return false
}
