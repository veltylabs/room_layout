package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
)

func trimASCII(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

// applyStyle aplica declaraciones CSS ("prop: val; ...") vía CSSOM (StyleProp) en lugar del
// atributo HTML style=, bloqueado bajo CSP style-src 'self'.
func applyStyle(el *dom.Element, decls string) *dom.Element {
	for i := 0; i < len(decls); {
		j := i
		for j < len(decls) && decls[j] != ';' {
			j++
		}
		part := trimASCII(decls[i:j])
		if part != "" {
			colon := -1
			for k := 0; k < len(part); k++ {
				if part[k] == ':' {
					colon = k
					break
				}
			}
			if colon > 0 {
				prop := trimASCII(part[:colon])
				val := trimASCII(part[colon+1:])
				if prop != "" {
					el.StyleProp(prop, val)
				}
			}
		}
		i = j + 1
	}
	return el
}

// roomOutline es el contorno de un espacio, con un borde de outlineWidth px.
const roomOutline = "z-index: 2; pointer-events: none; display: flex; align-items: center; justify-content: center; text-align: center; padding: 3px; overflow: hidden; overflow-wrap: break-word; font-size: 10px; font-weight: 700; line-height: 1.15; color: var(--color-on-surface);"


// gridLayout define el desplazamiento y separación de un tablero de planta.
type gridLayout struct{ offset, gap int }

var plain = gridLayout{offset: 0, gap: 0}

// Dónde va el nombre dentro del contorno de un espacio.
const (
	nameNone   = ""
	nameCenter = " "
	nameTop    = " align-items: flex-start;" // arriba: deja ver los equipos del espacio
)

// roomOutlines dibuja sobre la planta el contorno de cada espacio guardado de un piso, con su
// nombre donde diga name (nameNone: sin nombre). No recibe toques: pasan al tablero de abajo.
// except es un espacio que no se dibuja (el que se está editando).
func (r *RootView) roomOutlines(floorID, except string, g gridLayout, name string) []*dom.Element {
	var out []*dom.Element
	for _, rm := range r.Rooms {
		if rm.FloorID != floorID || rm.ID == except {
			continue
		}
		if perim := roomPerimeterSVG(rm.Cells, r.Cols, r.Rows, "var(--color-primary)", 2); perim != nil {
			out = append(out, perim)
		}
		if name == nameNone {
			continue
		}
		rects := roomlayout.Rects(parseCells(rm.Cells))
		if len(rects) == 0 {
			continue
		}
		biggest := 0
		for i, rc := range rects {
			if rc.W*rc.H > rects[biggest].W*rects[biggest].H {
				biggest = i
			}
		}
		rc := rects[biggest]
		el := html.Div().Attr("aria-hidden", "true").
			Key(fmt.Sprintf("label-%s-%s-%d,%d,%d,%d", rm.ID, rm.Name, rc.Col, rc.Row, rc.W, rc.H)).
			Text(rm.Name)
		place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row+g.offset, rc.H, rc.Col+g.offset, rc.W)
		applyStyle(el, place+roomOutline+name)
		out = append(out, el)
	}
	return out
}

// roomPerimeterSVG dibuja ÚNICAMENTE el borde exterior de un espacio en 1 solo <svg>, sin líneas
// internas cuando el espacio tiene forma de L o varios rectángulos.
func roomPerimeterSVG(coords []string, cols, rows int, stroke string, zIndex int) *dom.Element {
	return roomPerimeterSVGStyled(coords, cols, rows, stroke, zIndex, "")
}

func roomPerimeterSVGStyled(coords []string, cols, rows int, stroke string, zIndex int, dash string) *dom.Element {
	cells := parseCells(coords)
	if len(cells) == 0 || cols <= 0 || rows <= 0 {
		return nil
	}
	has := func(col, row int) bool {
		for _, c := range cells {
			if c.Col == col && c.Row == row {
				return true
			}
		}
		return false
	}
	d := ""
	for _, c := range cells {
		x0, y0 := c.Col-1, c.Row-1
		x1, y1 := c.Col, c.Row
		if !has(c.Col, c.Row-1) { // borde superior
			d += fmt.Sprintf("M%d %dH%d", x0, y0, x1)
		}
		if !has(c.Col, c.Row+1) { // borde inferior
			d += fmt.Sprintf("M%d %dH%d", x0, y1, x1)
		}
		if !has(c.Col-1, c.Row) { // borde izquierdo
			d += fmt.Sprintf("M%d %dV%d", x0, y0, y1)
		}
		if !has(c.Col+1, c.Row) { // borde derecho
			d += fmt.Sprintf("M%d %dV%d", x1, y0, y1)
		}
	}
	if d == "" {
		return nil
	}
	path := dom.NewElement("path").
		Attr("d", d).
		Attr("fill", "none").
		Attr("stroke", stroke).
		Attr("stroke-width", "2.5").
		Attr("vector-effect", "non-scaling-stroke").
		Attr("stroke-linecap", "square")
	if dash != "" {
		path.Attr("stroke-dasharray", dash)
	}
	el := dom.NewElement("svg").
		Attr("aria-hidden", "true").
		Attr("viewBox", fmt.Sprintf("0 0 %d %d", cols, rows)).
		Attr("preserveAspectRatio", "none").
		Child(path)
	applyStyle(el, fmt.Sprintf("grid-row: 1 / -1; grid-column: 1 / -1; width: 100%%; height: 100%%; z-index: %d; pointer-events: none; overflow: visible;", zIndex))
	return el
}

const (
	planFree   = "background: var(--color-surface);"
	planBox    = "background: var(--color-selection);"
	planShared = "background: var(--color-surface-sunken);"
	planStore  = "background: var(--color-accent-wash);"
)

// roomPlace ubica en una cuadrícula el rectángulo más grande de un espacio.
func roomPlace(cells []string) (string, bool) {
	rects := roomlayout.Rects(parseCells(cells))
	if len(rects) == 0 {
		return "", false
	}
	b := rects[0]
	for _, rc := range rects {
		if rc.W*rc.H > b.W*b.H {
			b = rc
		}
	}
	return fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", b.Row, b.H, b.Col, b.W), true
}

// roomButton es el espacio que se toca en «Operación»: transparente sobre su bloque, con el nombre al centro.
const roomButton = "z-index: 2; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 4px; padding: 4px; text-align: center; word-break: break-word; overflow-wrap: anywhere; background: transparent; border: none; cursor: pointer; font-size: 11px; font-weight: 700; line-height: 1.15; color: var(--color-on-surface);"

// parseCells convierte coordenadas "r,c" válidas a celdas del dominio.
func parseCells(coords []string) []roomlayout.Cell {
	out := make([]roomlayout.Cell, 0, len(coords))
	for _, c := range coords {
		if cell, ok := roomlayout.ParseCell(c); ok {
			out = append(out, cell)
		}
	}
	return out
}

// planGridStyle define la planta sin celdas vacías en el DOM: filas y columnas iguales con proporción cols/rows.
func planGridStyle(cols, rows int) string {
	return fmt.Sprintf("display: grid; grid-template-columns: repeat(%d, minmax(0, 1fr)); grid-template-rows: repeat(%d, minmax(0, 1fr)); aspect-ratio: %d / %d; gap: 0; padding: 10px; background: var(--color-background); border: 1px solid var(--color-outline); border-radius: 12px;", cols, rows, cols, rows)
}

// roomFill devuelve el color de fondo de un espacio según su tipo.
func roomFill(roomType string) string {
	switch roomType {
	case RoomTypeShared:
		return planShared
	case RoomTypeStore:
		return planStore
	}
	return planBox
}

// floorSurfaceRects dibuja el fondo habitable y el relleno de cada espacio usando los rectángulos mínimos
// de roomlayout.Rects en lugar de crear un nodo DOM por celda.
func floorSurfaceRects(fl *FloorData, rooms []RoomData, exceptRoomID string, g gridLayout) []*dom.Element {
	var out []*dom.Element
	for _, rc := range roomlayout.Rects(parseCells(fl.HabitableCells)) {
		place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row+g.offset, rc.H, rc.Col+g.offset, rc.W)
		el := html.Div().Attr("aria-hidden", "true")
		applyStyle(el, place+planFree+" pointer-events: none;")
		out = append(out, el)
	}
	for i := range rooms {
		rm := &rooms[i]
		if rm.FloorID != fl.ID || rm.ID == exceptRoomID {
			continue
		}
		fill := roomFill(rm.RoomType)
		for _, rc := range roomlayout.Rects(parseCells(rm.Cells)) {
			place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row+g.offset, rc.H, rc.Col+g.offset, rc.W)
			el := html.Div().Attr("aria-hidden", "true")
			applyStyle(el, place+fill+" pointer-events: none;")
			out = append(out, el)
		}
	}
	return out
}

// boardGridStyle define el tablero de un piso sin celdas DOM vacías. Con lines=true dibuja
// la cuadrícula en CSS puro y activa el puntero de dibujo; sin padding interno para que
// e.RelativePosition() mapee exacto a (col, row).
func boardGridStyle(cols, rows int, lines bool) string {
	base := fmt.Sprintf("display: grid; grid-template-columns: repeat(%d, minmax(0, 1fr)); grid-template-rows: repeat(%d, minmax(0, 1fr)); aspect-ratio: %d / %d; position: relative; gap: 0; padding: 0; background-color: var(--color-background); border: 1px solid var(--color-outline); border-radius: 8px; overflow: hidden;", cols, rows, cols, rows)
	if !lines {
		return base
	}
	return base + fmt.Sprintf(" cursor: pointer; touch-action: none; user-select: none; -webkit-user-select: none; background-image: linear-gradient(to right, var(--color-outline) 1px, transparent 1px), linear-gradient(to bottom, var(--color-outline) 1px, transparent 1px); background-size: calc(100%% / %d) calc(100%% / %d);", cols, rows)
}

// gridLinesOverlay dibuja líneas suaves sobre celdas pintadas en 1 solo nodo DOM (D10).
func gridLinesOverlay(cols, rows int) *dom.Element {
	st := fmt.Sprintf("grid-row: 1 / -1; grid-column: 1 / -1; z-index: 1; pointer-events: none; background-image: linear-gradient(to right, rgba(128,128,128,0.22) 1px, transparent 1px), linear-gradient(to bottom, rgba(128,128,128,0.22) 1px, transparent 1px); background-size: calc(100%% / %d) calc(100%% / %d);", cols, rows)
	return applyStyle(html.Div().Attr("aria-hidden", "true"), st)
}

// numberedBoardFrame envuelve el tablero interactivo con los números de columna arriba y de fila a la izquierda.
func numberedBoardFrame(cols, rows int, board *dom.Element) *dom.Element {
	colLabels := applyStyle(html.Div(), fmt.Sprintf("display: grid; grid-template-columns: repeat(%d, minmax(0, 1fr)); font-size: 10px; font-weight: 700; color: var(--color-muted); text-align: center; line-height: 16px;", cols))
	for c := 0; c < cols; c++ {
		colLabels.Child(html.Span().Text(fmt.Sprint(c + 1)))
	}
	rowLabels := applyStyle(html.Div(), fmt.Sprintf("display: grid; grid-template-rows: repeat(%d, minmax(0, 1fr)); font-size: 10px; font-weight: 700; color: var(--color-muted); align-items: center; text-align: center;", rows))
	for r := 0; r < rows; r++ {
		rowLabels.Child(html.Span().Text(fmt.Sprint(r + 1)))
	}
	frame := applyStyle(html.Div(), "display: grid; grid-template-columns: 20px 1fr; grid-template-rows: 16px 1fr; gap: 4px; align-items: stretch;")
	return frame.Child(html.Span(), colLabels, rowLabels, board)
}

// eventCell traduce un evento de puntero/clic sobre un tablero a (row, col) usando RelativePosition().
func eventCell(e dom.Event, cols, rows int) (row, col int, ok bool) {
	if cols <= 0 || rows <= 0 {
		return 0, 0, false
	}
	x, y := e.RelativePosition()
	if x < 0 || y < 0 || x >= 1 || y >= 1 {
		return 0, 0, false
	}
	col = int(x * float64(cols))
	row = int(y * float64(rows))
	if col >= cols {
		col = cols - 1
	}
	if row >= rows {
		row = rows - 1
	}
	return row, col, true
}

// lineCells recorre todas las celdas entre (r0,c0) y (r1,c1) (Bresenham) para que arrastrar rápido no deje huecos.
func lineCells(r0, c0, r1, c1 int, visit func(row, col int)) {
	dr := r1 - r0
	if dr < 0 {
		dr = -dr
	}
	dc := c1 - c0
	if dc < 0 {
		dc = -dc
	}
	sr := 1
	if r0 > r1 {
		sr = -1
	}
	sc := 1
	if c0 > c1 {
		sc = -1
	}
	err := dc - dr
	r, c := r0, c0
	for {
		visit(r, c)
		if r == r1 && c == c1 {
			break
		}
		e2 := 2 * err
		if e2 > -dr {
			err -= dr
			c += sc
		}
		if e2 < dc {
			err += dc
			r += sr
		}
	}
}

// rectElements dibuja una lista de celdas como los rectángulos mínimos de roomlayout.Rects.
func rectElements(coords []string, styleDecl string) []*dom.Element {
	rects := roomlayout.Rects(parseCells(coords))
	out := make([]*dom.Element, 0, len(rects))
	for _, rc := range rects {
		place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row, rc.H, rc.Col, rc.W)
		el := html.Div().Attr("aria-hidden", "true")
		applyStyle(el, place+styleDecl)
		out = append(out, el)
	}
	return out
}

// roomDropHighlight resalta la sala destino con borde punteado ámbar y tinte suave mientras se arrastra un equipo sobre ella.
func roomDropHighlight(cells []string, cols, rows int) []*dom.Element {
	out := rectElements(cells, "background: var(--color-accent-wash); opacity: 0.55; z-index: 2; pointer-events: none;")
	if perim := roomPerimeterSVGStyled(cells, cols, rows, "var(--color-accent)", 4, "6 4"); perim != nil {
		out = append(out, perim)
	}
	return out
}
