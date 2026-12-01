package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/components/modaldialog"
	"webtyp.com/components/selectsearch"
	"webtyp.com/components/targetlist"
	"webtyp.com/components/weekgrid"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/svg"
	"webtyp.com/time"
	"webtyp.com/widget"
)

type Stage4Operacion struct {
	dom.Element
	Root *RootView

	SelectedRoomID   string
	SelectedDoctorID string
	showGuide        bool // ayuda breve bajo demanda desde el ícono (i) (D28)
	sliderNodes      *dom.SignalNodes
	picker           *selectsearch.SelectSearch
	pickerShown      bool
	asideNodes       *dom.SignalNodes         // el panel lateral (rebuildAside)
	addOccupant      *modaldialog.ModalDialog // «+ Agregar profesional»: el alta del módulo dueño (Steps.NewOccupant)
	addOccupantNodes *dom.SignalNodes
	assignModal      *modaldialog.ModalDialog // diálogo mínimo al soltar una franja en weekgrid (D22)
	assignNodes      *dom.SignalNodes
	assignRoomID     string
	assignDay        int
	assignStartMin   int64
	assignEndMin     int64
	assignDocID      string
	assignCatID      string
	assignQuery      string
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
	// Prepara el diálogo de alta de profesional antes de armar los paneles (si el módulo dueño lo entrega).
	addDlg := s.addOccupantDialog()

	// Tarjeta principal: plantas desde arriba del todo, aprovechando todo el alto y ancho disponible (D27, D32).
	content := html.Div().Class(clsContent)
	s.sliderNodes = dom.NewNodes(s.buildFloorCards()...)
	slider := html.Div().Class(clsFloorStrip).BindChildren(s.sliderNodes)
	content.Child(slider)

	return html.Div().Class(clsStage).
		Child(content, addDlg, s.assignDialog(), s.editShiftDialog())
}

// RenderAside arma la tarjeta secundaria de Operación: filtro, configurar mapa, leyenda y Alertas / detalle de sala (D27).
func (s *Stage4Operacion) RenderAside() *dom.Element {
	legend := html.Div().Class(clsLegend).Child(
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsSwatchBox), html.Span().Text(lang.Translate("Occupied").String())),
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsSwatchFree), html.Span().Text(lang.Translate("Free").String())),
		html.Span().Class(clsLegendItem).Child(html.Span().Class(clsAlertDot), html.Span().Text(lang.Translate("Shifts overlap").String())),
	)
	s.asideNodes = dom.NewNodes(s.asideContent()...)
	return html.Aside().Class(clsAside).Child(s.buildRightControls(), legend, html.Div().BindChildren(s.asideNodes))
}

// buildRightControls arma la cabecera del panel derecho: solo el filtro de profesional (widget bare) y «⚙ Configurar mapa».
func (s *Stage4Operacion) buildRightControls() *dom.Element {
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

	return html.Div().Class(clsToolbar).Child(s.picker)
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
	s.Root.syncFooter()
}

// asideContent es el panel lateral enfocado (como la referencia Operacion.dc.html): con un espacio seleccionado muestra
// su grilla semanal 6×2 para editar/mover turnos al instante; sin selección muestra las alertas con scroll interno.
// Encima del panel va el botón (i) y, mientras está activo, la ayuda breve del paso (D28).
func (s *Stage4Operacion) asideContent() []*dom.Element {
	out := []*dom.Element{s.infoToggleButton()}
	if s.showGuide {
		out = append(out, s.buildGuide())
	}
	for i := range s.Root.Rooms {
		if s.Root.Rooms[i].ID == s.SelectedRoomID && s.SelectedRoomID != "" {
			return append(out, s.renderRoomDetailPanel(&s.Root.Rooms[i]))
		}
	}
	return append(out, s.renderAlertsPanel())
}

func (s *Stage4Operacion) RebuildFloors() {
	if s.sliderNodes != nil {
		s.sliderNodes.Set(s.buildFloorCards())
	}
}

// infoToggleButton es el botón discreto (i) que muestra u oculta la ayuda breve en Alertas o en el detalle de sala (D28).
func (s *Stage4Operacion) infoToggleButton() *dom.Element {
	btn := html.Button().Class(clsInfoBtn).Attr("type", "button").
		Attr("title", lang.Translate("Help").String()).
		Attr("aria-label", lang.Translate("Help").String()).
		Child(svg.Icon(iconInfo).Render(clsBoxIcon)).
		OnClick(func(dom.Event) {
			s.showGuide = !s.showGuide
			s.rebuildAside()
		})
	if s.showGuide {
		btn.SetState(widget.Selected)
	}
	return btn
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
			msg = "arrastra un bloque rojo hacia otro día/hora o ajusta sus bordes; tócalo para moverlo a otra sala o quitarlo."
		} else {
			title = rName + ": "
			msg = "arrastra en un espacio libre para agregar un turno, o arrastra/toca un bloque para ajustarlo."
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

var weekDayOrder = []int{1, 2, 3, 4, 5, 6, 0}

func (s *Stage4Operacion) roomOccupancyBlocks(roomID string) (total, occupied int) {
	root := s.Root
	for _, d := range weekDayOrder {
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
			if root.Rooms[j].FloorID == fl.ID && root.roomHasAgenda(&root.Rooms[j]) {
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
		for _, rect := range floorSurfaceRects(fl, root.Rooms, "", root.Cols, root.Rows, plain) {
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
				ov := s.renderRoomOverlay(room, fl.ID)
				if s.SelectedRoomID != "" {
					if s.SelectedRoomID == room.ID {
						extra += roomButtonSelected
					} else {
						ov.Class("ov", clsRoomBtn).SetState(widget.Receded)
					}
				} else if s.SelectedDoctorID != "" {
					if s.worksIn(room.ID, s.SelectedDoctorID) {
						extra += roomButtonMatch
					} else {
						ov.Class("ov", clsRoomDim).SetState(widget.Receded)
					}
				}
				gridEl.Child(applyStyle(ov, place+roomButton+extra))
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

	// Semana mini 6×2 solo en espacios con agenda clínica (D9, D27, D30); apoyo, compartidos y arrendados sin Agenda
	// muestran únicamente su nombre limpio.
	if root.roomHasAgenda(room) {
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
	}

	ov.OnClick(func(dom.Event) {
		s.SelectedRoomID = room.ID
		s.showGuide = false
		s.rerender()
		s.Root.ShowSecondary()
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

	titleBlock := html.Div().Class(clsItemInfo).Child(
		html.Span().Class(clsPanelTitle).Text(room.Name),
		html.Span().Class(clsField).Text(sub),
	)

	// Grilla horaria semanal estándar (webtyp/components/weekgrid, D22): columnas de días abiertos y franjas
	// reales por hora; arrastrar mueve/ajusta bordes, tocar abre el diálogo para mover de sala o quitar.
	dayShort := []string{"Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"}
	var days []weekgrid.Day
	for _, d := range weekDayOrder {
		b := root.dayBlock(d)
		if !b.IsOpen {
			continue
		}
		openMin := int(b.MorningStart)
		closeMin := int(b.AfternoonEnd)
		if closeMin <= openMin {
			closeMin = int(b.MorningEnd)
		}
		if closeMin <= openMin {
			continue
		}
		days = append(days, weekgrid.Day{
			Weekday:  d,
			Label:    dayShort[d],
			OpenMin:  openMin,
			CloseMin: closeMin,
		})
	}
	var bands []weekgrid.Band
	for _, sh := range root.Shifts {
		if sh.RoomID != room.ID {
			continue
		}
		bands = append(bands, weekgrid.Band{
			ID:       sh.ID,
			Day:      sh.DayOfWeek,
			StartMin: int(sh.StartMin),
			EndMin:   int(sh.EndMin),
			Label:    sh.OccupantLabel,
			Conflict: root.shiftInConflict(sh.ID),
		})
	}

	rmCopy := *room
	wg := &weekgrid.WeekGrid{
		Days:               days,
		Bands:              bands,
		StepMin:            30,
		DefaultDurationMin: 180,
		BandButtonName:     ButtonEditShift,
		DeleteButtonName:   ButtonRemoveShift,
		MoveIcon:           svg.Icon(iconMove),
		OnChange: func(id string, day, startMin, endMin int) {
			root.updateShift(id, rmCopy.ID, day, int64(startMin), int64(endMin), nil)
		},
		OnCreate: func(day, startMin, endMin int) {
			s.onCreateRange(&rmCopy, day, int64(startMin), int64(endMin))
		},
		OnRepeat: func(b weekgrid.Band, targetDays []int) {
			for _, sh := range root.Shifts {
				if sh.ID == b.ID {
					root.repeatShift(sh, targetDays)
					return
				}
			}
		},
		OnTap: func(b weekgrid.Band) {
			for _, sh := range root.Shifts {
				if sh.ID == b.ID {
					s.openEditShiftDialog(sh)
					return
				}
			}
		},
		OnDelete: func(b weekgrid.Band) {
			root.deleteShift(b.ID)
		},
	}

	panel := html.Div().Class(clsPanel).Child(
		titleBlock,
		wg,
	)
	if root.newOccupant != nil && s.addOccupant != nil {
		panel.Child(html.Button().Class(clsSmallButton).Attr("type", "button").Attr("name", ButtonAddOccupant).
			Text("+ " + lang.Translate("Add professional").String()).
			OnClick(func(dom.Event) { s.openAddOccupant() }))
	}

	return panel
}

// roomNeedsCategory responde si el espacio exige una especialidad médica al asignar un turno (solo boxes clínicos, D31).
func (s *Stage4Operacion) roomNeedsCategory(roomID string) bool {
	for i := range s.Root.Rooms {
		if s.Root.Rooms[i].ID == roomID {
			rt := s.Root.Rooms[i].RoomType
			return rt == "" || rt == RoomTypeBox
		}
	}
	return true
}

// onCreateRange es la ÚNICA forma de asignar un profesional o administrativo a la sala (D22, D31): al soltar una franja
// en weekgrid, si ya se conoce a la persona y (cuando es box clínico) su especialidad única, guarda directo; si no, abre
// el diálogo mínimo de 1 paso.
func (s *Stage4Operacion) onCreateRange(room *RoomData, day int, startMin, endMin int64) {
	s.assignRoomID = room.ID
	s.assignDay = day
	s.assignStartMin = startMin
	s.assignEndMin = endMin
	s.assignDocID = s.SelectedDoctorID
	if s.assignDocID == "" && len(s.Root.Doctors) == 1 {
		s.assignDocID = s.Root.Doctors[0].ID
	}
	s.assignCatID = ""
	needsCat := s.roomNeedsCategory(room.ID)
	if needsCat {
		if s.assignDocID != "" {
			s.assignCatID = s.matchCategoryForDoctor(s.assignDocID)
		}
		if s.assignCatID == "" && len(s.Root.Categories) == 1 {
			s.assignCatID = s.Root.Categories[0].ID
		}
	}
	if s.assignDocID != "" && (!needsCat || s.assignCatID != "") {
		s.submitAssign()
		return
	}
	s.assignQuery = ""
	s.renderAssignBody()
	s.assignModal.Open()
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
	for _, d := range weekDayOrder {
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

	delBtn := html.Button().Class(clsDelete).Attr("type", "button").Attr("name", ButtonRemoveShift).Text(lang.Translate("Delete").String()).
		OnClick(func(dom.Event) {
			s.editShiftModal.Close()
			root.deleteShift(s.editShiftID)
		})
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
		html.Div().Class(clsActions).Child(delBtn, cancelBtn, saveBtn),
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

// assignDialog es el diálogo mínimo al soltar una franja en weekgrid: solo pide el profesional (y especialidad solo si
// no se resuelve sola) para el rango ya arrastrado (D22).
func (s *Stage4Operacion) assignDialog() *dom.Element {
	s.assignNodes = dom.NewNodes()
	s.assignModal = &modaldialog.ModalDialog{
		Title:   lang.Text("Assign professional"),
		Content: html.Div().BindChildren(s.assignNodes),
	}
	return html.Div().Child(s.assignModal)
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

func containsFoldASCII(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	n := len(needle)
	if n > len(haystack) {
		return false
	}
	lower := func(b byte) byte {
		if b >= 'A' && b <= 'Z' {
			return b + ('a' - 'A')
		}
		return b
	}
	for i := 0; i <= len(haystack)-n; i++ {
		ok := true
		for j := 0; j < n; j++ {
			if lower(haystack[i+j]) != lower(needle[j]) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

func (s *Stage4Operacion) renderAssignBody() {
	if s.assignNodes == nil {
		return
	}
	root := s.Root

	when := root.roomName(s.assignRoomID) + " · " + lang.Translate(string(dayOfWeekName(s.assignDay))).String() + " " +
		time.FormatMinutes(int(s.assignStartMin)) + "–" + time.FormatMinutes(int(s.assignEndMin))

	// Paso 2 (solo en el caso raro de un box clínico donde el profesional elegido no tiene especialidad asignada):
	// lista abierta de especialidades; tocar una guarda al instante sin botón Guardar.
	if s.assignDocID != "" && s.roomNeedsCategory(s.assignRoomID) && s.assignCatID == "" {
		list := html.Div().Class(clsAlertsList)
		for _, c := range root.Categories {
			cat := c
			list.Child(html.Button().Class(clsItem).Attr("type", "button").
				Child(html.Span().Class(clsItemName).Text(cat.Label)).
				OnClick(func(dom.Event) {
					s.assignCatID = cat.ID
					s.submitAssign()
				}))
		}
		body := html.Div().Class(clsPanel).Child(
			html.Strong().Text(when),
			html.Span().Class(clsField).Text(lang.Translate("Specialty").String()),
			list,
		)
		s.assignNodes.Set([]*dom.Element{body})
		return
	}

	// Paso único: buscador + lista de profesionales YA abierta; tocar uno guarda y cierra al instante (sin botón Guardar).
	listNodes := dom.NewNodes()
	rebuildList := func(query string) {
		var items []*dom.Element
		for _, d := range root.Doctors {
			if query != "" && !containsFoldASCII(d.Name, query) && !containsFoldASCII(d.Specialty, query) {
				continue
			}
			doc := d
			info := html.Div().Class(clsItemInfo).Child(html.Span().Class(clsItemName).Text(doc.Name))
			if doc.Specialty != "" {
				info.Child(html.Span().Class(clsField).Text(doc.Specialty))
			}
			items = append(items, html.Button().Class(clsItem).Attr("type", "button").Child(info).
				OnClick(func(dom.Event) {
					s.assignDocID = doc.ID
					s.assignCatID = ""
					if s.roomNeedsCategory(s.assignRoomID) {
						s.assignCatID = s.matchCategoryForDoctor(doc.ID)
						if s.assignCatID == "" && len(root.Categories) == 1 {
							s.assignCatID = root.Categories[0].ID
						}
					}
					if !s.roomNeedsCategory(s.assignRoomID) || s.assignCatID != "" {
						s.submitAssign()
						return
					}
					s.renderAssignBody()
				}))
		}
		listNodes.Set(items)
	}
	rebuildList(s.assignQuery)

	search := html.Input("search").Class(clsInput).
		Attr("placeholder", lang.Translate("Professional or area").String()).
		Attr("value", s.assignQuery).
		OnInput(func(e dom.Event) {
			s.assignQuery = e.TargetValue()
			rebuildList(s.assignQuery)
		})

	body := html.Div().Class(clsPanel).Child(
		html.Strong().Text(when),
		search,
		html.Div().Class(clsAlertsList).BindChildren(listNodes),
	)
	s.assignNodes.Set([]*dom.Element{body})
}

func (s *Stage4Operacion) submitAssign() {
	root := s.Root
	if s.assignDocID == "" {
		root.notify(msgtype.Warning, lang.Translate("Select a professional").String())
		return
	}
	if s.roomNeedsCategory(s.assignRoomID) && s.assignCatID == "" {
		root.notify(msgtype.Warning, lang.Translate("Select a specialty").String())
		return
	}
	if s.assignStartMin >= s.assignEndMin {
		root.notify(msgtype.Warning, lang.Translate("Select at least one shift").String())
		return
	}
	shifts := []*roomlayout.RoomShift{{
		RoomId:     s.assignRoomID,
		CategoryId: s.assignCatID,
		OccupantId: s.assignDocID,
		DayOfWeek:  int64(s.assignDay),
		StartMin:   s.assignStartMin,
		EndMin:     s.assignEndMin,
	}}
	root.saveShifts(shifts, func() {
		if s.assignModal != nil {
			s.assignModal.Close()
		}
	})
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

// professionalOptions son los profesionales para el buscador: «Todos» para limpiar el filtro, luego cada profesional
// con su área a la derecha (por ella también filtra).
func (s *Stage4Operacion) professionalOptions() []selectsearch.SsOption {
	opts := make([]selectsearch.SsOption, 0, len(s.Root.Doctors)+1)
	opts = append(opts, selectsearch.SsOption{ID: "", Label: lang.Translate("All").String()})
	for _, d := range s.Root.Doctors {
		opts = append(opts, selectsearch.SsOption{ID: d.ID, Label: d.Name, Description: d.Specialty})
	}
	return opts
}

func (s *Stage4Operacion) renderAlertsPanel() *dom.Element {
	root := s.Root
	type alertTarget struct {
		key    string
		roomID string
		artID  string
	}
	var items []model.Item
	var targets []alertTarget

	for i, c := range root.shiftConflicts() {
		rName := root.roomName(c.RoomId)
		when := lang.Translate(string(dayOfWeekName(int(c.First.DayOfWeek)))).String() + " " +
			time.FormatMinutes(int(max(c.First.StartMin, c.Second.StartMin))) + "–" + time.FormatMinutes(int(min(c.First.EndMin, c.Second.EndMin)))
		key := fmt.Sprintf("conflict-%d-%s", i, c.RoomId)
		targets = append(targets, alertTarget{key: key, roomID: c.RoomId})
		items = append(items, model.Item{
			ID:          key,
			Label:       rName + " · " + when,
			Description: c.First.OccupantLabel + " / " + c.Second.OccupantLabel,
			Tone:        "danger",
		})
	}
	for i, sh := range root.outOfHoursShifts() {
		rName := root.roomName(sh.RoomID)
		when := lang.Translate(string(dayOfWeekName(sh.DayOfWeek))).String() + " " +
			time.FormatMinutes(int(sh.StartMin)) + "–" + time.FormatMinutes(int(sh.EndMin))
		key := fmt.Sprintf("ooh-%d-%s", i, sh.RoomID)
		targets = append(targets, alertTarget{key: key, roomID: sh.RoomID})
		items = append(items, model.Item{
			ID:          key,
			Label:       rName + " · " + when + " · " + lang.Translate("Outside opening hours").String(),
			Description: sh.OccupantLabel,
			Tone:        "danger",
		})
	}
	for _, art := range root.Artifacts {
		if art.Status != StatusOk {
			key := "art-" + art.ID
			targets = append(targets, alertTarget{key: key, artID: art.ID})
			items = append(items, model.Item{
				ID:          key,
				Label:       root.artifactName(art),
				Description: art.Reason,
				Tone:        "danger",
			})
		}
	}

	if len(items) == 0 {
		return html.Div().Class(clsPanel).Child(
			html.Span().Class(clsPanelTitle).Text(lang.Translate("Alerts").String()),
			html.Span().Class(clsField).Text(lang.Translate("No active alerts").String()),
		)
	}

	tl := &targetlist.TargetList{
		OnSelect: func(it targetlist.Item) {
			for _, t := range targets {
				if t.key != it.ID {
					continue
				}
				if t.roomID != "" {
					s.SelectedRoomID = t.roomID
					s.rerender()
					s.Root.ShowSecondary()
					return
				}
				if t.artID != "" {
					if root.stage3 != nil {
						root.stage3.SelectedArtifactID = t.artID
					}
					root.GoToStage(StageEquipment)
					return
				}
			}
		},
	}
	tl.Init(nil)
	tl.SetItems(items)
	return tl.Render()
}

// dayBlock es un bloque del día en minutos (mañana o tarde, roomlayout.Morning*/Afternoon*).
type dayBlock struct{ start, end int64 }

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
