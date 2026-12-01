package tests

import (
	"strings"
	"testing"

	"github.com/veltylabs/room_layout/ui"
	"webtyp.com/dom"
)

// Volver a una etapa la vuelve a dibujar: nada de lo dibujado antes se reutiliza (un elemento
// tiene un solo padre; reutilizarlo hacía caer la app al entrar por segunda vez a «Espacios»).
func TestStages_RenderTwice(t *testing.T) {
	m := ui.NewMap(nil)
	m.Init(nil)
	stages := []struct {
		name  string
		stage interface{ Render() *dom.Element }
	}{
		{"planta_espacios", &ui.Stage2Espacios{Root: m}},
		{"artefactos", &ui.Stage3Artefactos{Root: m}},
		{"operacion", &ui.Stage4Operacion{Root: m}},
	}
	for _, st := range stages {
		for i := 0; i < 2; i++ {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("%s: render %d panicked: %v", st.name, i+1, r)
					}
				}()
				drawAll(st.stage.Render())
			}()
		}
	}
}

// El contorno tenue del edificio (celdas habitables) debe dibujarse en Espacios, Equipamiento y Operación
// para que las salas no queden flotando en el vacío.
func TestStages_BuildingContour(t *testing.T) {
	m := ui.NewMap(nil)
	m.Init(nil)
	m.Cols, m.Rows = 6, 6
	m.Floors = []ui.FloorData{{
		ID:             "f1",
		Name:           "Piso 1",
		Position:       1,
		HabitableCells: []string{"1,1", "2,1", "3,1", "1,2", "2,2", "3,2"},
	}}
	m.Rooms = []ui.RoomData{{
		ID:       "r1",
		FloorID:  "f1",
		Name:     "Box 1",
		RoomType: ui.RoomTypeBox,
		Cells:    []string{"1,1", "2,1"},
	}}

	stages := []struct {
		name  string
		stage interface{ Render() *dom.Element }
	}{
		{"espacios", &ui.Stage2Espacios{Root: m}},
		{"artefactos", &ui.Stage3Artefactos{Root: m}},
		{"operacion", &ui.Stage4Operacion{Root: m}},
	}
	for _, st := range stages {
		html := st.stage.Render().String()
		if !strings.Contains(html, "stroke='var(--color-outline)'") {
			t.Errorf("%s: missing building perimeter contour (stroke='var(--color-outline)')", st.name)
		}
	}
}

// drawAll dibuja como el navegador: cada componente anidado se inicia y se dibuja.
func drawAll(c dom.Component) {
	if in, ok := c.(interface{ Init(dom.Ctx) }); ok {
		if _, isEl := c.(*dom.Element); !isEl {
			in.Init(nil)
		}
	}
	if vr, ok := c.(interface{ Render() *dom.Element }); ok {
		if _, isEl := c.(*dom.Element); !isEl {
			drawAll(vr.Render())
		}
	}
	if el, ok := c.(interface{ Children() []dom.Component }); ok {
		for _, ch := range el.Children() {
			drawAll(ch)
		}
	}
}
