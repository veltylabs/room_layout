//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/countbadge"
	"webtyp.com/components/targetlist"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

// OverlapAlertClearsWhenResolved: dos turnos que se pisan en el mismo box (llegados por importación, D15) se muestran
// en rojo en «Alertas» (targetlist) y con burbuja de conteo en el menú («Ocupación» y «Gestión clínica»); al quitar
// uno a mano en «Ocupación», la alerta y la burbuja desaparecen.
var OverlapAlertClearsWhenResolved = apptest.Story[Given]{
	ID:   "H-ROOM-01",
	Says: "Dos turnos que se pisan en el mismo box se ven en rojo en «Alertas» y en el box, con burbuja de conteo en el menú del módulo y su grupo; al corregir uno a mano, desaparecen",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		g.AddSpecialty(admin, "md", "Medicina general")
		g.OpenDay(admin, 1, "08:00", "18:00")
		g.AddProfessional(admin, doc1RUT, doc1Name)
		g.AddProfessional(admin, doc2RUT, doc2Name)

		// El administrador dibuja un piso, un box y asigna a Dra. Ana Rojas el lunes en la mañana.
		admin.OpenScreen(ui.OccupancyID)
		admin.FindButton(ui.ButtonConfigureMap).Click()
		admin.FindButton(ui.ButtonAddFloor).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.6, Y: 0.5})
		admin.FindButton(ui.ButtonModeSpaces).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3})
		admin.ExpectPageText("Spaces: 1")
		admin.FindButton(ui.ButtonBackToSummary).Click()
		assignMorningMonday(admin, doc1Name, firstRoom)

		// Llega un segundo turno superpuesto por la vía real de importación (ImportShift, D15).
		if err := g.ImportOverlap(app.DatabaseURL(), firstRoom, doc2Name, 1, "09:00", "12:00"); err != nil {
			app.Fatalf("ImportOverlap: %v", err)
		}

		// Al reabrir «Ocupación», el solape aparece con punto rojo en el listado estándar y con burbuja de conteo en el menú.
		admin.OpenHome()
		admin.OpenScreen(ui.OccupancyID)
		clsAlertDot := targetlist.NameTargetList.Class(targetlist.PartAlertDot)
		clsDangerBadge := countbadge.NameCountBadge.Class(countbadge.PartDanger)
		admin.Find(clsAlertDot).WithAttr(widget.Open.Key(), widget.Open.Value()).ExpectVisible()
		admin.Find(clsDangerBadge).ExpectState(widget.Open)
		admin.ExpectPageText(firstRoom)
		admin.ExpectPageText("0 / 1")

		// Al tocar uno de los turnos en conflicto, quitarlo y volver al resumen, la alerta y la burbuja desaparecen.
		admin.FindButton(ui.ButtonRoom(firstRoom)).Click()
		admin.FindButton(ui.ButtonEditShift).Click()
		admin.FindButton(ui.ButtonRemoveShift).Click()
		admin.FindButton(ui.ButtonBackToSummary).Click()
		admin.ExpectPageText(lang.Translate("No active alerts").String())
		admin.Find(clsDangerBadge).WithAttr(widget.Open.Key(), widget.Open.Value()).ExpectCount(0)
	},
}
