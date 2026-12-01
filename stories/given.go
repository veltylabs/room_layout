//go:build !wasm

// Package stories trae las historias de usuario del mapa de ocupación (H-ROOM-<NN>) y lo que las historias de otros
// dominios necesitan de él, hecho por su propia pantalla, como lo haría el administrador. Corre con webtyp.com/apptest.
package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/stepindicator"
	"webtyp.com/components/weekgrid"
)

// Etapas del indicador de pasos de «Configurar mapa», en su orden (D23). «Operación» no es un paso: se vuelve a
// ella con el botón del pie (ui.ButtonBackToSummary).
const (
	stepPlanSpaces = iota
	stepEquipment
)

// firstRoom y secondRoom son los nombres que «Espacios» propone al dibujar los dos primeros boxes.
const (
	firstRoom  = "Box 1"
	secondRoom = "Box 2"
)

// Given es lo que las historias de room_layout necesitan de otros módulos, armado por la app con sus historias.
type Given struct {
	SetUpAdmin        func(ses *apptest.Session)
	AddProfessional   func(admin *apptest.Session, rut, name string)
	AddSpecialty      func(admin *apptest.Session, prefix, name string)
	OpenDay           func(admin *apptest.Session, day int, opens, closes string)
	GiveRole          func(admin *apptest.Session, personName, roleName string)
	SignIn            func(ses *apptest.Session, rut, personName string)
	PractitionerRole  string // nombre visible del rol practitioner (p. ej. "Profesional")
	RoomShiftEndpoint string // ruta RPC de room_shift (p. ej. "/rpc/room_layout/room_shift")
	// ImportOverlap siembra un turno solapado por la vía real de importación (ImportShift, D15) sobre la base de la
	// historia: la pantalla prohíbe crear solapes, así que la importación es el único camino real del producto.
	ImportOverlap func(dsn, roomName, occupantName string, day int, start, end string) error
}

// All son las historias de usuario del mapa de ocupación.
var All = apptest.Stories[Given]{
	OverlapAlertClearsWhenResolved,
	SelfServiceSeesOwnBoxesAndAdjustsShift,
	CannotTouchOtherShift,
	ResolveOverlapInDashboard,
	SupportRoomShiftWithoutSpecialty,
}

// setupTwoDoctorsInTwoBoxes prepara dos boxes (Box 1 y Box 2), un PC de este equipo en Box 1, Dra. Ana Rojas con rol
// Profesional en Box 1 (lunes mañana) y Dr. Carlos Soto en Box 2 (lunes mañana). Todo por pantalla.
func setupTwoDoctorsInTwoBoxes(admin *apptest.Session, g Given, doc1RUT, doc1Name, doc2RUT, doc2Name string) {
	g.SetUpAdmin(admin)
	g.AddSpecialty(admin, "md", "Medicina general")
	g.OpenDay(admin, 1, "08:00", "18:00")
	g.OpenDay(admin, 2, "08:00", "18:00")
	g.AddProfessional(admin, doc1RUT, doc1Name)
	g.AddProfessional(admin, doc2RUT, doc2Name)
	g.GiveRole(admin, doc1Name, g.PractitionerRole)

	admin.OpenScreen(ui.OccupancyID)
	admin.FindButton(ui.ButtonConfigureMap).Click()

	// Planta y espacios: un piso y su superficie útil con arrastre rectangular (D23, D25).
	admin.FindButton(ui.ButtonAddFloor).Click()
	admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.85, Y: 0.55})

	// Cambiar a modo Espacios: Box 1 a la izquierda y Box 2 a la derecha.
	admin.FindButton(ui.ButtonModeSpaces).Click()
	admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3})
	admin.ExpectPageText("Spaces: 1")
	admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.5, Y: 0.1}, apptest.Point{X: 0.75, Y: 0.3})
	admin.ExpectPageText("Spaces: 2")

	// Equipamiento: un PC en Box 1 enlazado a este equipo.
	admin.Find(clsStep).Nth(stepEquipment).Click()
	admin.FindButton(ui.ButtonPlace(ui.ArtifactPC)).Click()
	admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2})
	admin.Find(ui.ClsArtifact).ExpectVisible()
	admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2})
	admin.ChooseOption(ui.FieldDeviceID, 1)

	// Operación: Dra. Ana Rojas en Box 1, Dr. Carlos Soto en Box 2.
	admin.FindButton(ui.ButtonBackToSummary).Click() // «Operación»: el pie de «Configurar mapa» vuelve a ella
	assignMorningMonday(admin, doc1Name, firstRoom)
	assignMorningMonday(admin, doc2Name, secondRoom)
}

func assignMorningMonday(ses *apptest.Session, occupantName, roomName string) {
	ses.Find(selectsearch.ClsSsHeader).Click()
	ses.Find(selectsearch.ClsSsOption).WithText(occupantName).Click()
	ses.FindButton(ui.ButtonRoom(roomName)).Click()
	// Única forma de asignar (D22): arrastrar en la columna del lunes en weekgrid.
	ses.Find(weekgrid.ClsCanvas).DragThrough(apptest.Point{X: 0.15, Y: 0.05}, apptest.Point{X: 0.15, Y: 0.45})
	ses.ExpectPageText(occupantName)
}

// clsStep es cada paso del indicador (Planta, Espacios, Equipamiento, Operación).
var clsStep = stepindicator.NameStepIndicator.Class(stepindicator.PartStep)

// GiveRoomWithThisPC deja a occupantName con un turno en un box cuyo PC es el equipo desde donde trabaja el
// administrador, todo por la pantalla «Ocupación» sobre un mapa vacío: un piso, su planta, un espacio, un PC enlazado
// al primer equipo de red y un turno el lunes en la mañana. Así esa persona puede entrar desde este equipo: el PC
// habilitado de cada profesional sale de su turno en el mapa. Necesita una especialidad ya creada en el catálogo.
//
// Ejemplo: stories.GiveRoomWithThisPC(admin, "Dra. Ana Rojas")
func GiveRoomWithThisPC(admin *apptest.Session, occupantName string) {
	admin.OpenScreen(ui.OccupancyID)
	admin.FindButton(ui.ButtonConfigureMap).Click()

	// Planta y espacios: un piso y su superficie útil con arrastre rectangular (D23, D25).
	admin.FindButton(ui.ButtonAddFloor).Click()
	admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.6, Y: 0.5})

	// Cambiar a modo Espacios: un box dentro de la superficie.
	admin.FindButton(ui.ButtonModeSpaces).Click()
	admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3})
	admin.ExpectPageText("Spaces: 1")

	// Equipamiento: un PC en el box, enlazado al equipo de red de este puesto.
	admin.Find(clsStep).Nth(stepEquipment).Click()
	admin.FindButton(ui.ButtonPlace(ui.ArtifactPC)).Click()
	admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2})
	admin.Find(ui.ClsArtifact).ExpectVisible()                     // ya guardado y dibujado
	admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2}) // tocarlo lo elige
	admin.ChooseOption(ui.FieldDeviceID, 1)                         // 0 es «Sin vincular»

	// Operación: el profesional, su box y arrastrar una franja en weekgrid (única forma, D22).
	admin.FindButton(ui.ButtonBackToSummary).Click() // «Operación»: el pie de «Configurar mapa» vuelve a ella
	admin.Find(selectsearch.ClsSsHeader).Click() // el encabezado abre la lista (el toggle es una casilla oculta)
	admin.Find(selectsearch.ClsSsOption).WithText(occupantName).Click()
	admin.FindButton(ui.ButtonRoom(firstRoom)).Click()
	admin.Find(weekgrid.ClsCanvas).DragThrough(apptest.Point{X: 0.15, Y: 0.05}, apptest.Point{X: 0.15, Y: 0.45})
	admin.ExpectPageText(occupantName)
}
