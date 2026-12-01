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

// roomOutline es el contorno de etiqueta de un espacio en las etapas de configuración (Espacios, Equipamiento):
// comparte la misma elipsis y tamaño limpio que Operación para mantener una sola fuente de verdad visual.
const roomOutline = "z-index: 2; pointer-events: none; display: flex; align-items: center; justify-content: center; text-align: center; padding: 2px; min-width: 0; min-height: 0; overflow: hidden; font-size: 9.5px; font-weight: 700; line-height: 1.1; color: var(--color-on-surface);"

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
		rc, ok := bestRoomRect(parseCells(rm.Cells))
		if !ok {
			continue
		}
		el := html.Div().Attr("aria-hidden", "true").
			Key(fmt.Sprintf("label-%s-%s-%d,%d,%d,%d", rm.ID, rm.Name, rc.Col, rc.Row, rc.W, rc.H)).
			Child(applyStyle(html.Span().Text(rm.Name), roomNameEllipsis))
		place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row+g.offset, rc.H, rc.Col+g.offset, rc.W)
		applyStyle(el, place+roomOutline+name)
		out = append(out, el)
	}
	return out
}

// roomPerimeterSVG dibuja ÚNICAMENTE el borde exterior de un espacio en 1 solo <svg>, sin líneas
// internas cuando el espacio tiene forma de L o varios rectángulos.
func roomPerimeterSVG(coords []string, cols, rows int, stroke string, zIndex int) *dom.Element {
	return perimeterSVG(coords, cols, rows, stroke, "2.5", zIndex, "")
}

func roomPerimeterSVGStyled(coords []string, cols, rows int, stroke string, zIndex int, dash string) *dom.Element {
	return perimeterSVG(coords, cols, rows, stroke, "2.5", zIndex, dash)
}

func perimeterSVG(coords []string, cols, rows int, stroke, strokeWidth string, zIndex int, dash string) *dom.Element {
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
		Attr("stroke-width", strokeWidth).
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
	habRectStyle = "background: var(--color-primary); pointer-events: none;"
	planFree     = "background: var(--color-background);"
	planBox      = "background: var(--color-selection);"
	planShared   = "background: var(--color-surface-sunken);"
	planStore    = "background: var(--color-accent-wash);"
	planLeased   = "background: repeating-linear-gradient(45deg, var(--color-selection) 0 6px, var(--color-surface-sunken) 6px 12px);" // arrendado: rayado (D17)
)

// bestRoomRect encuentra el rectángulo inscrito de mayor área dentro de un espacio (y en empate, el más ancho).
// Así en una sala en L (p. ej. 2×6 vertical + 3×3 al pie = 5×3 abajo) el nombre y el calendario aprovechan el tramo
// más amplio en lugar del pasillo angosto que dejaba la partición por filas de Rects.
func bestRoomRect(cells []roomlayout.Cell) (roomlayout.Rect, bool) {
	if len(cells) == 0 {
		return roomlayout.Rect{}, false
	}
	minC, maxC := cells[0].Col, cells[0].Col
	minR, maxR := cells[0].Row, cells[0].Row
	for _, c := range cells[1:] {
		minC, maxC = min(minC, c.Col), max(maxC, c.Col)
		minR, maxR = min(minR, c.Row), max(maxR, c.Row)
	}
	w, h := maxC-minC+1, maxR-minR+1
	grid := make([]bool, w*h)
	for _, c := range cells {
		grid[(c.Row-minR)*w+(c.Col-minC)] = true
	}
	heights := make([]int, w)
	var best roomlayout.Rect
	bestArea := 0
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if grid[r*w+c] {
				heights[c]++
			} else {
				heights[c] = 0
			}
		}
		for l := 0; l < w; l++ {
			minH := heights[l]
			for rc := l; rc < w && minH > 0; rc++ {
				if heights[rc] < minH {
					minH = heights[rc]
				}
				cw := rc - l + 1
				area := cw * minH
				if area > bestArea || (area == bestArea && cw > best.W) {
					bestArea = area
					best = roomlayout.Rect{Col: minC + l, Row: minR + r - minH + 1, W: cw, H: minH}
				}
			}
		}
	}
	return best, bestArea > 0
}

// roomPlace ubica en una cuadrícula el rectángulo inscrito más amplio de un espacio.
func roomPlace(cells []string) (string, bool) {
	b, ok := bestRoomRect(parseCells(cells))
	if !ok {
		return "", false
	}
	return fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", b.Row, b.H, b.Col, b.W), true
}

// roomHasAgenda responde si el espacio tiene agenda clínica (muestra semana mini y cuenta en % de ocupación):
// los boxes clínicos siempre; un espacio arrendado solo si tiene el artefacto Agenda; compartidos y apoyo nunca (D30).
func (r *RootView) roomHasAgenda(rm *RoomData) bool {
	switch rm.RoomType {
	case RoomTypeBox, "":
		return true
	case RoomTypeLeased:
		for i := range r.Artifacts {
			if r.Artifacts[i].RoomID == rm.ID && r.Artifacts[i].Kind == ArtifactAgenda {
				return true
			}
		}
		return false
	default:
		return false
	}
}

// minRoomWidth devuelve el ancho (en columnas) del espacio con agenda más angosto del mapa (mínimo 2), para que la
// semana mini tenga el mismo tamaño uniforme en todos los boxes clínicos sin que espacios de apoyo como «Caja» la encojan (D30).
func (r *RootView) minRoomWidth() int {
	minW := 0
	for i := range r.Rooms {
		if !r.roomHasAgenda(&r.Rooms[i]) {
			continue
		}
		if rc, ok := bestRoomRect(parseCells(r.Rooms[i].Cells)); ok {
			if minW == 0 || rc.W < minW {
				minW = rc.W
			}
		}
	}
	if minW < 2 {
		return 2
	}
	return minW
}

// roomButton es el espacio que se toca en «Operación»: transparente sobre su bloque más amplio, con el nombre arriba y
// el calendario mini anclado en la esquina inferior izquierda. min-width/min-height: 0 y overflow: hidden impiden que
// el contenido estire las filas 1fr del tablero y deforme la planta.
const (
	roomButton         = "position: relative; z-index: 2; display: flex; flex-direction: column; align-items: flex-start; justify-content: flex-start; gap: 2px; padding: 2px; min-width: 0; min-height: 0; width: 100%; height: 100%; overflow: hidden; box-sizing: border-box; text-align: left; background: transparent; border: none; cursor: pointer; font-size: 9.5px; font-weight: 700; line-height: 1.1; color: var(--color-on-surface);"
	roomButtonSelected = " z-index: 4; background: var(--color-accent-wash); box-shadow: inset 0 0 0 2.5px var(--color-accent), 0 0 0 3px var(--color-accent-wash), 0 4px 12px rgba(0,0,0,0.16);"
	roomButtonMatch    = " box-shadow: inset 0 0 0 2px var(--color-accent);"
	roomNameEllipsis   = "display: block; width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;"
	roomNameSelected   = "display: inline-block; max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; background: var(--color-accent); color: var(--color-on-accent, #1C1C1E); padding: 1px 4px; border-radius: 4px;"
	roomAlertDotStyle  = "position: absolute; top: 2px; right: 2px; width: 8px; height: 8px; border-radius: 50%; background: var(--color-danger); box-shadow: 0 0 0 1.5px var(--color-background); pointer-events: none;"
)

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

// roomFill devuelve el color de fondo de un espacio según su tipo.
func roomFill(roomType string) string {
	switch roomType {
	case RoomTypeShared:
		return planShared
	case RoomTypeStore:
		return planStore
	case RoomTypeLeased:
		return planLeased
	}
	return planBox
}

// floorHabitableElements dibuja la silueta habitable de un piso: en modo Planta usa relleno primario,
// y en Espacios, Equipamiento y Operación usa fondo libre (var(--color-background)) con contorno tenue
// (var(--color-outline)) para que las salas se ubiquen dentro del edificio y nunca queden flotando.
func floorHabitableElements(cells []string, cols, rows int, editingPlan bool) []*dom.Element {
	if editingPlan {
		return rectElements(cells, habRectStyle)
	}
	out := rectElements(cells, planFree+" pointer-events: none;")
	if perim := perimeterSVG(cells, cols, rows, "var(--color-outline)", "1.5", 1, ""); perim != nil {
		out = append(out, perim)
	}
	return out
}

// floorSurfaceRects dibuja el fondo habitable (con su contorno tenue) y el relleno de cada espacio usando
// los rectángulos mínimos de roomlayout.Rects en lugar de crear un nodo DOM por celda.
func floorSurfaceRects(fl *FloorData, rooms []RoomData, exceptRoomID string, cols, rows int, g gridLayout) []*dom.Element {
	out := floorHabitableElements(fl.HabitableCells, cols, rows, false)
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

// boardMaxHeight es la altura máxima común del tablero de planta en las 4 etapas (Planta, Espacios, Equipamiento y
// Operación): una sola fuente de verdad para que ambos pisos quepan completos sin scroll ni recortes en ninguna etapa.
const boardMaxHeight = "80dvh"

// axisLabels devuelve los nodos de numeración de un eje (columnas o filas), espaciando de a 2 cuando hay muchos para
// que los números de dos dígitos nunca se apiñen ni desborden.
func axisLabels(n, denseLimit int) []*dom.Element {
	step := 1
	if n > denseLimit {
		step = 2
	}
	out := make([]*dom.Element, 0, n)
	for i := 0; i < n; i++ {
		lbl := ""
		if i == 0 || (i+1)%step == 0 {
			lbl = fmt.Sprint(i + 1)
		}
		out = append(out, html.Span().Text(lbl))
	}
	return out
}

const (
	colLabelsStyle = "display: grid; min-width: 0; overflow: hidden; font-size: 8.5px; font-weight: 600; font-variant-numeric: tabular-nums; color: var(--color-muted); text-align: center; line-height: 14px;"
	rowLabelsStyle = "display: grid; min-height: 0; overflow: hidden; font-size: 8.5px; font-weight: 600; font-variant-numeric: tabular-nums; color: var(--color-muted); align-items: center; text-align: right; padding-right: 2px;"
)

func numberedFrameStyle(cols, rows int) string {
	return fmt.Sprintf("display: grid; grid-template-columns: 18px minmax(0, 1fr); grid-template-rows: 14px minmax(0, 1fr); gap: 3px; align-items: stretch; width: 100%%; max-width: calc(%s * %d / %d + 21px); margin-inline: auto; overflow: hidden;", boardMaxHeight, cols, rows)
}

// boardGridStyle es la ÚNICA definición del tablero de un piso en las 4 etapas: filas y columnas iguales con proporción
// cols/rows acotada a boardMaxHeight, container-type: inline-size para unidades cqw uniformes y sin celdas DOM vacías.
// Con lines=true dibuja la cuadrícula en CSS puro y activa el puntero de dibujo; sin padding interno para que
// e.RelativePosition() mapee exacto a (col, row).
func boardGridStyle(cols, rows int, lines bool) string {
	base := fmt.Sprintf("display: grid; container-type: inline-size; grid-template-columns: repeat(%d, minmax(0, 1fr)); grid-template-rows: repeat(%d, minmax(0, 1fr)); width: 100%%; max-width: calc(%s * %d / %d); margin-inline: auto; aspect-ratio: %d / %d; position: relative; gap: 0; padding: 0; background-color: var(--color-surface); overflow: hidden;", cols, rows, boardMaxHeight, cols, rows, cols, rows)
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

// numberedBoardFrame envuelve el tablero interactivo con los números de columna arriba y de fila a la izquierda,
// compartiendo boardMaxHeight y acotado con minmax(0, 1fr) para no desbordar ni apiñar números en cuadrículas grandes.
func numberedBoardFrame(cols, rows int, board *dom.Element) *dom.Element {
	colLabels := applyStyle(html.Div(), colLabelsStyle+fmt.Sprintf(" grid-template-columns: repeat(%d, minmax(0, 1fr));", cols))
	for _, el := range axisLabels(cols, 15) {
		colLabels.Child(el)
	}
	rowLabels := applyStyle(html.Div(), rowLabelsStyle+fmt.Sprintf(" grid-template-rows: repeat(%d, minmax(0, 1fr));", rows))
	for _, el := range axisLabels(rows, 20) {
		rowLabels.Child(el)
	}
	frame := applyStyle(html.Div(), numberedFrameStyle(cols, rows))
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
