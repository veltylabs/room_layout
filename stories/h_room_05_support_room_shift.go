//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/weekgrid"
)

const (
	cashierRUT  = "12.345.678-5"
	cashierName = "María Cajera"
)

// SupportRoomShiftWithoutSpecialty: un espacio de apoyo (como «Caja») con un PC permite asignar el turno de una
// administrativa sin pedir especialidad médica (D31), no cuenta en la ocupación clínica (D30) y habilita
// automáticamente ese PC para que la administrativa entre con su RUT (D5).
var SupportRoomShiftWithoutSpecialty = apptest.Story[Given]{
	ID:   "H-ROOM-05",
	Says: "Un espacio de apoyo (como Caja) con un PC permite asignar un turno sin especialidad médica, no suma ocupación clínica y habilita automáticamente ese PC para entrar",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		g.OpenDay(admin, 1, "08:00", "18:00")
		// A propósito NO se crea ninguna especialidad en el catálogo: un puesto de apoyo no la necesita (D31).
		g.AddProfessional(admin, cashierRUT, cashierName)
		g.GiveRole(admin, cashierName, g.PractitionerRole)

		// El administrador crea un piso, un espacio de tipo Apoyo (Caja) y un PC enlazado a este equipo.
		admin.OpenScreen(ui.OccupancyID)
		admin.FindButton(ui.ButtonConfigureMap).Click()
		admin.FindButton(ui.ButtonAddFloor).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.6, Y: 0.5})

		admin.FindButton(ui.ButtonModeSpaces).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3})
		admin.ExpectPageText("Spaces: 1")
		admin.FindButton(ui.ButtonRoomType(ui.RoomTypeStore)).Click()

		admin.Find(clsStep).Nth(stepEquipment).Click()
		admin.FindButton(ui.ButtonPlace(ui.ArtifactPC)).Click()
		admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2})
		admin.Find(ui.ClsArtifact).ExpectVisible()
		admin.Find(ui.ClsBoard).PointAt(apptest.Point{X: 0.2, Y: 0.2})
		admin.ChooseOption(ui.FieldDeviceID, 1)

		// En Operación: el espacio de apoyo no suma bloques clínicos (Occupancy 0%) y permite asignar el turno
		// arrastrando en weekgrid sin especialidad médica.
		admin.FindButton(ui.ButtonBackToSummary).Click() // «Operación»: el pie de «Configurar mapa» vuelve a ella
		admin.ExpectPageText("Occupancy 0%")
		admin.Find(selectsearch.ClsSsHeader).Click()
		admin.Find(selectsearch.ClsSsOption).WithText(cashierName).Click()
		admin.FindButton(ui.ButtonRoom(firstRoom)).Click()
		admin.Find(weekgrid.ClsCanvas).DragThrough(apptest.Point{X: 0.15, Y: 0.05}, apptest.Point{X: 0.15, Y: 0.45})
		admin.ExpectPageText(cashierName)

		// La administrativa entra con su RUT desde este PC: queda habilitado automáticamente por su turno en Caja.
		cashier := app.NewSession()
		g.SignIn(cashier, cashierRUT, cashierName)
	},
}
