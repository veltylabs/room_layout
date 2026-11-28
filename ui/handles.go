package ui

import "webtyp.com/fmt"

// Nombres estables de los controles del mapa (atributo name) y la clase de su tablero: con ellos una historia de
// usuario (stories) toca la pantalla como una persona, sin depender del texto ni del orden de los elementos.
const (
	ButtonConfigureMap = "room-configure-map"   // «⚙ Configurar mapa» en «Operación»
	ButtonAddFloor     = "room-add-floor"       // «+ Agregar piso» en «Planta»
	ButtonAssignShift  = "room-assign-shift"    // «+ Asignar profesional» del espacio elegido en «Operación»
	ButtonAddOccupant  = "room-add-occupant"    // «+ Agregar profesional» del panel de profesionales
	ButtonSaveAssign    = "room-save-assignment" // «Guardar» del diálogo de asignar
	ButtonRemoveShift   = "room-remove-shift"    // «✕» para quitar un turno del espacio en «Operación»
	ButtonEditShift     = "room-edit-shift"      // «Mover» para reubicar o ajustar un turno en «Operación»
	ButtonSaveEditShift = "room-save-edit-shift" // «Guardar» del diálogo de mover/ajustar turno
	ButtonEditSpace     = "room-edit-space"      // acceso directo a «Espacios» desde el detalle de una sala
	ButtonBackToSummary = "room-back-summary"    // «←» para volver al resumen (Alertas + Profesionales) en «Operación»
	FieldDeviceID       = "device_id"            // «Equipo de red» del equipo elegido en «Equipamiento»
	FieldEditShiftRoom  = "edit_shift_room"      // selector de sala destino al mover un turno
	FieldEditShiftDay   = "edit_shift_day"       // selector de día al ajustar un turno
	FieldEditShiftStart = "edit_shift_start"     // hora de inicio al ajustar un turno
	FieldEditShiftEnd   = "edit_shift_end"       // hora de término al ajustar un turno
	buttonPlacePrefix   = "room-place-"          // + tipo de equipo: el botón del catálogo (ButtonPlace)
	buttonRoomPrefix    = "room-space-"          // + nombre del espacio: el espacio en «Operación» (ButtonRoom)
	buttonAlertPrefix   = "room-alert-"          // + nombre del espacio: la alerta de solape en «Alertas» (ButtonAlert)
	buttonSlotPrefix    = "room-slot-"           // + día y bloque: un bloque del diálogo de asignar (ButtonSlot)
)

// ClsBoard es la planta de un piso, en cualquiera de las cuatro etapas: se toca y se arrastra por posición.
var ClsBoard = NameRoomMap.Class(PartBoard)

// ClsArtifact es un equipo dibujado en la planta de «Equipamiento»: aparece cuando el servidor ya lo guardó.
var ClsArtifact = NameRoomMap.Class(PartArtifact)

// ButtonPlace es el nombre del botón del catálogo que elige un tipo de equipo para ubicarlo (ArtifactPC, …).
//
// Ejemplo: admin.FindButton(ui.ButtonPlace(ui.ArtifactPC)).Click()
func ButtonPlace(kind string) string { return buttonPlacePrefix + kind }

// ButtonRoom es el nombre del espacio en la planta de «Operación»: tocarlo muestra su detalle.
//
// Ejemplo: admin.FindButton(ui.ButtonRoom("Box 1")).Click()
func ButtonRoom(name string) string { return buttonRoomPrefix + name }

// ButtonAlert es el nombre del botón de alerta de solape de un espacio en «Alertas»: tocarlo abre esa sala para
// resolver el choque ahí mismo.
//
// Ejemplo: admin.FindButton(ui.ButtonAlert("Box 1")).Click()
func ButtonAlert(roomName string) string { return buttonAlertPrefix + roomName }

// ButtonSlot es el nombre de un bloque del diálogo de asignar: día 1 (lunes) … 6 (sábado), afternoon = tarde.
//
// Ejemplo: admin.FindButton(ui.ButtonSlot(1, false)).Click()   // lunes en la mañana
func ButtonSlot(day int, afternoon bool) string {
	block := "morning"
	if afternoon {
		block = "afternoon"
	}
	return buttonSlotPrefix + fmt.Sprint(day) + "-" + block
}
