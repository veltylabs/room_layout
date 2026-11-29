//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/weekgrid"
)

const (
	doc1RUT  = "12345678-5"
	doc1Name = "Dra. Ana Rojas"
	doc2RUT  = "11222333-9"
	doc2Name = "Dr. Carlos Soto"
)

// SelfServiceSeesOwnBoxesAndAdjustsShift: un profesional con rol practitioner entra en «Ocupación», ve solo su box
// (no el del colega) y puede acomodar su propio turno sin pasar por el administrador (D16).
var SelfServiceSeesOwnBoxesAndAdjustsShift = apptest.Story[Given]{
	ID:   "H-ROOM-02",
	Says: "Un profesional entra con su sesión y en «Ocupación» ve solo los boxes donde tiene turno; puede acomodar su propio turno sin pasar por el administrador",
	Run: func(app *apptest.RunningApp, g Given) {
		setupTwoDoctorsInTwoBoxes(app.NewSession(), g, doc1RUT, doc1Name, doc2RUT, doc2Name)

		doc := app.NewSession()
		g.SignIn(doc, doc1RUT, doc1Name)
		doc.OpenScreen(ui.OccupancyID)

		// Ve su box y NO ve el box donde no tiene turno.
		doc.FindButton(ui.ButtonRoom(firstRoom)).ExpectVisible()
		doc.FindButton(ui.ButtonRoom(secondRoom)).ExpectGone()

		// Acomoda su propio turno arrastrando el martes en la mañana (en autogestión guarda directo sin popup).
		doc.FindButton(ui.ButtonRoom(firstRoom)).Click()
		doc.Find(weekgrid.ClsCanvas).DragThrough(apptest.Point{X: 0.75, Y: 0.05}, apptest.Point{X: 0.75, Y: 0.45})
		doc.ExpectPageText(doc1Name)
	},
}
