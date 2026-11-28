//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/lang"
)

// OverlapAlertClearsWhenResolved: dos turnos que se pisan en el mismo box (llegados por importación, D15) se muestran
// en «Alertas» con ambos profesionales; al quitar uno a mano en «Ocupación», la alerta desaparece.
var OverlapAlertClearsWhenResolved = apptest.Story[Given]{
	ID:   "H-ROOM-01",
	Says: "Dos turnos que se pisan en el mismo box se ven en rojo en «Alertas» y en el box; al corregir uno a mano, la alerta desaparece",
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
		admin.Find(ui.ClsBoard).DragThrough(apptest.Zigzag(apptest.Point{X: 0.05, Y: 0.05}, apptest.Point{X: 0.6, Y: 0.5}, 0.02)...)
		admin.Find(clsStep).Nth(stepSpaces).Click()
		admin.Find(ui.ClsBoard).DragThrough(apptest.Zigzag(apptest.Point{X: 0.1, Y: 0.1}, apptest.Point{X: 0.35, Y: 0.3}, 0.02)...)
		admin.ExpectPageText("Spaces: 1")
		admin.Find(clsStep).Nth(stepOperation).Click()
		assignMorningMonday(admin, doc1Name, firstRoom)

		// Llega un segundo turno superpuesto por la vía real de importación (ImportShift, D15).
		if err := g.ImportOverlap(app.DatabaseURL(), firstRoom, doc2Name, 1, "09:00", "12:00"); err != nil {
			app.Fatalf("ImportOverlap: %v", err)
		}

		// Al reabrir «Ocupación», el solape aparece en «Alertas» con ambos profesionales.
		admin.OpenHome()
		admin.OpenScreen(ui.OccupancyID)
		admin.ExpectPageText(firstRoom + " · " + lang.Translate("Shifts overlap").String())
		admin.ExpectPageText(doc1Name)
		admin.ExpectPageText(doc2Name)

		// Al quitar uno de los turnos en conflicto y volver al resumen, la alerta desaparece.
		admin.FindButton(ui.ButtonRoom(firstRoom)).Click()
		admin.FindButton(ui.ButtonRemoveShift).Click()
		admin.FindButton(ui.ButtonBackToSummary).Click()
		admin.ExpectPageText(lang.Translate("No active alerts").String())
	},
}
