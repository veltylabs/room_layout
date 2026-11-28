package roomlayout

import (
	"webtyp.com/fmt"
	"webtyp.com/time"
)

type CategoryReader interface {
	CategoryOptions(tenantID string) ([]fmt.KeyValue, error)
}

type OccupantReader interface {
	OccupantOptions(tenantID string) ([]fmt.KeyValue, error)
}

// HoursReader es la parte de business_calendar que este módulo usa: si la clínica abre ese día y entre qué minutos.
// Ejemplo: lim, err := h.DayLimits(date)
type HoursReader interface {
	DayLimits(date time.Unix) (time.DayLimits, error)
}

// DeviceReader entrega los equipos de red para elegir al tocar un PC en el mapa: {id, nombre}. Con el equipo elegido
// (RoomArtifact.device_id), quien tiene turno en ese espacio puede entrar desde ese PC. La app conecta device_manager.
//
// Ejemplo: opts, err := devices.DeviceOptions(tenantID)
type DeviceReader interface {
	DeviceOptions(tenantID string) ([]fmt.KeyValue, error)
}

// OccupantAreaReader entrega el área de cada ocupante ({id, área}: la especialidad de un profesional). Con ella el
// mapa filtra a los profesionales por área. Es opcional: sin ella la lista no muestra área. La app conecta
// staff_manager.
//
// Ejemplo: areas, err := r.OccupantAreas(tenantID)
type OccupantAreaReader interface {
	OccupantAreas(tenantID string) ([]fmt.KeyValue, error)
}

// OccupantByUserReader encuentra el ocupante (profesional) asociado a una cuenta de usuario, para que con
// model.SeesOwnRecords vea solo sus espacios y gestione solo sus propios turnos (D16). Es opcional; la app conecta
// staff_manager (que implementa StaffByUser).
//
// Ejemplo: occID, _, _, ok, err := r.StaffByUser(tenantID, userID)
type OccupantByUserReader interface {
	StaffByUser(tenantID, userID string) (occupantID, name, area string, found bool, err error)
}
