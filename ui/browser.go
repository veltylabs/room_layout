package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/events"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const entityBusinessHours = "business_hours"

const (
	descOccupancy lang.Text = "Who uses each room and when: place people in their rooms on the floor plans and see how full each one is. «Configure map» draws the floors, rooms and equipment."

	labelOccupancy lang.Text = "Occupancy"
)

// OccupancyID es la identidad de la única pantalla de este módulo en el menú de la app.
// Configurar mapa vive dentro del mismo módulo (acceso desde el FooterButton estándar) para que el usuario nunca tenga
// que salir de su dominio al menú de navegación.
//
// Ejemplo: Screens: []string{roomsui.OccupancyID}
const OccupancyID = ID + ".occupancy"

// iconMap es el ícono de la pantalla de ocupación (geometría en svg.go).
const iconMap = ID + "_map"

// OccupantForm es el alta de un ocupante desde el mapa («+ Agregar profesional»). Este módulo no conoce al personal;
// la app lo implementa con la pantalla del módulo dueño (staff_manager: staffui.NewProfessionalForm) y lo pasa en
// Steps. saved recibe el id y el nombre del ocupante guardado.
type OccupantForm interface {
	Render(saved func(id, name string)) *dom.Element
}

// Steps son las piezas de otros módulos que usa el mapa. NewOccupant puede faltar: sin él no se ofrece agregar
// ocupantes desde el mapa.
type Steps struct {
	NewOccupant OccupantForm
}

// Screens declara la única pantalla «Ocupación» del módulo; el modo «Configurar mapa» se abre dentro del mismo módulo
// desde su FooterButton estándar.
//
// Ejemplo: roomsui.Screens(d, roomsui.Steps{NewOccupant: staffui.NewProfessionalForm(d)})
func Screens(d view.BrowserDeps, steps Steps) []view.Screen {
	occupancy := NewMap(d.Caller)
	occupancy.newOccupant = steps.NewOccupant
	focus := view.NewCardFocus()
	focus.ShowPrimary()
	occupancy.focus = focus
	if d.Notices != nil {
		reloadIfMounted := func(events.Event) {
			if occupancy.VerSig != nil {
				occupancy.reload()
			}
		}
		if topic := crud.EntityChangedTopic(entityBusinessHours); topic != "" {
			d.Notices.Subscribe(topic, reloadIfMounted)
		}
		if topic := crud.EntityChangedTopic((&roomlayout.RoomShift{}).ModelName()); topic != "" {
			d.Notices.Subscribe(topic, reloadIfMounted)
		}
	}
	return []view.Screen{{
		ID:            OccupancyID,
		Label:         labelOccupancy,
		Icon:          iconMap,
		Help:          descOccupancy,
		Permission:    model.ResourceOf(&roomlayout.FloorModel),
		PrimaryCard:   occupancy,
		SecondaryCard: occupancy.SecondaryCard(),
		Focus:         focus,
	}}
}
