//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/weekgrid"
	"webtyp.com/lang"
)

// ResolveOverlapInDashboard: ante una alerta de dos profesionales que se pisan en la misma sala, el administrador toca
// la alerta en «Ocupación», abre el detalle de la sala ahí mismo y mueve uno de los turnos a otra sala libre; la alerta
// desaparece y ambos profesionales conservan su turno.
var ResolveOverlapInDashboard = apptest.Story[Given]{
	ID:   "H-ROOM-04",
	Says: "Al tocar una alerta de turnos que se pisan, se abre la sala en el mismo tablero y mover uno a otra sala libre resuelve el choque",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		g.AddSpecialty(admin, "md", "Medicina general")
		g.OpenDay(admin, 1, "08:00", "18:00")
		g.AddProfessional(admin, doc1RUT, doc1Name)
		g.AddProfessional(admin, doc2RUT, doc2Name)

		// Un piso y dos boxes (Box 1 y Box 2); Dra. Ana Rojas queda asignada en Box 1 el lunes en la mañana.
		admin.OpenScreen(ui.OccupancyID)
		admin.FindButton(ui.ButtonConfigureMap).Click()
		admin.FindButton(ui.ButtonAddFloor).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.85, Y: 0.55})
		admin.FindButton(ui.ButtonModeSpaces).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3})
		admin.ExpectPageText("Spaces: 1")
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.5, Y: 0.1}, apptest.Point{X: 0.75, Y: 0.3})
		admin.ExpectPageText("Spaces: 2")
		admin.FindButton(ui.ButtonBackToSummary).Click() // «Operación»: el pie de «Configurar mapa» vuelve a ella
		assignMorningMonday(admin, doc1Name, firstRoom)

		// Llega un segundo turno superpuesto en Box 1 por importación (ImportShift, D15).
		if err := g.ImportOverlap(app.DatabaseURL(), firstRoom, doc2Name, 1, "09:00", "12:00"); err != nil {
			app.Fatalf("ImportOverlap: %v", err)
		}

		// Al reabrir «Ocupación», la alerta aparece en «Alertas»; tocarla abre Box 1 arriba del panel lateral.
		admin.OpenHome()
		admin.OpenScreen(ui.OccupancyID)
		admin.Find(targetlist.NameTargetList.Class(targetlist.PartRow)).WithText(firstRoom).Click()

		// Mueve uno de los turnos en conflicto a Box 2 desde el mismo tablero.
		admin.FindButton(ui.ButtonEditShift).Click() // selecciona el turno: aparece su barra (mover, editar, quitar)
		admin.FindButton(weekgrid.ButtonEdit).Click()
		admin.ChooseOption(ui.FieldEditShiftRoom, 1) // 0 = Box 1, 1 = Box 2
		admin.FindButton(ui.ButtonSaveEditShift).Click()

		// Al volver al resumen la alerta desaparece y el turno movido queda visible en Box 2.
		admin.FindButton(ui.ButtonBackToSummary).Click()
		admin.ExpectPageText(lang.Translate("No active alerts").String())
		admin.FindButton(ui.ButtonRoom(secondRoom)).Click()
		admin.ExpectPageText(doc1Name)
	},
}
