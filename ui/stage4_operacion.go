package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/segmentedcontrol"
	"webtyp.com/components/selectsearch"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/msgtype"
	"webtyp.com/time"
	"webtyp.com/widget"
)

type Stage4Operacion struct {
	dom.Element
	Root *RootView

	Mode             string // "plan", "now"
	PlanPeriod       string // "week", "month"
	NowDay           int    // 1=Lun .. 6=Sáb
	NowShift         string // "morning", "afternoon"
	Layer            string // "occupancy", "equipment"
	SelectedRoomID   string
	SelectedDoctorID string
	sliderNodes      *dom.SignalNodes
	toolbarNodes     *dom.SignalNodes // la barra de opciones (rerender)
	guideNodes       *dom.SignalNodes // guía contextual paso a paso (como .help en Operacion.dc.html)
	picker           *selectsearch.SelectSearch
	pickerShown      bool
	asideNodes       *dom.SignalNodes         // el panel lateral (rebuildAside)
	addOccupant      *modaldialog.ModalDialog // «+ Agregar profesional»: el alta del módulo dueño (Steps.NewOccupant)
	addOccupantNodes *dom.SignalNodes
	assignModal      *modaldialog.ModalDialog // diálogo de asignar profesional → especialidad → días × mañana/tarde (D8, D9)
	assignNodes      *dom.SignalNodes
	assignGridNodes  *dom.SignalNodes
	assignRoomID     string
	assignDocID      string
	assignCatID      string
	assignSlots      [6][2]bool // [day-1][0=morning, 1=afternoon]
	editShiftModal   *modaldialog.ModalDialog
	editShiftNodes   *dom.SignalNodes
	editShiftID      string
	editShiftOcc     string
	editShiftRoomID  string
	editShiftDay     int
	editShiftStart   string
	editShiftEnd     string
}

func (s *Stage4Operacion) Render() *dom.Element {
	if s.Mode == "" {
		s.Mode = "plan"
	}
	if s.PlanPeriod == "" {
		s.PlanPeriod = "week"
	}
	if s.NowDay == 0 {
		s.NowDay = 1 // Lunes
	}
	if s.NowShift == "" {
		s.NowShift = "morning"
	}
	if s.Layer == "" {
		s.Layer = "occupancy"
	}

	s.toolbarNodes = dom.NewNodes(s.toolbar()...)
	toolbar := html.Div().BindChildren(s.toolbarNodes)

	columns := html.Div().Class(clsColumns)

	// Left: Content (Contextual Guide + Legend + Floor Map Canvas)
	content := html.Div().Class(clsContent)
	s.guideNodes = dom.NewNodes(s.buildGuide())
	guideHost := html.Div().BindChildren(s.guideNodes)
	legend := html.Div().Class(clsLegend).Child(
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsSwatchBox), html.Span().Text(lang.Translate("Occupied").String())),
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsSwatchFree), html.Span().Text(lang.Translate("Free").String())),
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsAlertDot), html.Span().Text(lang.Translate("Shifts overlap").String())),
	)
	s.sliderNodes = dom.NewNodes(s.buildFloorCards()...)
	slider := html.Div().Class(clsFloorStrip).BindChildren(s.sliderNodes)
	content.Child(guideHost, legend, slider)

	// Right: Aside (Selected Room Detail OR Doctors & Alerts): su propia región, que Refresh vuelve a armar.
	s.asideNodes = dom.NewNodes(s.asideContent()...)
	aside := html.Aside().Class(clsAside).Child(html.Div().BindChildren(s.asideNodes), s.professionalsPanel())

	columns.Child(content, aside)

	layout := html.Div().Class(clsStage).
		Child(toolbar, columns, s.addOccupantDialog(), s.assignDialog(), s.editShiftDialog())

	return layout
}

// toolbar es la barra de «Operación» en una fila (dos si no cabe): Planificar/Ahora, el período o el día, la capa y
// «Configurar mapa». Tiene su propia región: cambiar una opción la vuelve a armar junto con los pisos (rerender).
func (s *Stage4Operacion) toolbar() []*dom.Element {
	root := s.Root
	modeSeg := &segmentedcontrol.SegmentedControl{
		Options: []segmentedcontrol.Option{
			{Value: "plan", Label: "Plan"},
			{Value: "now", Label: "Now"},
		},
		Selected: s.Mode,
		OnChange: func(val string) {
			s.Mode = val
			s.rerender()
		},
	}

	configBtn := html.Button().Class(clsButton).Attr("type", "button").Attr("name", ButtonConfigureMap).
		Child(
			html.Span().Class("icon-gear").Text("⚙"),
			html.Span().Text(lang.Translate("Configure map").String()),
		).
		OnClick(func(dom.Event) {
			root.GoToStage(0)
		})

	toolbar := html.Div().Class(clsToolbar).Child(modeSeg)

	if s.Mode == "plan" {
		periodSeg := &segmentedcontrol.SegmentedControl{
			Options: []segmentedcontrol.Option{
				{Value: "week", Label: "Week"},
				{Value: "month", Label: "Month"},
			},
			Selected: s.PlanPeriod,
			OnChange: func(val string) {
				s.PlanPeriod = val
				s.rerender()
			},
		}

		totalBlocks, occBlocks := s.occupancyStats()
		occPct := 0
		if totalBlocks > 0 {
			occPct = (occBlocks * 100) / totalBlocks
		}
		freeBlocks := totalBlocks - occBlocks
		if freeBlocks < 0 {
			freeBlocks = 0
		}

		stats := html.Div().Class("stats").
			Child(
				html.Span().Child(html.Span().Text(lang.Translate("Occupancy").String()+": "), html.Strong().Text(fmt.Sprint(occPct)+"%")),
				html.Span().Text(" · "),
				html.Span().Child(html.Strong().Text(fmt.Sprint(freeBlocks)), html.Span().Text(" "+lang.Translate("free blocks").String())),
			)

		toolbar.Child(periodSeg, stats)
	} else {
		// "now" mode: Day chips + Shift toggle
		dayChips := html.Div().Class(clsSeg)
		dayNames := []string{"Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"}
		for i, name := range dayNames {
			dayIdx := i + 1
			chip := html.Button().Class(clsSegItem).Attr("type", "button")
			if s.NowDay == dayIdx {
				chip.SetState(widget.Selected)
			}
			chip.Text(name).OnClick(func(dom.Event) {
				s.NowDay = dayIdx
				s.rerender()
			})
			dayChips.Child(chip)
		}

		shiftSeg := &segmentedcontrol.SegmentedControl{
			Options: []segmentedcontrol.Option{
				{Value: "morning", Label: "Morning"},
				{Value: "afternoon", Label: "Afternoon"},
			},
			Selected: s.NowShift,
			OnChange: func(val string) {
				s.NowShift = val
				s.rerender()
			},
		}

		toolbar.Child(dayChips, shiftSeg)
	}

	// Layer switch (Ocupación / Funcionamiento)
	layerSeg := &segmentedcontrol.SegmentedControl{
		Options: []segmentedcontrol.Option{
			{Value: "occupancy", Label: "Occupancy"},
			{Value: "equipment", Label: "Functioning"},
		},
		Selected: s.Layer,
		OnChange: func(val string) {
			s.Layer = val
			s.rerender()
		},
	}
	toolbar.Child(layerSeg, html.Div().Class(clsActions).Child(configBtn))

	return []*dom.Element{toolbar}
}

// rerender vuelve a dibujar lo que depende de las opciones de la barra: la barra, los pisos y el panel lateral.
// Antes las opciones llamaban a Refresh, que no rehacía la barra ni los pisos, y cambiar de modo no se veía.
func (s *Stage4Operacion) rerender() {
	s.RebuildFloors()
	s.rebuildAside()
}

// rebuildAside vuelve a armar el panel lateral: el espacio tocado, o profesionales y alertas.
func (s *Stage4Operacion) rebuildAside() {
	if s.asideNodes != nil {
		s.asideNodes.Set(s.asideContent())
	}
	if s.picker != nil && s.pickerShown {
		s.picker.SetOptions(s.professionalOptions())
	}
}

// asideContent es el panel lateral enfocado (como la referencia Operacion.dc.html): con un espacio seleccionado muestra
// su grilla semanal 6×2 para editar/mover turnos al instante; sin selección muestra las alertas con scroll interno.
func (s *Stage4Operacion) asideContent() []*dom.Element {
	for i := range s.Root.Rooms {
		if s.Root.Rooms[i].ID == s.SelectedRoomID && s.SelectedRoomID != "" {
			return []*dom.Element{s.renderRoomDetailPanel(&s.Root.Rooms[i])}
		}
	}
	return []*dom.Element{s.renderAlertsPanel()}
}

func (s *Stage4Operacion) RebuildFloors() {
	if s.toolbarNodes != nil {
		s.toolbarNodes.Set(s.toolbar())
	}
	if s.guideNodes != nil {
		s.guideNodes.Set([]*dom.Element{s.buildGuide()})
	}
	if s.sliderNodes != nil {
		s.sliderNodes.Set(s.buildFloorCards())
	}
}

// buildGuide muestra en una línea contextual qué hacer a continuación (como el banner .help de Operacion.dc.html).
func (s *Stage4Operacion) buildGuide() *dom.Element {
	root := s.Root
	var title, msg string
	switch {
	case s.SelectedRoomID != "":
		rName := root.roomName(s.SelectedRoomID)
		if root.hasConflict(s.SelectedRoomID) {
			title = rName + " (choque de turnos): "
			msg = "los bloques en rojo tienen dos profesionales a la vez. Toca un nombre en rojo a la derecha para moverlo a otra sala u horario, o pulsa ✕ para quitarlo."
		} else {
			title = rName + ": "
			msg = "toca un profesional a la derecha para moverlo de sala, día u horario, o toca «Libre» para asignar uno en ese bloque."
		}
	case s.SelectedDoctorID != "":
		docName := ""
		for _, d := range root.Doctors {
			if d.ID == s.SelectedDoctorID {
				docName = d.Name
				break
			}
		}
		title = docName + ": "
		msg = "las salas resaltadas muestran dónde trabaja. Toca una sala del mapa para ver o ajustar su horario."
	case len(root.shiftConflicts()) > 0:
		title = "Cómo resolver los choques: "
		msg = "1) Toca una alerta roja a la derecha (o una sala con punto rojo) · 2) En la grilla semanal, toca un nombre en el bloque rojo para moverlo a otra sala u horario."
	default:
		title = "Para empezar: "
		msg = "toca una sala del mapa para ver y editar su semana, o elige un profesional a la derecha para ver dónde trabaja."
	}
	return html.Div().Class(clsGuide).Child(
		html.Span().Child(html.Strong().Text(title), html.Span().Text(msg)),
	)
}

// occupancyStats cuenta los bloques de media jornada abiertos y los ocupados en todas las salas activas, con la misma
// regla que la semana mini de cada box (un bloque con turnos en choque cuenta como 1 bloque ocupado).
func (s *Stage4Operacion) occupancyStats() (total, occupied int) {
	for i := range s.Root.Rooms {
		t, o := s.roomOccupancyBlocks(s.Root.Rooms[i].ID)
		total += t
		occupied += o
	}
	return total, occupied
}

func (s *Stage4Operacion) roomOccupancyBlocks(roomID string) (total, occupied int) {
	root := s.Root
	for d := 1; d <= 6; d++ {
		b := root.dayBlock(d)
		if !b.IsOpen {
			continue
		}
		if b.MorningEnd > b.MorningStart {
			total++
			if s.isRoomOccupied(roomID, d, dayBlock{b.MorningStart, b.MorningEnd}) {
				occupied++
			}
		}
		if b.AfternoonEnd > b.AfternoonStart {
			total++
			if s.isRoomOccupied(roomID, d, dayBlock{b.AfternoonStart, b.AfternoonEnd}) {
				occupied++
			}
		}
	}
	return total, occupied
}

func (s *Stage4Operacion) buildFloorCards() []*dom.Element {
	root := s.Root
	var cards []*dom.Element

	for i := range root.Floors { // todos los pisos: la fila los muestra lado a lado (PartFloorStrip)
		fl := &root.Floors[i]

		floorTotal, floorOcc := 0, 0
		for j := range root.Rooms {
			if root.Rooms[j].FloorID == fl.ID {
				t, o := s.roomOccupancyBlocks(root.Rooms[j].ID)
				floorTotal += t
				floorOcc += o
			}
		}
		floorPct := 0
		if floorTotal > 0 {
			floorPct = (floorOcc * 100) / floorTotal
		}

		floorCard := html.Article().Class(clsFloor).Key(fmt.Sprintf("floor-s4-%s-%dx%d-%s-%s", fl.ID, root.Cols, root.Rows, s.SelectedRoomID, s.SelectedDoctorID))
		fHeader := html.Div().Class(clsFloorHeader).
			Child(
				html.Span().Class(clsFloorBadge).Text(fmt.Sprint(fl.Position)),
				html.Span().Class(clsFloorName).Text(fl.Name),
				html.Span().Class(clsFloorCount).Text(lang.Translate("Occupancy").String()+" "+fmt.Sprint(floorPct)+"%"),
			)

		gridEl := applyStyle(html.Div().Class("grid", clsBoard), boardGridStyle(root.Cols, root.Rows, false))
		for _, rect := range floorSurfaceRects(fl, root.Rooms, "", plain) {
			gridEl.Child(rect)
		}

		for _, outline := range root.roomOutlines(fl.ID, "", plain, nameNone) {
			gridEl.Child(outline)
		}
		// el botón de cada espacio cubre su bloque más grande: se toca el espacio entero
		for i := range root.Rooms {
			room := &root.Rooms[i]
			if room.FloorID != fl.ID {
				continue
			}
			if place, ok := roomPlace(room.Cells); ok {
				extra := ""
				if s.SelectedRoomID != "" {
					if s.SelectedRoomID == room.ID {
						extra += roomButtonSelected
					} else {
						extra += roomButtonBlur
					}
				} else if s.SelectedDoctorID != "" {
					if s.worksIn(room.ID, s.SelectedDoctorID) {
						extra += roomButtonMatch
					} else {
						extra += roomButtonDim
					}
				}
				gridEl.Child(applyStyle(s.renderRoomOverlay(room, fl.ID), place+roomButton+extra))
			}
		}
		floorCard.Child(fHeader, gridEl)
		cards = append(cards, floorCard)
	}

	return cards
}

func (s *Stage4Operacion) renderRoomOverlay(room *RoomData, floorID string) *dom.Element {
	root := s.Root
	ov := html.Button().Class("ov").Attr("type", "button").Attr("name", ButtonRoom(room.Name)).Attr("title", room.Name)
	isSel := s.SelectedRoomID == room.ID
	if isSel {
		ov.Class("ov", "sel")
	}

	if s.SelectedDoctorID != "" && s.worksIn(room.ID, s.SelectedDoctorID) {
		ov.SetState(widget.Selected) // el profesional elegido trabaja aquí
	}
	nameSpan := html.Span().Class(clsRoomName).Text(room.Name)
	if isSel {
		applyStyle(nameSpan, roomNameSelected)
	} else {
		applyStyle(nameSpan, roomNameEllipsis)
	}
	ov.Child(nameSpan)
	if root.hasConflict(room.ID) {
		ov.Child(applyStyle(html.Span().Class("adot crit").Attr("aria-hidden", "true"), roomAlertDotStyle)) // turnos que se pisan: punto rojo visible (D15)
	}

	if s.Layer == "equipment" {
		// Funcionamiento layer: show equipment alert status
		toks := html.Div().Class("rm-ov-tokens")
		for _, art := range root.Artifacts {
			if art.RoomID == room.ID {
				tok := html.Span().Class("tok-mini").
					Text(artifactKindCode(art.Kind))
				switch art.Status {
				case StatusWarn:
					tok.Class("tok-mini", "warn")
				case StatusCrit:
					tok.Class("tok-mini", "crit")
				}
				toks.Child(tok)
			}
		}
		ov.Child(toks)
	} else if s.Mode == "plan" && s.PlanPeriod == "week" {
		// Semana mini 6×2 (fila 1: L–S mañana; fila 2: L–S tarde) con horarios reales de la clínica (D9).
		// Tamaño uniforme en todas las salas (referencia: la sala más angosta del mapa) anclada abajo a la izquierda.
		mc := html.Div().Class(clsMiniWeek)
		if root.Cols > 0 {
			applyStyle(mc, fmt.Sprintf("width: calc(100cqw * %d / %d - 4px); max-width: 100%%; align-self: flex-start; margin-top: auto;", root.minRoomWidth(), root.Cols))
		}
		for d := 1; d <= 6; d++ {
			b := root.dayBlock(d)
			sqM := html.Div().Class(clsMiniCell)
			if b.IsOpen && b.MorningEnd > b.MorningStart && s.isRoomOccupied(room.ID, d, dayBlock{b.MorningStart, b.MorningEnd}) {
				sqM.SetState(widget.Selected)
			}
			mc.Child(sqM)
		}
		for d := 1; d <= 6; d++ {
			b := root.dayBlock(d)
			sqA := html.Div().Class(clsMiniCell)
			if b.IsOpen && b.AfternoonEnd > b.AfternoonStart && s.isRoomOccupied(room.ID, d, dayBlock{b.AfternoonStart, b.AfternoonEnd}) {
				sqA.SetState(widget.Selected)
			}
			mc.Child(sqA)
		}
		ov.Child(mc)
	} else if s.Mode == "plan" && s.PlanPeriod == "month" {
		// Month occupancy %
		total, occCount := s.roomOccupancyBlocks(room.ID)
		pct := 0
		if total > 0 {
			pct = (occCount * 100) / total
		}
		ov.Child(html.Span().Class("pct").Text(fmt.Sprint(pct) + "%"))
	} else if s.Mode == "now" {
		// Ahora mode
		db := root.dayBlock(s.NowDay)
		block := dayBlock{db.MorningStart, db.MorningEnd}
		if s.NowShift == "afternoon" {
			block = dayBlock{db.AfternoonStart, db.AfternoonEnd}
		}
		doctorName := s.getOccupantName(room.ID, s.NowDay, block)
		if doctorName != "" {
			docBox := html.Div().Class("now").
				Child(
					html.Span().Class("av", "av-s").Text(doctorName[:2]),
					html.Span().Class("now-name").Text(doctorName),
				)
			ov.Child(docBox)
		} else {
			ov.Child(html.Span().Class("freep").Text(lang.Translate("Free").String()))
		}
	}

	ov.OnClick(func(dom.Event) {
		s.SelectedRoomID = room.ID
		s.rerender()
	})

	return ov
}

func (s *Stage4Operacion) renderRoomDetailPanel(room *RoomData) *dom.Element {
	root := s.Root
	rmTotal, rmOcc := s.roomOccupancyBlocks(room.ID)
	rmPct := 0
	if rmTotal > 0 {
		rmPct = (rmOcc * 100) / rmTotal
	}
	floorLabel := ""
	for _, fl := range root.Floors {
		if fl.ID == room.FloorID {
			floorLabel = fl.Name
			break
		}
	}
	sub := fmt.Sprint(rmPct) + "% " + lang.Translate("Occupied").String()
	if floorLabel != "" {
		sub = floorLabel + " · " + sub
	}

	topBar := applyStyle(html.Div(), "display: flex; align-items: center; justify-content: space-between; gap: 8px;").Child(
		html.Button().Class(clsSmallButton).Attr("type", "button").Attr("name", ButtonBackToSummary).
			Text("← "+lang.Translate("Summary").String()).
			OnClick(func(dom.Event) {
				s.SelectedRoomID = ""
				s.rerender()
			}),
		html.Button().Class(clsSmallButton).Attr("type", "button").Attr("name", ButtonEditSpace).
			Attr("title", lang.Translate("Configure map").String()).Text("⚙").
			OnClick(func(dom.Event) {
				root.GoToStage(StageSpaces)
			}),
	)

	titleBlock := html.Div().Class(clsItemInfo).Child(
		html.Span().Class(clsPanelTitle).Text(room.Name),
		html.Span().Class(clsField).Text(sub),
	)

	// Grilla semanal compacta de 3 columnas ([día] [Mañana] [Tarde]), como Operacion.dc.html: los 6 días caben sin scroll.
	const wkRowStyle = "display: grid; grid-template-columns: 34px minmax(0, 1fr) minmax(0, 1fr); gap: 4px; align-items: center;"
	dayShort := []string{"", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"}

	weekBox := html.Div().Class(clsWeekGrid)
	weekBox.Child(applyStyle(html.Div(), wkRowStyle).Child(
		html.Span(),
		html.Span().Class(clsField).Text(lang.Translate("Morning").String()),
		html.Span().Class(clsField).Text(lang.Translate("Afternoon").String()),
	))
	for d := 1; d <= 6; d++ {
		day := d
		b := root.dayBlock(day)
		row := applyStyle(html.Div(), wkRowStyle).Child(
			html.Strong().Class(clsField).Text(dayShort[day]),
		)
		if b.IsOpen && b.MorningEnd > b.MorningStart {
			row.Child(s.renderWeekSlot(room, day, false, dayBlock{b.MorningStart, b.MorningEnd}))
		} else {
			row.Child(applyStyle(html.Span().Class(clsField).Text("—"), "padding: 6px; opacity: 0.5;"))
		}
		if b.IsOpen && b.AfternoonEnd > b.AfternoonStart {
			row.Child(s.renderWeekSlot(room, day, true, dayBlock{b.AfternoonStart, b.AfternoonEnd}))
		} else {
			row.Child(applyStyle(html.Span().Class(clsField).Text("—"), "padding: 6px; opacity: 0.5;"))
		}
		weekBox.Child(row)
	}

	panel := html.Div().Class(clsPanel).Child(
		topBar,
		titleBlock,
	)
	if root.hasConflict(room.ID) {
		panel.Child(html.Div().Class(clsWeekSlotBad).Text("Toca un nombre en rojo para moverlo a otra sala u horario, o ✕ para quitarlo."))
	}
	panel.Child(
		weekBox,
		html.Button().Class(clsPrimary).Attr("type", "button").Attr("name", ButtonAssignShift).
			Text("+ "+lang.Translate("Assign professional").String()).
			OnClick(func(dom.Event) { s.openAssignDialog(room) }),
	)

	return panel
}

// renderWeekSlot dibuja una celda compacta (1 línea) de la grilla semanal: «Libre» clickable para asignar, o pastilla
// con nombre en una línea (tocar abre Mover/Ajustar) y «✕» compacto a la derecha; en rojo si hay choque.
func (s *Stage4Operacion) renderWeekSlot(room *RoomData, day int, afternoon bool, b dayBlock) *dom.Element {
	root := s.Root
	shifts := s.shiftsIn(room.ID, day, b)
	if len(shifts) == 0 {
		btn := html.Button().Class(clsWeekFree).Attr("type", "button").
			Text(lang.Translate("Free").String()).
			OnClick(func(dom.Event) {
				s.openAssignDialogWithSlot(room, day, afternoon)
			})
		return applyStyle(btn, "min-height: 32px; width: 100%; justify-content: flex-start;")
	}
	cls := clsWeekSlot
	if len(shifts) > 1 || root.shiftInConflict(shifts[0].ID) {
		cls = clsWeekSlotBad
	}
	box := applyStyle(html.Div().Class(cls), "min-width: 0; width: 100%;")
	for _, sh := range shifts {
		shift := sh
		fullLabel := shift.OccupantLabel + " (" + shift.StartHour + "–" + shift.EndHour + ")"
		nameBtn := applyStyle(
			html.Button().Attr("type", "button").Attr("name", ButtonEditShift).Attr("title", fullLabel+" · "+lang.Translate("Move").String()).
				Text(fullLabel).
				OnClick(func(dom.Event) { s.openEditShiftDialog(shift) }),
			"flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: left; background: transparent; border: none; padding: 2px 0; cursor: pointer; font: inherit; font-weight: 600; color: inherit;",
		)
		rmBtn := applyStyle(
			html.Button().Attr("type", "button").Attr("name", ButtonRemoveShift).Attr("title", lang.Translate("Delete").String()).
				Text("✕").
				OnClick(func(dom.Event) { root.deleteShift(shift.ID) }),
			"flex: none; width: 20px; height: 20px; display: inline-flex; align-items: center; justify-content: center; background: transparent; border: none; border-radius: 4px; cursor: pointer; font-size: 11px; color: inherit; opacity: 0.75;",
		)
		line := applyStyle(html.Div(), "display: flex; align-items: center; gap: 2px; min-width: 0; width: 100%;").Child(nameBtn, rmBtn)
		box.Child(line)
	}
	return box
}

// openAssignDialogWithSlot abre el diálogo de asignar con un día y bloque ya marcados.
func (s *Stage4Operacion) openAssignDialogWithSlot(room *RoomData, day int, afternoon bool) {
	s.openAssignDialog(room)
	if day >= 1 && day <= 6 {
		slot := 0
		if afternoon {
			slot = 1
		}
		s.assignSlots[day-1][slot] = true
		s.renderAssignBody()
	}
}

// editShiftDialog permite mover un turno a otra sala o ajustar su día y horario sin salir del panel de «Operación».
func (s *Stage4Operacion) editShiftDialog() *dom.Element {
	s.editShiftNodes = dom.NewNodes()
	s.editShiftModal = &modaldialog.ModalDialog{
		Title:   lang.Text("Move"),
		Content: html.Div().BindChildren(s.editShiftNodes),
	}
	return html.Div().Child(s.editShiftModal)
}

func (s *Stage4Operacion) openEditShiftDialog(sh ShiftData) {
	s.editShiftID = sh.ID
	s.editShiftOcc = sh.OccupantLabel
	s.editShiftRoomID = sh.RoomID
	s.editShiftDay = sh.DayOfWeek
	s.editShiftStart = sh.StartHour
	s.editShiftEnd = sh.EndHour
	s.renderEditShiftBody()
	s.editShiftModal.Open()
}

func (s *Stage4Operacion) renderEditShiftBody() {
	if s.editShiftNodes == nil {
		return
	}
	root := s.Root

	roomSel := dom.NewElement("select").Class(clsInput).Attr("name", FieldEditShiftRoom).
		OnChange(func(e dom.Event) { s.editShiftRoomID = e.TargetValue() })
	for _, rm := range root.Rooms {
		opt := html.Option(rm.ID, rm.Name)
		if rm.ID == s.editShiftRoomID {
			opt.Attr("selected", "")
		}
		roomSel.Child(opt)
	}

	daySel := dom.NewElement("select").Class(clsInput).Attr("name", FieldEditShiftDay).
		OnChange(func(e dom.Event) { s.editShiftDay = ParsePositiveInt(e.TargetValue()) })
	for d := 1; d <= 6; d++ {
		opt := html.Option(fmt.Sprint(d), lang.Translate(string(dayOfWeekName(d))).String())
		if d == s.editShiftDay {
			opt.Attr("selected", "")
		}
		daySel.Child(opt)
	}

	startInp := html.Input("time").Class(clsInput).Attr("name", FieldEditShiftStart).Attr("value", s.editShiftStart).
		OnChange(func(e dom.Event) { s.editShiftStart = e.TargetValue() })
	endInp := html.Input("time").Class(clsInput).Attr("name", FieldEditShiftEnd).Attr("value", s.editShiftEnd).
		OnChange(func(e dom.Event) { s.editShiftEnd = e.TargetValue() })

	saveBtn := html.Button().Class(clsPrimary).Attr("type", "button").Attr("name", ButtonSaveEditShift).Text(lang.Translate("Save").String()).
		OnClick(func(dom.Event) { s.submitEditShift() })
	cancelBtn := html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Cancel").String()).
		OnClick(func(dom.Event) { s.editShiftModal.Close() })

	body := html.Div().Class(clsPanel).Child(
		html.Strong().Text(s.editShiftOcc),
		html.Span().Class(clsField).Text(lang.Translate("Space").String()),
		roomSel,
		html.Span().Class(clsField).Text(lang.Translate("Schedule").String()),
		daySel,
		html.Div().Class(clsAssignRow).Child(startInp, endInp),
		html.Div().Class(clsActions).Child(cancelBtn, saveBtn),
	)
	s.editShiftNodes.Set([]*dom.Element{body})
}

func (s *Stage4Operacion) submitEditShift() {
	root := s.Root
	startMin, ok1 := parseHHMM(s.editShiftStart)
	endMin, ok2 := parseHHMM(s.editShiftEnd)
	if !ok1 || !ok2 || startMin >= endMin {
		root.notify(msgtype.Warning, lang.Translate("Select at least one shift").String())
		return
	}
	root.updateShift(s.editShiftID, s.editShiftRoomID, s.editShiftDay, startMin, endMin, func() {
		s.editShiftModal.Close()
	})
}

// parseHHMM convierte "HH:MM" a minutos desde la medianoche (0..1440).
func parseHHMM(s string) (int64, bool) {
	colon := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			colon = i
			break
		}
	}
	if colon <= 0 || colon+1 >= len(s) {
		return 0, false
	}
	h := ParsePositiveInt(s[:colon])
	m := ParsePositiveInt(s[colon+1:])
	if h < 0 || h > 24 || m < 0 || m >= 60 {
		return 0, false
	}
	total := int64(h*60 + m)
	if total > 1440 {
		return 0, false
	}
	return total, true
}

// assignDialog es el diálogo para asignar profesional → especialidad → días × mañana/tarde en un espacio (D8, D9).
func (s *Stage4Operacion) assignDialog() *dom.Element {
	s.assignNodes = dom.NewNodes()
	s.assignModal = &modaldialog.ModalDialog{
		Title:   lang.Text("Assign professional"),
		Content: html.Div().BindChildren(s.assignNodes),
	}
	return html.Div().Child(s.assignModal)
}

func (s *Stage4Operacion) openAssignDialog(room *RoomData) {
	s.assignRoomID = room.ID
	s.assignDocID = s.SelectedDoctorID
	s.assignCatID = ""
	s.assignSlots = [6][2]bool{}
	if s.assignDocID != "" {
		s.assignCatID = s.matchCategoryForDoctor(s.assignDocID)
	}
	if s.assignCatID == "" && len(s.Root.Categories) == 1 {
		s.assignCatID = s.Root.Categories[0].ID
	}
	s.renderAssignBody()
	s.assignModal.Open()
}

func (s *Stage4Operacion) matchCategoryForDoctor(docID string) string {
	var area string
	for _, d := range s.Root.Doctors {
		if d.ID == docID {
			area = d.Specialty
			break
		}
	}
	if area == "" {
		return ""
	}
	for _, c := range s.Root.Categories {
		if c.Label == area {
			return c.ID
		}
	}
	return ""
}

func (s *Stage4Operacion) renderAssignBody() {
	if s.assignNodes == nil {
		return
	}
	root := s.Root

	docPlaceholder := lang.Text("Professional")
	for _, d := range root.Doctors {
		if d.ID == s.assignDocID {
			docPlaceholder = lang.Text(d.Name)
			break
		}
	}
	docPicker := &selectsearch.SelectSearch{
		Placeholder: docPlaceholder,
		Search:      selectsearch.SearchAlways,
		Options:     s.professionalOptions(),
		OnSelect: func(id, _ string) {
			s.assignDocID = id
			if matched := s.matchCategoryForDoctor(id); matched != "" {
				s.assignCatID = matched
			}
		},
	}

	catOpts := make([]selectsearch.SsOption, 0, len(root.Categories))
	catPlaceholder := lang.Text("Specialty")
	for _, c := range root.Categories {
		catOpts = append(catOpts, selectsearch.SsOption{ID: c.ID, Label: c.Label})
		if c.ID == s.assignCatID {
			catPlaceholder = lang.Text(c.Label)
		}
	}
	catPicker := &selectsearch.SelectSearch{
		Placeholder: catPlaceholder,
		Search:      selectsearch.SearchAlways,
		Options:     catOpts,
		OnSelect: func(id, _ string) {
			s.assignCatID = id
		},
	}

	s.assignGridNodes = dom.NewNodes(s.buildAssignGrid())

	saveBtn := html.Button().Class(clsPrimary).Attr("type", "button").Attr("name", ButtonSaveAssign).Text(lang.Translate("Save").String()).
		OnClick(func(dom.Event) { s.submitAssign() })
	cancelBtn := html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Cancel").String()).
		OnClick(func(dom.Event) { s.assignModal.Close() })

	body := html.Div().Class(clsPanel).Child(
		html.Span().Class(clsField).Text(lang.Translate("Professional").String()),
		docPicker,
		html.Span().Class(clsField).Text(lang.Translate("Specialty").String()),
		catPicker,
		html.Span().Class(clsField).Text(lang.Translate("Schedule").String()),
		html.Div().BindChildren(s.assignGridNodes),
		html.Div().Class(clsActions).Child(cancelBtn, saveBtn),
	)
	s.assignNodes.Set([]*dom.Element{body})
}

func (s *Stage4Operacion) buildAssignGrid() *dom.Element {
	root := s.Root
	grid := html.Div().Class(clsAssignGrid)
	for d := 1; d <= 6; d++ {
		day := d
		b := root.dayBlock(day)
		if !b.IsOpen {
			continue
		}
		row := html.Div().Class(clsAssignRow).Child(
			html.Span().Class(clsItemName).Text(lang.Translate(string(dayOfWeekName(day))).String()),
		)
		if b.MorningEnd > b.MorningStart {
			lbl := lang.Translate("Morning").String() + " (" + time.FormatMinutes(int(b.MorningStart)) + "–" + time.FormatMinutes(int(b.MorningEnd)) + ")"
			btn := html.Button().Class(clsSegItem).Attr("type", "button").Attr("name", ButtonSlot(day, false)).Text(lbl)
			if s.assignSlots[day-1][0] {
				btn.SetState(widget.Selected)
			}
			btn.OnClick(func(dom.Event) {
				s.assignSlots[day-1][0] = !s.assignSlots[day-1][0]
				s.assignGridNodes.Set([]*dom.Element{s.buildAssignGrid()})
			})
			row.Child(btn)
		}
		if b.AfternoonEnd > b.AfternoonStart {
			lbl := lang.Translate("Afternoon").String() + " (" + time.FormatMinutes(int(b.AfternoonStart)) + "–" + time.FormatMinutes(int(b.AfternoonEnd)) + ")"
			btn := html.Button().Class(clsSegItem).Attr("type", "button").Attr("name", ButtonSlot(day, true)).Text(lbl)
			if s.assignSlots[day-1][1] {
				btn.SetState(widget.Selected)
			}
			btn.OnClick(func(dom.Event) {
				s.assignSlots[day-1][1] = !s.assignSlots[day-1][1]
				s.assignGridNodes.Set([]*dom.Element{s.buildAssignGrid()})
			})
			row.Child(btn)
		}
		grid.Child(row)
	}
	return grid
}

func (s *Stage4Operacion) submitAssign() {
	root := s.Root
	if s.assignDocID == "" {
		root.notify(msgtype.Warning, lang.Translate("Select a professional").String())
		return
	}
	if s.assignCatID == "" {
		root.notify(msgtype.Warning, lang.Translate("Select a specialty").String())
		return
	}
	var shifts []*roomlayout.RoomShift
	for d := 1; d <= 6; d++ {
		b := root.dayBlock(d)
		if !b.IsOpen {
			continue
		}
		if s.assignSlots[d-1][0] && b.MorningEnd > b.MorningStart {
			shifts = append(shifts, &roomlayout.RoomShift{
				RoomId:     s.assignRoomID,
				CategoryId: s.assignCatID,
				OccupantId: s.assignDocID,
				DayOfWeek:  int64(d),
				StartMin:   b.MorningStart,
				EndMin:     b.MorningEnd, // is_active lo pone la regla (solo el servidor lo escribe)
			})
		}
		if s.assignSlots[d-1][1] && b.AfternoonEnd > b.AfternoonStart {
			shifts = append(shifts, &roomlayout.RoomShift{
				RoomId:     s.assignRoomID,
				CategoryId: s.assignCatID,
				OccupantId: s.assignDocID,
				DayOfWeek:  int64(d),
				StartMin:   b.AfternoonStart,
				EndMin:     b.AfternoonEnd,
			})
		}
	}
	if len(shifts) == 0 {
		root.notify(msgtype.Warning, lang.Translate("Select at least one shift").String())
		return
	}
	root.saveShifts(shifts, func() { s.assignModal.Close() })
}

// addOccupantDialog es el diálogo de «+ Agregar profesional»: muestra el alta del módulo dueño y, al guardar, se
// cierra y el mapa relee a los profesionales. Sin Steps.NewOccupant no hay diálogo.
func (s *Stage4Operacion) addOccupantDialog() *dom.Element {
	root := s.Root
	if root.newOccupant == nil {
		return html.Div()
	}
	s.addOccupantNodes = dom.NewNodes()
	s.addOccupant = &modaldialog.ModalDialog{
		Title:   lang.Text("Add professional"),
		Content: html.Div().BindChildren(s.addOccupantNodes),
	}
	return html.Div().Child(s.addOccupant)
}

// openAddOccupant abre el alta con un formulario limpio.
func (s *Stage4Operacion) openAddOccupant() {
	root := s.Root
	s.addOccupantNodes.Set([]*dom.Element{root.newOccupant.Render(func(id, name string) {
		s.addOccupant.Close()
		root.reload()
	})})
	s.addOccupant.Open()
}

// professionalsPanel es el panel fijo de profesionales: un buscador que filtra por nombre o por área (selectsearch);
// elegir a uno marca en el mapa los espacios donde trabaja. Es fijo (no se rearma) para que el buscador conserve lo
// elegido; sus opciones se actualizan en cada rebuildAside.
func (s *Stage4Operacion) professionalsPanel() *dom.Element {
	if s.picker == nil {
		s.picker = &selectsearch.SelectSearch{
			Placeholder: "Professional or area",
			Search:      selectsearch.SearchAlways,
		}
		s.picker.OnSelect = func(id, _ string) {
			s.SelectedDoctorID = id
			s.rerender()
		}
	}
	s.picker.Options = s.professionalOptions()
	s.pickerShown = true
	panel := html.Div().Class(clsPanel).Child(
		html.Span().Class(clsPanelTitle).Text(lang.Translate("Professionals").String()),
		html.Span().Class(clsField).Text(lang.Translate("Touch one to filter the map").String()),
		s.picker,
		html.Button().Class(clsSmallButton).Attr("type", "button").Text("× "+lang.Translate("Clear filter").String()).
			OnClick(func(dom.Event) {
				s.SelectedDoctorID = ""
				s.rerender()
			}),
	)
	if s.Root.newOccupant != nil && s.addOccupant != nil {
		panel.Child(html.Button().Class(clsPrimary).Attr("type", "button").Attr("name", ButtonAddOccupant).
			Text("+ " + lang.Translate("Add professional").String()).
			OnClick(func(dom.Event) { s.openAddOccupant() }))
	}
	return panel
}

// professionalOptions son los profesionales para el buscador: nombre, y su área a la derecha (por ella también filtra).
func (s *Stage4Operacion) professionalOptions() []selectsearch.SsOption {
	opts := make([]selectsearch.SsOption, 0, len(s.Root.Doctors))
	for _, d := range s.Root.Doctors {
		opts = append(opts, selectsearch.SsOption{ID: d.ID, Label: d.Name, Description: d.Specialty})
	}
	return opts
}

func (s *Stage4Operacion) renderAlertsPanel() *dom.Element {
	root := s.Root
	panel := html.Div().Class(clsPanel).
		Child(html.Span().Class(clsPanelTitle).Text(lang.Translate("Alerts").String()))

	list := html.Div().Class(clsAlertsList)
	hasAlerts := false
	for _, c := range root.shiftConflicts() {
		conflict := c
		hasAlerts = true
		rName := root.roomName(conflict.RoomId)
		when := lang.Translate(string(dayOfWeekName(int(conflict.First.DayOfWeek)))).String() + " " +
			time.FormatMinutes(int(max(conflict.First.StartMin, conflict.Second.StartMin))) + "–" + time.FormatMinutes(int(min(conflict.First.EndMin, conflict.Second.EndMin)))
		btn := html.Button().Class(clsItem).Attr("type", "button").Attr("name", ButtonAlert(rName)).Child(
			html.Span().Class(clsAlertDot),
			html.Div().Class(clsItemInfo).Child(
				html.Strong().Text(rName+" · "+lang.Translate("Shifts overlap").String()),
				html.Span().Class(clsField).Text(when+": "+conflict.First.OccupantLabel+" / "+conflict.Second.OccupantLabel),
			),
		).OnClick(func(dom.Event) {
			s.SelectedRoomID = conflict.RoomId
			s.rerender()
		})
		list.Child(btn)
	}
	for _, art := range root.Artifacts {
		if art.Status != StatusOk {
			hasAlerts = true
			alert := art
			badgeCls := "adot warn"
			if alert.Status == StatusCrit {
				badgeCls = "adot crit"
			}
			item := html.Button().Class(clsItem).Attr("type", "button").
				Child(
					html.Span().Class(badgeCls),
					html.Div().Class(clsItemInfo).
						Child(
							html.Strong().Text(root.artifactName(alert)),
							html.Span().Class(clsField).Text(alert.Reason),
						),
				).OnClick(func(dom.Event) {
					if root.stage3 != nil {
						root.stage3.SelectedArtifactID = alert.ID
					}
					root.GoToStage(StageEquipment)
				})
			list.Child(item)
		}
	}

	if !hasAlerts {
		panel.Child(html.Span().Class(clsField).Text(lang.Translate("No active alerts").String()))
	} else {
		panel.Child(list)
	}

	return panel
}

// dayBlock es un bloque del día en minutos (mañana o tarde, roomlayout.Morning*/Afternoon*).
type dayBlock struct{ start, end int64 }

// shiftsIn devuelve todos los turnos semanales del espacio que se cruzan con el bloque de ese día.
func (s *Stage4Operacion) shiftsIn(roomID string, day int, b dayBlock) []ShiftData {
	var out []ShiftData
	for _, sh := range s.Root.Shifts {
		if sh.RoomID == roomID && sh.DayOfWeek == day && sh.StartMin < b.end && sh.EndMin > b.start {
			out = append(out, sh)
		}
	}
	return out
}

// shiftIn responde el turno semanal del espacio que se cruza con el bloque de ese día; vacío si está libre.
func (s *Stage4Operacion) shiftIn(roomID string, day int, b dayBlock) (ShiftData, bool) {
	for _, sh := range s.Root.Shifts {
		if sh.RoomID == roomID && sh.DayOfWeek == day && sh.StartMin < b.end && sh.EndMin > b.start {
			return sh, true
		}
	}
	return ShiftData{}, false
}

func (s *Stage4Operacion) isRoomOccupied(roomID string, day int, b dayBlock) bool {
	_, ok := s.shiftIn(roomID, day, b)
	return ok
}

func (s *Stage4Operacion) getOccupantName(roomID string, day int, b dayBlock) string {
	sh, _ := s.shiftIn(roomID, day, b)
	return sh.OccupantLabel
}

// dayOfWeekName es la clave en inglés del día; se muestra con lang.Translate.
func dayOfWeekName(d int) lang.Text {
	switch d {
	case 1:
		return "Monday"
	case 2:
		return "Tuesday"
	case 3:
		return "Wednesday"
	case 4:
		return "Thursday"
	case 5:
		return "Friday"
	case 6:
		return "Saturday"
	default:
		return "Sunday"
	}
}

// worksIn responde si el ocupante tiene algún turno semanal en el espacio.
func (s *Stage4Operacion) worksIn(roomID, occupantID string) bool {
	for _, sh := range s.Root.Shifts {
		if sh.RoomID == roomID && sh.OccupantID == occupantID {
			return true
		}
	}
	return false
}
