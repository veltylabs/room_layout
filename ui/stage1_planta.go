package ui

import (
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
)

type floorHabLayer struct {
	floorID  string
	hab      *dom.SignalNodes
	colNodes *dom.SignalNodes
	rowNodes *dom.SignalNodes
}

type Stage1Planta struct {
	dom.Element
	Root *RootView

	isDragging  bool
	dragMode    bool
	dragFloor   int
	lastRow     int
	lastCol     int
	sliderNodes *dom.SignalNodes
	boardGen    int
	habLayers   []floorHabLayer
}

func (s *Stage1Planta) Render() *dom.Element {
	root := s.Root

	header := root.header(0)

	edgeCtrl := func(label lang.Text, edge string) *dom.Element {
		minus := html.Button().Class(clsSmallButton).Attr("type", "button").Text("−").
			OnClick(func(dom.Event) { root.ResizeEdge(edge, -1) })
		plus := html.Button().Class(clsSmallButton).Attr("type", "button").Text("+").
			OnClick(func(dom.Event) { root.ResizeEdge(edge, +1) })
		return html.Span().Class(clsGridField).Text(lang.Translate(label).String()+" ").Child(minus, plus)
	}

	sizeLabel := html.Strong().BindTextFunc(func() string {
		_ = root.VerSig.Get()
		return fmt.Sprint(root.Cols) + " × " + fmt.Sprint(root.Rows)
	})

	gridCtrl := html.Div().Class(clsActions).
		Child(
			html.Span().Text(lang.Translate("Building grid").String()+":"),
			sizeLabel,
			edgeCtrl(lang.Text("Top"), EdgeTop),
			edgeCtrl(lang.Text("Bottom"), EdgeBottom),
			edgeCtrl(lang.Text("Left"), EdgeLeft),
			edgeCtrl(lang.Text("Right"), EdgeRight),
		)

	s.sliderNodes = dom.NewNodes(s.buildFloorCards()...)
	slider := html.Div().Class(clsFloorStrip).BindChildren(s.sliderNodes)

	addFloor := html.Button().Class(clsSmallButton).Attr("type", "button").
		Text("+ " + lang.Translate("Add floor").String()).
		OnClick(func(dom.Event) {
			root.AddFloor(lang.Translate("Floor", len(root.Floors)+1).String())
		})
	tools := html.Div().Class(clsTools).Child(addFloor, gridCtrl)

	layout := html.Div().Class(clsStage)
	layout.Child(header, stageHelp("Touch or drag over the grid to mark or clear usable cells."), slider, tools)

	return layout
}

func numLabels(n int) []*dom.Element {
	out := make([]*dom.Element, n)
	for i := 0; i < n; i++ {
		out[i] = html.Span().Text(fmt.Sprint(i + 1))
	}
	return out
}

func (s *Stage1Planta) RebuildFloors() {
	root := s.Root
	// Conserva los tableros montados incluso al añadir/quitar filas o columnas: actualiza en sitio
	// sus dimensiones, números y celdas habitables para que el scroll nunca salte hacia arriba.
	if s.sliderNodes != nil && len(s.habLayers) == len(root.shownFloors()) {
		same := true
		for idx, fIdx := range root.shownFloors() {
			if s.habLayers[idx].floorID != root.Floors[fIdx].ID {
				same = false
				break
			}
		}
		if same {
			for idx, fIdx := range root.shownFloors() {
				l := s.habLayers[idx]
				l.hab.Set(rectElements(root.Floors[fIdx].HabitableCells, habRectStyle))
				l.colNodes.Set(numLabels(root.Cols))
				l.rowNodes.Set(numLabels(root.Rows))
			}
			root.Refresh()
			return
		}
	}
	if s.sliderNodes != nil {
		s.boardGen++
		s.sliderNodes.Set(s.buildFloorCards())
	}
}

const habRectStyle = "background: var(--color-primary); pointer-events: none;"

func (s *Stage1Planta) buildFloorCards() []*dom.Element {
	root := s.Root
	s.habLayers = s.habLayers[:0]
	var cards []*dom.Element

	for _, i := range root.shownFloors() {
		fIdx := i
		f := &root.Floors[fIdx]

		cardHeader := html.Div().Class(clsFloorHeader).
			Child(
				html.Span().Class(clsFloorBadge).Text(fmt.Sprint(f.Position)),
				html.Label().Class(clsField).Text(lang.Translate("Floor name").String()).
					Attr("title", lang.Translate("The name shown on the map; change it and it is saved.").String()).
					Child(html.Input("text").Class(clsInput).Attr("value", f.Name).
						Attr("placeholder", lang.Translate("e.g. Floor 1 · Reception").String()).
						OnChange(func(e dom.Event) {
							f.Name = e.TargetValue()
							root.saveFloor(*f)
						})),
			)

		habNodes := dom.NewNodes(rectElements(f.HabitableCells, habRectStyle)...)
		colNodes := dom.NewNodes(numLabels(root.Cols)...)
		rowNodes := dom.NewNodes(numLabels(root.Rows)...)
		s.habLayers = append(s.habLayers, floorHabLayer{floorID: f.ID, hab: habNodes, colNodes: colNodes, rowNodes: rowNodes})

		endDrag := func() {
			if !s.isDragging || s.dragFloor != fIdx {
				return
			}
			s.isDragging = false
			root.saveFloor(*f) // una sola vez por trazo, no por celda
		}

		overlay := gridLinesOverlay(root.Cols, root.Rows).
			BindStylePropFunc("background-size", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("calc(100%% / %d) calc(100%% / %d)", root.Cols, root.Rows)
			})

		board := applyStyle(html.Div().Class("grid"), boardGridStyle(root.Cols, root.Rows, true)).
			BindStylePropFunc("grid-template-columns", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("repeat(%d, minmax(0, 1fr))", root.Cols)
			}).
			BindStylePropFunc("grid-template-rows", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("repeat(%d, minmax(0, 1fr))", root.Rows)
			}).
			BindStylePropFunc("aspect-ratio", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("%d / %d", root.Cols, root.Rows)
			}).
			BindStylePropFunc("background-size", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("calc(100%% / %d) calc(100%% / %d)", root.Cols, root.Rows)
			}).
			Child(
				html.Div().StyleProp("display", "contents").BindChildren(habNodes),
				overlay,
			).
			OnPointerDown(func(e dom.Event) {
				row, col, ok := eventCell(e, root.Cols, root.Rows)
				if !ok {
					return
				}
				coord := FormatCell(row, col)
				s.dragMode = !CellInList(f.HabitableCells, coord)
				s.isDragging = true
				s.dragFloor = fIdx
				s.lastRow, s.lastCol = row, col
				if s.dragMode {
					f.HabitableCells = AddCell(f.HabitableCells, coord)
				} else {
					f.HabitableCells = RemoveCell(f.HabitableCells, coord)
				}
				habNodes.Set(rectElements(f.HabitableCells, habRectStyle))
			}).
			OnPointerMove(func(e dom.Event) {
				if !s.isDragging || s.dragFloor != fIdx {
					return
				}
				row, col, ok := eventCell(e, root.Cols, root.Rows)
				if !ok || (row == s.lastRow && col == s.lastCol) {
					return
				}
				changed := false
				lineCells(s.lastRow, s.lastCol, row, col, func(r, c int) {
					coord := FormatCell(r, c)
					has := CellInList(f.HabitableCells, coord)
					if s.dragMode && !has {
						f.HabitableCells = AddCell(f.HabitableCells, coord)
						changed = true
					} else if !s.dragMode && has {
						f.HabitableCells = RemoveCell(f.HabitableCells, coord)
						changed = true
					}
				})
				s.lastRow, s.lastCol = row, col
				if changed {
					habNodes.Set(rectElements(f.HabitableCells, habRectStyle))
				}
			}).
			OnPointerUp(func(dom.Event) { endDrag() }).
			OnPointerLeave(func(dom.Event) { endDrag() })

		colLabels := applyStyle(html.Div(), "display: grid; font-size: 10px; font-weight: 700; color: var(--color-muted); text-align: center; line-height: 16px;").
			BindStylePropFunc("grid-template-columns", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("repeat(%d, minmax(0, 1fr))", root.Cols)
			}).
			BindChildren(colNodes)

		rowLabels := applyStyle(html.Div(), "display: grid; font-size: 10px; font-weight: 700; color: var(--color-muted); align-items: center; text-align: center;").
			BindStylePropFunc("grid-template-rows", func() string {
				_ = root.VerSig.Get()
				return fmt.Sprintf("repeat(%d, minmax(0, 1fr))", root.Rows)
			}).
			BindChildren(rowNodes)

		frame := applyStyle(html.Div(), "display: grid; grid-template-columns: 20px 1fr; grid-template-rows: 16px 1fr; gap: 4px; align-items: stretch;").
			Child(html.Span(), colLabels, rowLabels, board)

		cardFooter := html.Div().Class(clsFooter).
			Child(
				html.Button().Class(clsButton).Text(lang.Translate("Clear").String()).
					OnClick(func(dom.Event) {
						f.HabitableCells = nil
						habNodes.Set(nil)
						root.saveFloor(*f)
					}),
			)

		floorCard := html.Article().Class(clsFloor).
			Key(fmt.Sprintf("floor-%d-%s", s.boardGen, f.ID)).
			Child(cardHeader, frame, cardFooter)

		cards = append(cards, floorCard)
	}

	return cards
}
