package roomlayout

import "webtyp.com/time"

// Bloques del día que muestra el mapa de ocupación: cada espacio se ve por semana en mañana y tarde. Un turno ocupa un
// bloque si se cruza con él. Con HoursReader salen del horario de la clínica (D9): mañana = apertura → 13:00,
// tarde = 14:00 → cierre; sin horario, 09–13 y 14–18.
//
// Ejemplo: if s.StartMin < roomlayout.MorningEndMin && s.EndMin > roomlayout.MorningStartMin { … }
const (
	MorningStartMin   = 9 * 60
	MorningEndMin     = 13 * 60
	AfternoonStartMin = 14 * 60
	AfternoonEndMin   = 18 * 60
)

const daySeconds = 24 * 60 * 60

// DayBlocks devuelve los bloques de mañana y tarde para un día de la semana (1=Lunes..6=Sábado) según el horario de la
// clínica (D9). Sin HoursReader devuelve el horario por defecto (09–13 y 14–18, abierto).
func DayBlocks(hours HoursReader, zone time.Zone, now time.Nano, weekday int) (mStart, mEnd, aStart, aEnd int64, open bool, err error) {
	if hours == nil {
		if weekday == 0 {
			return 0, 0, 0, 0, false, nil
		}
		return MorningStartMin, MorningEndMin, AfternoonStartMin, AfternoonEndMin, true, nil
	}
	today, err := time.ParseDateUTC(zone.Date(now.Unix()))
	if err != nil {
		return 0, 0, 0, 0, false, err
	}
	todayWD := int(time.WeekdayUTC(today)) // 0=Dom..6=Sáb
	delta := (weekday - todayWD + 7) % 7
	target := today + time.Unix(delta*daySeconds)
	lim, err := hours.DayLimits(target)
	if err != nil {
		return 0, 0, 0, 0, false, err
	}
	if !lim.Open {
		return 0, 0, 0, 0, false, nil
	}
	openMin := int64(lim.OpenMin)
	closeMin := int64(lim.CloseMin)
	mStart, mEnd = openMin, MorningEndMin
	if closeMin < mEnd {
		mEnd = closeMin
	}
	if mStart >= mEnd {
		mStart, mEnd = 0, 0
	}
	aStart, aEnd = AfternoonStartMin, closeMin
	if openMin > aStart {
		aStart = openMin
	}
	if aStart >= aEnd {
		aStart, aEnd = 0, 0
	}
	return mStart, mEnd, aStart, aEnd, true, nil
}
