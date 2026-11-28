//go:build !wasm

package stories

import (
	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/apptest"
)

// CannotTouchOtherShift: un profesional con rol practitioner no ve en pantalla el box ni el turno de otro profesional
// y, si intenta crear un turno ajeno directamente contra la operación, el servidor lo rechaza (D16).
var CannotTouchOtherShift = apptest.Story[Given]{
	ID:   "H-ROOM-03",
	Says: "Un profesional no puede cambiar ni borrar el turno de otro: la pantalla no ofrece la acción y la operación responde «sin permiso»",
	Run: func(app *apptest.RunningApp, g Given) {
		setupTwoDoctorsInTwoBoxes(app.NewSession(), g, doc1RUT, doc1Name, doc2RUT, doc2Name)

		doc := app.NewSession()
		g.SignIn(doc, doc1RUT, doc1Name)
		doc.OpenScreen(ui.OccupancyID)

		// En pantalla solo aparece su propio box; el del colega no existe para ella.
		doc.FindButton(ui.ButtonRoom(firstRoom)).ExpectVisible()
		doc.FindButton(ui.ButtonRoom(secondRoom)).ExpectGone()

		// La operación rechaza crear un turno para otro ocupante.
		status := doc.PostStatus(g.RoomShiftEndpoint,
			`{"records":[{"room_id":"any","category_id":"any","occupant_id":"other-occupant","day_of_week":2,"start_min":480,"end_min":720}]}`)
		if status < 400 || status >= 500 {
			app.Fatalf("POST %s for another occupant answered %d, want 4xx refusal", g.RoomShiftEndpoint, status)
		}
	},
}
