package ui

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
)

const marqueeStyle = "z-index: 4; pointer-events: none; border: 2px dashed var(--color-accent); background: var(--color-accent-wash); opacity: 0.45;"

// boardDrag comparte el estado de arrastre y marco de selección entre «Espacios» y «Equipamiento».
type boardDrag struct {
	originRow int
	originCol int
	lastRow   int
	lastCol   int
	moved     bool

	marqueeOn bool
	mqR0      int
	mqC0      int
	mqR1      int
	mqC1      int
}

func (d *boardDrag) begin(row, col int) {
	d.originRow, d.originCol = row, col
	d.lastRow, d.lastCol = row, col
	d.moved = false
}

func (d *boardDrag) beginMarquee(row, col int) {
	d.begin(row, col)
	d.marqueeOn = true
	d.mqR0, d.mqC0, d.mqR1, d.mqC1 = row, col, row, col
}

func (d *boardDrag) step(row, col int) (prevR, prevC int, changed bool) {
	if row == d.lastRow && col == d.lastCol {
		return d.lastRow, d.lastCol, false
	}
	prevR, prevC = d.lastRow, d.lastCol
	d.lastRow, d.lastCol = row, col
	return prevR, prevC, true
}

func (d *boardDrag) delta(row, col int) (dRow, dCol int) {
	return row - d.originRow, col - d.originCol
}

func (d *boardDrag) inMarquee(coords []string) bool {
	r0, r1 := min(d.mqR0, d.mqR1), max(d.mqR0, d.mqR1)
	c0, c1 := min(d.mqC0, d.mqC1), max(d.mqC0, d.mqC1)
	for _, c := range coords {
		r, col, ok := ParseCell(c)
		if ok && r >= r0 && r <= r1 && col >= c0 && col <= c1 {
			return true
		}
	}
	return false
}

// forEachMarquee recorre todas las celdas dentro del rectángulo actual del marco (inclusive).
func (d *boardDrag) forEachMarquee(visit func(row, col int)) {
	r0, r1 := min(d.mqR0, d.mqR1), max(d.mqR0, d.mqR1)
	c0, c1 := min(d.mqC0, d.mqC1), max(d.mqC0, d.mqC1)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			visit(r, c)
		}
	}
}

func (d *boardDrag) marqueeElement() *dom.Element {
	if !d.marqueeOn {
		return nil
	}
	r0, r1 := min(d.mqR0, d.mqR1), max(d.mqR0, d.mqR1)
	c0, c1 := min(d.mqC0, d.mqC1), max(d.mqC0, d.mqC1)
	place := fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", r0+1, r1-r0+1, c0+1, c1-c0+1)
	return applyStyle(html.Div().Attr("aria-hidden", "true"), place+marqueeStyle)
}

// shiftCoords desplaza un conjunto de celdas (un espacio o un equipo) si todas las celdas destino
// quedan dentro de la cuadrícula y cumplen allowed(coord).
func shiftCoords(coords []string, dRow, dCol, maxRows, maxCols int, allowed func(coord string) bool) ([]string, bool) {
	out := make([]string, 0, len(coords))
	for _, c := range coords {
		r, col, ok := ParseCell(c)
		if !ok {
			return nil, false
		}
		nr, nc := r+dRow, col+dCol
		if nr < 0 || nr >= maxRows || nc < 0 || nc >= maxCols {
			return nil, false
		}
		coord := FormatCell(nr, nc)
		if allowed != nil && !allowed(coord) {
			return nil, false
		}
		out = append(out, coord)
	}
	return out, true
}
