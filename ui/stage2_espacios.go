package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/components/modaldialog"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/svg"
	"webtyp.com/widget"
)

const (
	toolMove  = "move"  // arrastrar el espacio (o grupo) seleccionado
	toolEdit  = "edit"  // añadir/quitar celdas del espacio seleccionado
	toolMulti = "multi" // marco para seleccionar y mover varios espacios juntos
)

const (
	dragNone     = 0
	dragPaint    = 1 // rectángulo para dibujar/quitar celdas de un espacio (D25)
	dragMarquee  = 3 // marco de selección múltiple de espacios
	dragMoveSet  = 4 // mover 1 o varios espacios seleccionados juntos
	dragPlanRect = 5 // rectángulo para marcar/quitar celdas útiles de la planta (D25)
)

const (
	habRectStyle     = "background: var(--color-primary); pointer-events: none;"
	roomsSubgridBase = "grid-row: 1 / -1; grid-column: 1 / -1; display: grid; grid-template-columns: subgrid; grid-template-rows: subgrid; z-index: 2; pointer-events: none;"
)

type movedRoom struct {
	room  RoomData
	cells []string // celdas desplazadas durante el arrastre
}

// Stage2Espacios es la etapa unificada «Planta y espacios» (D23): permite alternar entre
// editar espacios y editar la planta del edificio viendo siempre los espacios como referencia.
type Stage2Espacios struct {
	dom.Element
	Root *RootView

	editingPlan    bool
	editingPlanSig *dom.SignalBool

	Tool        string // toolMove, toolEdit o toolMulti (cambia desde la barra junto al box)
	IsDrafting  bool
	started     bool
	EditingID   string // el espacio guardado que se está editando; "" = uno nuevo
	pendingName string // nombre (único) del espacio nuevo ya enviado, mientras llega su id
	dirty       bool   // hubo cambios mientras llegaba ese id
	DraftName   string
	DraftType   string // "box", "shared", "store", "leased"
	DraftCells  []string

	selectedIDs []string
	movingGroup []movedRoom

	drag        boardDrag
	dragKind    int
	dragMode    bool
	sliderNodes *dom.SignalNodes
	boardGen    int
	boardCols   int
	boardRows   int
	formNodes   *dom.SignalNodes
	countNode   *dom.SignalString
	helpNode    *dom.SignalString

	confirm    *modaldialog.ModalDialog // «¿Eliminar «Psicología»?» antes de quitar un espacio
	deleteName *dom.SignalString
	deleteID   string
	inUse      *dom.SignalBool // el servidor respondió que el espacio tiene turnos o equipos: se ofrece desactivar (D21)

	floors []floorLayers // capas reactivas de cada piso en pantalla (solo rectángulos, 0 celdas DOM)
}

type floorLayers struct {
	floorID string
	hab     *dom.SignalNodes // celdas útiles de la planta (color primario en modo Planta, neutro en Espacios)
	rooms   *dom.SignalNodes // rellenos y contornos de espacios guardados (subgrid con widget.Receded en modo Planta)
	draft   *dom.SignalNodes // espacio(s) seleccionado(s) + mini-barra contextual + marco rectangular
	header  *dom.SignalNodes // cabecera de tarjeta (texto en Espacios, campo editable en Planta)
	footer  *dom.SignalNodes // pie de tarjeta (vacío en Espacios, botón Limpiar en Planta)
}

func (s *Stage2Espacios) hasAnyHabitable() bool {
	for i := range s.Root.Floors {
		if len(s.Root.Floors[i].HabitableCells) > 0 {
			return true
		}
	}
	return false
}

func (s *Stage2Espacios) helpText() string {
	if s.editingPlan {
		return lang.Translate("Drag a rectangle to mark or clear usable floor cells.").String()
	}
	return lang.Translate("Touch a space to move or edit it. Drag a rectangle on free cells to create a new space.").String()
}

func (s *Stage2Espacios) habStyle() string {
	if s.editingPlan {
		return habRectStyle
	}
	return planFree + " pointer-events: none;"
}

func (s *Stage2Espacios) setMode(plan bool) {
	if s.editingPlan == plan {
		return
	}
	s.editingPlan = plan
	if s.editingPlanSig != nil {
		s.editingPlanSig.Set(plan)
	}
	s.dragKind = dragNone
	s.drag.marqueeOn = false
	if plan {
		s.EditingID, s.pendingName, s.dirty = "", "", false
		s.DraftCells = nil
		s.selectedIDs = nil
		s.movingGroup = nil
	} else {
		if s.DraftName == "" {
			s.DraftName = s.newName()
		}
		s.IsDrafting = true
	}
	if s.helpNode != nil {
		s.helpNode.Set(s.helpText())
	}
	s.refresh()
}

func (s *Stage2Espacios) Render() *dom.Element {
	root := s.Root

	if s.Tool == "" {
		s.Tool = toolMove
	}
	if s.DraftType == "" {
		s.DraftType = RoomTypeBox
	}
	if !s.started {
		s.started = true
		s.IsDrafting = true
		s.editingPlan = !s.hasAnyHabitable()
	}
	if s.editingPlanSig == nil {
		s.editingPlanSig = dom.NewBool(s.editingPlan)
	} else {
		s.editingPlanSig.Set(s.editingPlan)
	}
	if s.DraftName == "" {
		s.DraftName = s.newName()
	}

	header := root.header(StagePlanSpaces)

	s.countNode = dom.NewString(s.spacesCountText())
	s.helpNode = dom.NewString(s.helpText())
	legendItem := func(swatch string, label lang.Text) *dom.Element {
		return html.Span().Class(clsLegendItem).Child(html.Span().Class(swatch), html.Span().Text(lang.Translate(label).String()))
	}
	legend := html.Div().Class(clsLegend).Child(
		html.Strong().BindText(s.countNode),
		legendItem(clsSwatchBox, "Clinical"),
		legendItem(clsSwatchShared, "Shared"),
		legendItem(clsSwatchStore, "Support"),
		legendItem(clsSwatchLeased, "Leased"),
		legendItem(clsSwatchFree, "Free"),
	)

	help := html.Div().Class(clsHelpLine).Child(html.Span().BindText(s.helpNode), legend)

	s.sliderNodes = dom.NewNodes(s.buildFloorCards()...)
	content := html.Div().Class(clsContent).Child(html.Div().Class(clsFloorStrip).BindChildren(s.sliderNodes))

	return html.Div().Class(clsStage).
		Child(header, help, content, s.deleteDialog())
}

// RenderAside devuelve el panel de propiedades y espacios desactivados para la tarjeta secundaria de platformd (D27).
func (s *Stage2Espacios) RenderAside() *dom.Element {
	if s.DraftType == "" {
		s.DraftType = RoomTypeBox
	}
	if s.DraftName == "" {
		s.DraftName = s.newName()
	}
	s.formNodes = dom.NewNodes(s.formPanels()...)
	return html.Aside().Class(clsAside).Child(
		html.Div().BindChildren(s.formNodes),
	)
}

func (s *Stage2Espacios) spacesCountText() string {
	return lang.Translate("Spaces").String() + ": " + fmt.Sprint(len(s.Root.Rooms))
}

func (s *Stage2Espacios) isInSelection(id string) bool {
	for _, sid := range s.selectedIDs {
		if sid == id {
			return true
		}
	}
	return false
}

// modeSwitcher es el selector segmentado «Espacios | Planta» arriba del panel derecho (D23).
func (s *Stage2Espacios) modeSwitcher() *dom.Element {
	mk := func(name string, label lang.Text, active bool, toPlan bool) *dom.Element {
		btn := html.Button().Class(clsSegItem).Attr("type", "button").Attr("name", name).
			Text(lang.Translate(label).String()).
			OnClick(func(dom.Event) { s.setMode(toPlan) })
		if active {
			btn.SetState(widget.Selected)
		}
		return btn
	}
	return html.Div().Class(clsSeg).Child(
		mk(ButtonModeSpaces, "Spaces", !s.editingPlan, false),
		mk(ButtonModePlan, "Floor plan", s.editingPlan, true),
	)
}

// buildPlanPanel es el panel derecho cuando está activo el modo «Editar planta» (D23).
func (s *Stage2Espacios) buildPlanPanel() *dom.Element {
	root := s.Root

	edgeCtrl := func(label lang.Text, edge string) *dom.Element {
		minus := html.Button().Class(clsSmallButton).Attr("type", "button").Text("−").
			OnClick(func(dom.Event) { root.ResizeEdge(edge, -1) })
		plus := html.Button().Class(clsSmallButton).Attr("type", "button").Text("+").
			OnClick(func(dom.Event) { root.ResizeEdge(edge, +1) })
		return html.Div().Class(clsAssignRow).Child(
			html.Span().Class(clsItemName).Text(lang.Translate(label).String()),
			minus,
			plus,
		)
	}

	sizeLabel := html.Strong().BindTextFunc(func() string {
		_ = root.VerSig.Get()
		return fmt.Sprint(root.Cols) + " × " + fmt.Sprint(root.Rows)
	})

	addFloor := html.Button().Class(clsButton).Attr("type", "button").Attr("name", ButtonAddFloor).
		Text("+ " + lang.Translate("Add floor").String()).
		OnClick(func(dom.Event) {
			root.AddFloor(lang.Translate("Floor", len(root.Floors)+1).String())
		})

	gridBlock := html.Div().Class(clsField).
		Child(
			html.Div().Class(clsAssignRow).Child(
				html.Span().Class(clsItemName).Text(lang.Translate("Building grid").String()),
				sizeLabel,
			),
			edgeCtrl(lang.Text("Top"), EdgeTop),
			edgeCtrl(lang.Text("Bottom"), EdgeBottom),
			edgeCtrl(lang.Text("Left"), EdgeLeft),
			edgeCtrl(lang.Text("Right"), EdgeRight),
		)

	return html.Div().Class(clsPanel).Child(
		s.modeSwitcher(),
		html.H3().Class(clsPanelTitle).Text(lang.Translate("Edit floor plan").String()),
		html.Span().Class(clsField).Text(lang.Translate("Drag a rectangle to mark or clear usable floor cells.").String()),
		addFloor,
		gridBlock,
	)
}

// buildForm es el panel del espacio seleccionado (o de la selección múltiple) en modo «Espacios».
func (s *Stage2Espacios) buildForm() *dom.Element {
	if s.editingPlan {
		return s.buildPlanPanel()
	}

	if len(s.selectedIDs) > 1 {
		return html.Div().Class(clsPanel).Child(
			s.modeSwitcher(),
			html.H3().Class(clsPanelTitle).Text(fmt.Sprint(len(s.selectedIDs))+" "+lang.Translate("selected spaces").String()),
			html.Span().Class(clsField).Text(lang.Translate("Drag any selected space to move them together.").String()),
			html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Clear selection").String()).
				OnClick(func(dom.Event) {
					s.selectedIDs = nil
					s.movingGroup = nil
					s.Tool = toolMove
					s.refresh()
				}),
		)
	}

	title := lang.Translate("New space").String()
	if s.EditingID != "" {
		title = lang.Translate("Edit space").String()
	}
	typeBtn := func(roomType string, label lang.Text) *dom.Element {
		btn := html.Button().Class(clsSegItem).Attr("type", "button").Attr("name", ButtonRoomType(roomType)).Text(lang.Translate(label).String())
		if s.DraftType == roomType {
			btn.SetState(widget.Selected)
		}
		return btn.OnClick(func(dom.Event) {
			s.DraftType = roomType
			s.commit()
			s.refresh()
		})
	}
	panel := html.Div().Class(clsPanel).Child(
		s.modeSwitcher(),
		html.H3().Class(clsPanelTitle).Text(title),
		html.Label().Class(clsField).Text(lang.Translate("Space name").String()).
			Child(html.Input("text").Class(clsInput).Attr("value", s.DraftName).
				OnChange(func(e dom.Event) {
					s.DraftName = e.TargetValue()
					s.commit()
					s.repaintDraft()
				})),
		html.Div().Class(clsField).Text(lang.Translate("Space type").String()).
			Child(html.Div().Class(clsSeg).Child(
				typeBtn(RoomTypeBox, "Clinical"),
				typeBtn(RoomTypeShared, "Shared"),
				typeBtn(RoomTypeStore, "Support"),
				typeBtn(RoomTypeLeased, "Leased"),
			)),
	)
	if s.EditingID != "" {
		id := s.EditingID
		// D33: acción de ciclo de vida separada visualmente del formulario de propiedades (room_type != is_active).
		panel.Child(html.Div().Class(clsFooter).Child(
			html.Button().Class(clsDanger).Attr("type", "button").Text(lang.Translate("Deactivate").String()).
				OnClick(func(dom.Event) {
					s.startNew()
					s.Root.deactivateRoom(id)
				}),
		))
	}
	return panel
}

// edit selecciona un espacio guardado para moverlo o editarlo.
func (s *Stage2Espacios) edit(rm RoomData) {
	s.EditingID, s.pendingName, s.dirty = rm.ID, "", false
	s.DraftName, s.DraftType = rm.Name, rm.RoomType
	s.DraftCells = append([]string(nil), rm.Cells...)
	s.selectedIDs = []string{rm.ID}
	s.IsDrafting = true
	for i := range s.Root.Floors {
		if s.Root.Floors[i].ID == rm.FloorID {
			s.Root.ActiveFloor = i
			break
		}
	}
	s.refresh()
}

// startNew deja el panel listo para dibujar otro espacio nuevo.
func (s *Stage2Espacios) startNew() {
	s.EditingID, s.pendingName, s.dirty = "", "", false
	s.DraftName = s.newName()
	s.DraftType = RoomTypeBox
	s.DraftCells = nil
	s.selectedIDs = nil
	s.movingGroup = nil
	s.Tool = toolEdit
	s.IsDrafting = true
	s.refresh()
}

func (s *Stage2Espacios) repaintDraft() {
	for _, fl := range s.floors {
		if s.Root.isActiveFloor(fl.floorID) {
			fl.draft.Set(s.draftElements())
		} else {
			fl.draft.Set(nil)
		}
	}
}

func (s *Stage2Espacios) floorByID(id string) *FloorData {
	for i := range s.Root.Floors {
		if s.Root.Floors[i].ID == id {
			return &s.Root.Floors[i]
		}
	}
	return nil
}

func (s *Stage2Espacios) floorHeaderElements(fl *FloorData) []*dom.Element {
	if s.editingPlan {
		return []*dom.Element{
			html.Span().Class(clsFloorBadge).Text(fmt.Sprint(fl.Position)),
			html.Label().Class(clsField).Text(lang.Translate("Floor name").String()).
				Attr("title", lang.Translate("The name shown on the map; change it and it is saved.").String()).
				Child(html.Input("text").Class(clsInput).Attr("value", fl.Name).
					Attr("placeholder", lang.Translate("e.g. Floor 1 · Reception").String()).
					OnChange(func(e dom.Event) {
						fl.Name = e.TargetValue()
						s.Root.saveFloor(*fl)
					})),
		}
	}
	return []*dom.Element{
		html.Span().Class(clsFloorBadge).Text(fmt.Sprint(fl.Position)),
		html.Span().Class(clsFloorName).Text(fl.Name),
	}
}

func (s *Stage2Espacios) floorFooterElements(fl *FloorData, habNodes *dom.SignalNodes) []*dom.Element {
	if !s.editingPlan {
		return nil
	}
	return []*dom.Element{
		html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Clear").String()).
			OnClick(func(dom.Event) {
				// Protege las celdas ocupadas por espacios activos (D26).
				var kept []string
				blocked := false
				for _, coord := range fl.HabitableCells {
					if FindRoomByCell(s.Root.Rooms, fl.ID, coord) != nil {
						kept = append(kept, coord)
						blocked = true
					}
				}
				if len(kept) != len(fl.HabitableCells) {
					fl.HabitableCells = kept
					habNodes.Set(rectElements(fl.HabitableCells, s.habStyle()))
					s.Root.saveFloor(*fl)
				}
				if blocked {
					s.Root.notify(msgtype.Info, lang.Translate("Move or remove spaces before trimming that area.").String())
				}
			}),
	}
}

func (s *Stage2Espacios) refresh() {
	s.resolvePending()
	if s.countNode != nil {
		s.countNode.Set(s.spacesCountText())
	}
	habSt := s.habStyle()
	for _, fl := range s.floors {
		if data := s.floorByID(fl.floorID); data != nil {
			fl.hab.Set(rectElements(data.HabitableCells, habSt))
			fl.header.Set(s.floorHeaderElements(data))
			fl.footer.Set(s.floorFooterElements(data, fl.hab))
		}
		fl.rooms.Set(s.savedRoomElements(fl.floorID))
		if s.Root.isActiveFloor(fl.floorID) {
			fl.draft.Set(s.draftElements())
		} else {
			fl.draft.Set(nil)
		}
	}
	if s.formNodes != nil {
		s.formNodes.Set(s.formPanels())
	}
}

func (s *Stage2Espacios) RebuildFloors() {
	root := s.Root
	if len(root.Floors) == 0 && !s.editingPlan {
		s.editingPlan = true
		if s.editingPlanSig != nil {
			s.editingPlanSig.Set(true)
		}
		if s.helpNode != nil {
			s.helpNode.Set(s.helpText())
		}
	}
	if s.sliderNodes != nil && len(s.floors) == len(root.shownFloors()) && s.boardCols == root.Cols && s.boardRows == root.Rows {
		same := true
		for idx, fIdx := range root.shownFloors() {
			if s.floors[idx].floorID != root.Floors[fIdx].ID {
				same = false
				break
			}
		}
		if same {
			s.refresh()
			return
		}
	}
	if s.countNode != nil {
		s.countNode.Set(s.spacesCountText())
	}
	if s.sliderNodes != nil {
		s.boardGen++
		s.sliderNodes.Set(s.buildFloorCards())
	}
	if s.formNodes != nil {
		s.formNodes.Set(s.formPanels())
	}
}

const draftFillStyle = "background: var(--color-accent-wash); pointer-events: none;"

func (s *Stage2Espacios) hiddenInSavedLayer(rmID string) bool {
	if s.editingPlan {
		return false
	}
	return s.isInSelection(rmID) || rmID == s.EditingID
}

func (s *Stage2Espacios) savedRoomElements(floorID string) []*dom.Element {
	root := s.Root
	var out []*dom.Element
	for i := range root.Rooms {
		rm := &root.Rooms[i]
		if rm.FloorID != floorID || s.hiddenInSavedLayer(rm.ID) {
			continue
		}
		fill := roomFill(rm.RoomType) + " pointer-events: none;"
		stroke := "var(--color-primary)"
		labelColor := ""
		if s.editingPlan {
			// Sobre el fondo primario de la planta, todos los espacios usan relleno claro y borde en contraste
			// (atenuados como conjunto por widget.Receded) para que cada box siga siendo nítido y reconocible.
			fill = "background: var(--color-surface); pointer-events: none;"
			stroke = "var(--color-on-primary)"
			labelColor = " color: var(--color-on-primary);"
		}
		out = append(out, rectElements(rm.Cells, fill)...)
		if perim := roomPerimeterSVG(rm.Cells, root.Cols, root.Rows, stroke, 2); perim != nil {
			out = append(out, perim)
		}
		out = append(out, roomLabelElementStyled(rm.ID, rm.Name, rm.Cells, 2, labelColor))
	}
	return out
}

func roomLabelElement(keyPrefix, name string, cells []string, zIndex int) *dom.Element {
	return roomLabelElementStyled(keyPrefix, name, cells, zIndex, "")
}

func roomLabelElementStyled(keyPrefix, name string, cells []string, zIndex int, extraStyle string) *dom.Element {
	rc, ok := bestRoomRect(parseCells(cells))
	if !ok {
		return html.Span()
	}
	return applyStyle(html.Div().Attr("aria-hidden", "true").
		Key(fmt.Sprintf("%s-%s-%d,%d,%d,%d", keyPrefix, name, rc.Col, rc.Row, rc.W, rc.H)).
		Child(applyStyle(html.Span().Text(name), roomNameEllipsis)),
		fmt.Sprintf("grid-row: %d / span %d; grid-column: %d / span %d; ", rc.Row, rc.H, rc.Col, rc.W)+roomOutline+extraStyle+fmt.Sprintf(" z-index: %d;", zIndex))
}

// boxContextBar dibuja la mini-barra de iconos (Mover, Editar celdas, Selección múltiple, Eliminar)
// pegada justo encima (o debajo si está en la fila 1) del espacio seleccionado.
func (s *Stage2Espacios) boxContextBar(coords []string) *dom.Element {
	cells := parseCells(coords)
	if len(cells) == 0 || s.Root.Cols <= 0 || s.Root.Rows <= 0 {
		return nil
	}
	minR, maxR, minC, maxC := cells[0].Row, cells[0].Row, cells[0].Col, cells[0].Col
	for _, c := range cells {
		if c.Row < minR {
			minR = c.Row
		}
		if c.Row > maxR {
			maxR = c.Row
		}
		if c.Col < minC {
			minC = c.Col
		}
		if c.Col > maxC {
			maxC = c.Col
		}
	}

	mkBtn := func(iconID string, title lang.Text, active bool, fn func()) *dom.Element {
		btn := html.Button().Class(clsBoxBtn).Attr("type", "button").
			Attr("title", lang.Translate(title).String()).
			Attr("aria-label", lang.Translate(title).String()).
			Child(svg.Icon(iconID).Render(clsBoxIcon)).
			OnPointerDown(func(e dom.Event) { e.StopPropagation() }).
			OnClick(func(e dom.Event) {
				e.StopPropagation()
				fn()
			})
		if active {
			btn.SetState(widget.Selected)
		}
		return btn
	}

	bar := html.Div().Class(clsBoxBar).
		OnPointerDown(func(e dom.Event) { e.StopPropagation() }).
		Child(
			mkBtn(iconMove, "Move", s.Tool == toolMove, func() {
				s.Tool = toolMove
				s.repaintDraft()
			}),
			mkBtn(iconEdit, "Edit cells", s.Tool == toolEdit, func() {
				s.Tool = toolEdit
				s.repaintDraft()
			}),
			mkBtn(iconMulti, "Select multiple", s.Tool == toolMulti, func() {
				s.Tool = toolMulti
				s.repaintDraft()
			}),
		)
	if s.EditingID != "" && len(s.selectedIDs) <= 1 {
		delID, delName := s.EditingID, s.DraftName
		bar.Child(mkBtn(iconTrash, "Delete", false, func() {
			s.askDelete(RoomData{ID: delID, Name: delName})
		}))
	}

	// Posición en porcentaje sobre el tablero: encima del box (o debajo si está pegado arriba).
	leftPct := float64(minC-1+maxC) / 2.0 / float64(s.Root.Cols) * 100.0
	if leftPct < 24 {
		leftPct = 24
	}
	if leftPct > 76 {
		leftPct = 76
	}
	var pos string
	if minR <= 3 {
		topPct := float64(maxR) / float64(s.Root.Rows) * 100.0
		pos = fmt.Sprintf("position: absolute; left: %.2f%%; top: %.2f%%; transform: translate(-50%%, 6px); z-index: 6; pointer-events: auto;", leftPct, topPct)
	} else {
		topPct := float64(minR-1) / float64(s.Root.Rows) * 100.0
		pos = fmt.Sprintf("position: absolute; left: %.2f%%; top: %.2f%%; transform: translate(-50%%, calc(-100%% - 6px)); z-index: 6; pointer-events: auto;", leftPct, topPct)
	}
	return applyStyle(bar, pos)
}

func (s *Stage2Espacios) draftElements() []*dom.Element {
	if s.editingPlan {
		if mq := s.drag.marqueeElement(); mq != nil {
			return []*dom.Element{mq}
		}
		return nil
	}

	root := s.Root
	var out []*dom.Element

	// Durante un arrastre de 1 o varios boxes, muestra las posiciones en vivo (sin barra flotante encima del cursor).
	if len(s.movingGroup) > 0 {
		for _, mr := range s.movingGroup {
			out = append(out, rectElements(mr.cells, draftFillStyle)...)
			if perim := roomPerimeterSVG(mr.cells, root.Cols, root.Rows, "var(--color-accent)", 3); perim != nil {
				out = append(out, perim)
			}
			out = append(out, roomLabelElement("mv-"+mr.room.ID, mr.room.Name, mr.cells, 3))
		}
		return out
	}

	if len(s.selectedIDs) > 1 {
		var allCells []string
		for i := range root.Rooms {
			rm := &root.Rooms[i]
			if !s.isInSelection(rm.ID) || !root.isActiveFloor(rm.FloorID) {
				continue
			}
			allCells = append(allCells, rm.Cells...)
			out = append(out, rectElements(rm.Cells, draftFillStyle)...)
			if perim := roomPerimeterSVG(rm.Cells, root.Cols, root.Rows, "var(--color-accent)", 3); perim != nil {
				out = append(out, perim)
			}
			out = append(out, roomLabelElement("sel-"+rm.ID, rm.Name, rm.Cells, 3))
		}
		if mq := s.drag.marqueeElement(); mq != nil {
			out = append(out, mq)
		} else if bar := s.boxContextBar(allCells); bar != nil {
			out = append(out, bar)
		}
		return out
	}

	if len(s.DraftCells) > 0 {
		out = rectElements(s.DraftCells, draftFillStyle)
		if perim := roomPerimeterSVG(s.DraftCells, root.Cols, root.Rows, "var(--color-accent)", 3); perim != nil {
			out = append(out, perim)
		}
		out = append(out, roomLabelElement("selected", s.DraftName, s.DraftCells, 3))
		if s.dragKind == dragNone {
			if bar := s.boxContextBar(s.DraftCells); bar != nil {
				out = append(out, bar)
			}
		}
	}

	if mq := s.drag.marqueeElement(); mq != nil {
		out = append(out, mq)
	}
	return out
}

func (s *Stage2Espacios) buildFloorCards() []*dom.Element {
	root := s.Root
	s.boardCols, s.boardRows = root.Cols, root.Rows
	var cards []*dom.Element
	s.floors = s.floors[:0]
	habSt := s.habStyle()

	for _, i := range root.shownFloors() {
		fl := &root.Floors[i]
		fIdx := i

		floorCard := html.Article().Class(clsFloor)
		headerNodes := dom.NewNodes(s.floorHeaderElements(fl)...)
		fHeader := html.Div().Class(clsFloorHeader).BindChildren(headerNodes)

		habNodes := dom.NewNodes(rectElements(fl.HabitableCells, habSt)...)
		roomsNodes := dom.NewNodes(s.savedRoomElements(fl.ID)...)
		var initDraft []*dom.Element
		if root.isActiveFloor(fl.ID) {
			initDraft = s.draftElements()
		}
		draftNodes := dom.NewNodes(initDraft...)
		footerNodes := dom.NewNodes(s.floorFooterElements(fl, habNodes)...)
		fFooter := html.Div().Class(clsFooter).BindChildren(footerNodes)

		s.floors = append(s.floors, floorLayers{
			floorID: fl.ID,
			hab:     habNodes,
			rooms:   roomsNodes,
			draft:   draftNodes,
			header:  headerNodes,
			footer:  footerNodes,
		})

		roomsLayer := applyStyle(
			html.Div().Class(clsRoomLayer).BindState(widget.Receded, s.editingPlanSig),
			roomsSubgridBase,
		).BindChildren(roomsNodes)

		board := applyStyle(html.Div().Class("grid", clsBoard), boardGridStyle(root.Cols, root.Rows, true)).
			Child(
				html.Div().StyleProp("display", "contents").BindChildren(habNodes),
				gridLinesOverlay(root.Cols, root.Rows),
				roomsLayer,
				html.Div().StyleProp("display", "contents").BindChildren(draftNodes),
			)

		board.OnPointerDown(func(e dom.Event) {
			row, col, ok := eventCell(e, root.Cols, root.Rows)
			if !ok {
				return
			}
			coord := FormatCell(row, col)
			if root.ActiveFloor != fIdx {
				root.ActiveFloor = fIdx
				s.selectedIDs = nil
				s.movingGroup = nil
			}

			// Modo Editar planta: arrastre rectangular único para marcar o quitar celdas útiles (D25).
			if s.editingPlan {
				s.dragKind = dragPlanRect
				s.dragMode = !CellInList(fl.HabitableCells, coord)
				s.drag.beginMarquee(row, col)
				s.repaintDraft()
				return
			}

			if !s.IsDrafting {
				return
			}

			hit := FindRoomByCell(root.Rooms, fl.ID, coord)

			// 1. Modo selección múltiple (marco): arrastrar en vacío dibuja marco; tocar un box mueve el grupo.
			if s.Tool == toolMulti {
				if hit != nil {
					if !s.isInSelection(hit.ID) {
						s.selectedIDs = append(s.selectedIDs, hit.ID)
						s.syncSingleEdit()
						s.refresh()
					}
					s.startGroupMove(fl, row, col)
					return
				}
				s.dragKind = dragMarquee
				s.drag.beginMarquee(row, col)
				s.repaintDraft()
				return
			}

			// 2. Si tocó un espacio ya guardado:
			if hit != nil {
				if hit.ID != s.EditingID {
					// Seleccionar este espacio (muestra la barra contextual junto a él) y listo para moverlo.
					s.Tool = toolMove
					s.edit(*hit)
					s.startGroupMove(fl, row, col)
					return
				}
				// Ya es el espacio seleccionado: si está en Editar celdas, arrastra rectángulo para quitar; si está en Mover, arrastra el box.
				if s.Tool == toolEdit {
					s.dragKind = dragPaint
					s.dragMode = false
					s.drag.beginMarquee(row, col)
					s.repaintDraft()
					return
				}
				s.startGroupMove(fl, row, col)
				return
			}

			// 3. Tocó fuera de cualquier box (celda libre habitable): crea un box nuevo o extiende con arrastre rectangular (D25).
			if !CellInList(fl.HabitableCells, coord) {
				return
			}
			isDrafted := CellInList(s.DraftCells, coord)
			needNew := s.Tool != toolEdit || (!isDrafted && len(s.DraftCells) > 0 && !touches(s.DraftCells, coord))
			s.dragKind = dragPaint
			s.dragMode = !isDrafted
			s.drag.beginMarquee(row, col)
			if needNew {
				s.EditingID, s.pendingName, s.dirty = "", "", false
				s.DraftName = s.newName()
				s.DraftType = RoomTypeBox
				s.DraftCells = nil
				s.selectedIDs = nil
				s.movingGroup = nil
				s.Tool = toolEdit
				s.IsDrafting = true
			}
			s.repaintDraft()
		}).
			OnPointerMove(func(e dom.Event) {
				if s.dragKind == dragNone || root.ActiveFloor != fIdx {
					return
				}
				row, col, ok := eventCell(e, root.Cols, root.Rows)
				_, _, changedStep := s.drag.step(row, col)
				if !ok || !changedStep {
					return
				}
				switch s.dragKind {
				case dragMoveSet:
					dr, dc := s.drag.delta(row, col)
					s.applyGroupMove(fl, dr, dc)
				case dragMarquee, dragPaint, dragPlanRect:
					s.drag.mqR1, s.drag.mqC1 = row, col
					s.repaintDraft()
				}
			}).
			OnPointerUp(func(dom.Event) { s.endStroke(fl, habNodes) }).
			OnPointerLeave(func(dom.Event) { s.endStroke(fl, habNodes) })

		floorCard.Key(fmt.Sprintf("floor-s2-%d-%s-%dx%d", s.boardGen, fl.ID, root.Cols, root.Rows)).
			Child(fHeader, numberedBoardFrame(root.Cols, root.Rows, board), fFooter)

		cards = append(cards, floorCard)
	}

	return cards
}

func (s *Stage2Espacios) startGroupMove(fl *FloorData, row, col int) {
	s.dragKind = dragMoveSet
	s.drag.begin(row, col)
	s.movingGroup = s.movingGroup[:0]
	for i := range s.Root.Rooms {
		rm := s.Root.Rooms[i]
		if rm.FloorID == fl.ID && s.isInSelection(rm.ID) {
			s.movingGroup = append(s.movingGroup, movedRoom{room: rm, cells: append([]string(nil), rm.Cells...)})
		}
	}
}

func (s *Stage2Espacios) syncSingleEdit() {
	if len(s.selectedIDs) == 1 {
		for _, rm := range s.Root.Rooms {
			if rm.ID == s.selectedIDs[0] {
				s.EditingID = rm.ID
				s.DraftName, s.DraftType = rm.Name, rm.RoomType
				s.DraftCells = append([]string(nil), rm.Cells...)
				return
			}
		}
	}
	s.EditingID = ""
}

func (s *Stage2Espacios) applyGroupMove(fl *FloorData, dRow, dCol int) {
	root := s.Root
	next := make([][]string, len(s.movingGroup))
	allowed := func(coord string) bool {
		if !CellInList(fl.HabitableCells, coord) {
			return false
		}
		other := FindRoomByCell(root.Rooms, fl.ID, coord)
		return other == nil || s.isInSelection(other.ID)
	}
	for idx, mr := range s.movingGroup {
		shifted, ok := shiftCoords(mr.room.Cells, dRow, dCol, root.Rows, root.Cols, allowed)
		if !ok {
			return
		}
		next[idx] = shifted
	}
	for i := range s.movingGroup {
		s.movingGroup[i].cells = next[i]
	}
	s.drag.moved = dRow != 0 || dCol != 0
	s.repaintDraft()
}

func (s *Stage2Espacios) endStroke(fl *FloorData, habNodes *dom.SignalNodes) {
	kind := s.dragKind
	if kind == dragNone {
		return
	}
	s.dragKind = dragNone
	switch kind {
	case dragPlanRect:
		s.drag.marqueeOn = false
		changed := false
		blocked := false
		s.drag.forEachMarquee(func(r, c int) {
			coord := FormatCell(r, c)
			has := CellInList(fl.HabitableCells, coord)
			if s.dragMode {
				if !has {
					fl.HabitableCells = AddCell(fl.HabitableCells, coord)
					changed = true
				}
			} else if has {
				if FindRoomByCell(s.Root.Rooms, fl.ID, coord) != nil {
					blocked = true
					return
				}
				fl.HabitableCells = RemoveCell(fl.HabitableCells, coord)
				changed = true
			}
		})
		if changed {
			habNodes.Set(rectElements(fl.HabitableCells, s.habStyle()))
			s.Root.saveFloor(*fl)
		}
		if blocked {
			s.Root.notify(msgtype.Info, lang.Translate("Move or remove spaces before trimming that area.").String())
		}
		s.repaintDraft()
	case dragMarquee:
		s.drag.marqueeOn = false
		s.selectedIDs = nil
		for _, rm := range s.Root.Rooms {
			if rm.FloorID == fl.ID && s.drag.inMarquee(rm.Cells) {
				s.selectedIDs = append(s.selectedIDs, rm.ID)
			}
		}
		s.syncSingleEdit()
		s.refresh()
	case dragMoveSet:
		if s.drag.moved && len(s.movingGroup) > 0 {
			dr, dc := s.drag.delta(s.drag.lastRow, s.drag.lastCol)
			updated := make([]RoomData, 0, len(s.movingGroup))
			var movedArts []ArtifactData
			for _, mr := range s.movingGroup {
				rm := mr.room
				rm.Cells = mr.cells
				updated = append(updated, rm)
				if rm.ID == s.EditingID {
					s.DraftCells = append([]string(nil), rm.Cells...)
				}
				for _, a := range s.Root.Artifacts {
					if a.RoomID == rm.ID {
						if shifted, ok := shiftCoords([]string{a.Cell}, dr, dc, s.Root.Rows, s.Root.Cols, nil); ok {
							a.Cell = shifted[0]
							movedArts = append(movedArts, a)
						}
					}
				}
			}
			s.movingGroup = nil
			if len(movedArts) > 0 {
				s.Root.saveArtifactsBatch(movedArts)
			}
			s.Root.saveRoomsBatch(updated)
		} else {
			s.movingGroup = nil
			s.repaintDraft()
		}
	case dragPaint:
		s.drag.marqueeOn = false
		s.drag.forEachMarquee(func(r, c int) {
			coord := FormatCell(r, c)
			if !CellInList(fl.HabitableCells, coord) || s.otherRoom(fl.ID, coord) != nil {
				return
			}
			has := CellInList(s.DraftCells, coord)
			if s.dragMode && !has {
				s.DraftCells = AddCell(s.DraftCells, coord)
			} else if !s.dragMode && has && len(s.DraftCells) > 1 {
				s.DraftCells = RemoveCell(s.DraftCells, coord)
			}
		})
		s.commit()
		s.repaintDraft()
	}
}

func (s *Stage2Espacios) commit() {
	root := s.Root
	if len(s.DraftCells) == 0 || len(root.Floors) == 0 {
		return
	}
	if s.EditingID == "" && s.pendingName != "" {
		s.dirty = true
		return
	}
	if s.EditingID == "" {
		s.pendingName = s.DraftName
	}
	root.saveRoom(RoomData{
		ID:       s.EditingID,
		FloorID:  root.Floors[root.ActiveFloor].ID,
		Name:     s.DraftName,
		RoomType: s.DraftType,
		Cells:    s.DraftCells,
	})
}

// resolvePending encuentra, al releer, el espacio nuevo recién guardado por su nombre (único entre los activos) y lo
// deja en edición.
func (s *Stage2Espacios) resolvePending() {
	if s.pendingName == "" {
		return
	}
	for _, rm := range s.Root.Rooms {
		if rm.Name == s.pendingName {
			s.EditingID, s.pendingName = rm.ID, ""
			s.selectedIDs = []string{rm.ID}
			if s.dirty {
				s.dirty = false
				s.commit()
			}
			return
		}
	}
}

// newName propone para un espacio nuevo «Box N» con un N que ningún espacio activo usa (el nombre es único, D19).
func (s *Stage2Espacios) newName() string {
	for n := len(s.Root.Rooms) + 1; ; n++ {
		name := "Box " + itoaUI(n)
		taken := false
		for _, rm := range s.Root.Rooms {
			if rm.Name == name {
				taken = true
				break
			}
		}
		if !taken {
			return name
		}
	}
}

func (s *Stage2Espacios) otherRoom(floorID, coord string) *RoomData {
	rm := FindRoomByCell(s.Root.Rooms, floorID, coord)
	if rm == nil || rm.ID == s.EditingID {
		return nil
	}
	return rm
}

func touches(cells []string, coord string) bool {
	c, ok := roomlayout.ParseCell(coord)
	if !ok {
		return false
	}
	for _, s := range cells {
		o, ok := roomlayout.ParseCell(s)
		if ok && (o.Col == c.Col && (o.Row == c.Row-1 || o.Row == c.Row+1) || o.Row == c.Row && (o.Col == c.Col-1 || o.Col == c.Col+1)) {
			return true
		}
	}
	return false
}

func (s *Stage2Espacios) deleteDialog() *dom.Element {
	if s.deleteName == nil {
		s.deleteName = dom.NewString("")
	}
	if s.inUse == nil {
		s.inUse = dom.NewBool(false)
	}
	msg := html.P().BindTextFunc(func() string {
		if s.inUse.Get() {
			return "«" + s.deleteName.Get() + "»: " + lang.Translate("it has shifts or equipment. Deactivate it while it is being remodeled?").String()
		}
		return lang.Translate("Delete").String() + " «" + s.deleteName.Get() + "»?"
	})
	cancel := html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Cancel").String()).
		OnClick(func(dom.Event) { s.confirm.Close() })
	ok := html.Button().Class(clsDelete).Attr("type", "button").BindTextFunc(func() string {
		if s.inUse.Get() {
			return lang.Translate("Deactivate").String()
		}
		return lang.Translate("Delete").String()
	}).OnClick(func(dom.Event) {
		if s.EditingID == s.deleteID {
			s.startNew()
		}
		if s.inUse.Get() {
			s.confirm.Close()
			s.Root.deactivateRoom(s.deleteID)
			return
		}
		s.Root.deleteRoom(s.deleteID, func() {
			s.inUse.Set(true)
			s.confirm.Open()
		})
		s.confirm.Close()
	})
	s.confirm = &modaldialog.ModalDialog{
		Title:     "Confirm",
		HideClose: true,
		Content:   html.Div().Class(clsPanel).Child(msg, html.Div().Class(clsActions).Child(cancel, ok)),
	}
	return html.Div().Child(s.confirm)
}

// askDelete pregunta antes de borrar un espacio; si el servidor responde que está en uso, la misma ventana vuelve a
// abrirse ofreciendo desactivarlo.
func (s *Stage2Espacios) askDelete(rm RoomData) {
	s.deleteID = rm.ID
	s.deleteName.Set(rm.Name)
	s.inUse.Set(false)
	s.confirm.Open()
}

// formPanels es la columna lateral: el panel del modo activo y, en Espacios, la lista de desactivados (D21).
func (s *Stage2Espacios) formPanels() []*dom.Element {
	if s.editingPlan {
		return []*dom.Element{s.buildForm()}
	}
	return []*dom.Element{s.buildForm(), s.inactivePanel()}
}

// inactivePanel lista los espacios desactivados (por remodelación), que no se dibujan: se pueden reactivar o eliminar.
func (s *Stage2Espacios) inactivePanel() *dom.Element {
	panel := html.Div().Class(clsPanel).Child(
		html.Span().Class(clsPanelTitle).Text(lang.Translate("Deactivated spaces").String() + ": " + fmt.Sprint(len(s.Root.Inactive))))
	if len(s.Root.Inactive) == 0 {
		return panel.Child(html.Span().Class(clsField).Text(lang.Translate("None").String()))
	}
	for _, rm := range s.Root.Inactive {
		room := rm
		panel.Child(html.Div().Class(clsItem).Child(
			html.Span().Class(clsItemName).Text(room.Name),
			html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Reactivate").String()).
				OnClick(func(dom.Event) { s.Root.reactivateRoom(room.ID) }),
			html.Button().Class(clsDanger).Attr("type", "button").Text(lang.Translate("Delete").String()).
				OnClick(func(dom.Event) { s.askDelete(room) }),
		))
	}
	return panel
}

func itoaUI(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
