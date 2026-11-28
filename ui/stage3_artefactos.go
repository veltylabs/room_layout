package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/widget"
)

type floorArtLayer struct {
	floorID string
	tokens  *dom.SignalNodes
}

type movedArtifact struct {
	art  ArtifactData
	cell string
}

type Stage3Artefactos struct {
	dom.Element
	Root *RootView

	IsPlacing          bool
	PlacingKind        string
	asideNodes         *dom.SignalNodes // el panel lateral (rebuildAside)
	SelectedArtifactID string
	selectedArtIDs     []string
	sliderNodes        *dom.SignalNodes

	drag       boardDrag
	dragKind   int
	dragFloor  string
	movingArts []movedArtifact
	boardGen   int
	boardCols  int
	boardRows  int
	artLayers  []floorArtLayer
}

func (s *Stage3Artefactos) Render() *dom.Element {
	root := s.Root

	header := root.header(2)

	help := stageHelp("Place the equipment in each space. Touch a piece of equipment to select it, change its status or remove it.")

	columns := html.Div().Class(clsColumns)

	// Left: Content (Floor Slider)
	content := html.Div().Class(clsContent)

	s.sliderNodes = dom.NewNodes(s.buildFloorCards()...)
	slider := html.Div().Class(clsFloorStrip).BindChildren(s.sliderNodes)

	content.Child(slider)

	// Right: Aside (Selected Inspector & Catalog): su propia región, que Refresh vuelve a armar al tocar un equipo.
	s.asideNodes = dom.NewNodes(s.asideContent()...)
	aside := html.Aside().Class(clsAside).BindChildren(s.asideNodes)
	columns.Child(content, aside)

	layout := html.Div().Class(clsStage).
		Child(header, help, columns)

	return layout
}

func (s *Stage3Artefactos) RebuildFloors() {
	root := s.Root
	// Conserva los tableros montados al guardar/mover equipos (sin salto de scroll).
	if s.sliderNodes != nil && len(s.artLayers) == len(root.shownFloors()) && s.boardCols == root.Cols && s.boardRows == root.Rows {
		same := true
		for idx, fIdx := range root.shownFloors() {
			if s.artLayers[idx].floorID != root.Floors[fIdx].ID {
				same = false
				break
			}
		}
		if same {
			s.repaintTokens()
			if s.asideNodes != nil {
				s.asideNodes.Set(s.asideContent())
			}
			return
		}
	}
	if s.sliderNodes != nil {
		s.boardGen++
		s.sliderNodes.Set(s.buildFloorCards())
	}
	if s.asideNodes != nil {
		s.asideNodes.Set(s.asideContent())
	}
}

func (s *Stage3Artefactos) isArtSelected(id string) bool {
	if s.SelectedArtifactID == id {
		return true
	}
	for _, sid := range s.selectedArtIDs {
		if sid == id {
			return true
		}
	}
	return false
}

func (s *Stage3Artefactos) repaintTokens() {
	for _, l := range s.artLayers {
		l.tokens.Set(s.floorTokenElements(l.floorID))
	}
}

func (s *Stage3Artefactos) floorTokenElements(floorID string) []*dom.Element {
	root := s.Root
	var out []*dom.Element

	// Resalta la(s) sala(s) destino mientras se arrastran equipos encima.
	if s.dragKind == dragMoveSet && s.dragFloor == floorID && len(s.movingArts) > 0 {
		var shownRoomIDs []string
		for _, ma := range s.movingArts {
			rm := FindRoomByCell(root.Rooms, floorID, ma.cell)
			if rm == nil {
				continue
			}
			seen := false
			for _, id := range shownRoomIDs {
				if id == rm.ID {
					seen = true
					break
				}
			}
			if !seen {
				shownRoomIDs = append(shownRoomIDs, rm.ID)
				out = append(out, roomDropHighlight(rm.Cells, root.Cols, root.Rows)...)
			}
		}
	}

	movingCell := func(id string) (string, bool) {
		for _, ma := range s.movingArts {
			if ma.art.ID == id {
				return ma.cell, true
			}
		}
		return "", false
	}

	for _, art := range root.Artifacts {
		if art.FloorID != floorID {
			continue
		}
		cellStr := art.Cell
		if mc, ok := movingCell(art.ID); ok {
			cellStr = mc
		}
		cell, ok := roomlayout.ParseCell(cellStr)
		if !ok {
			continue
		}
		artifact := art
		tokEl := html.Div().Class("tok", clsArtifact).
			Attr("title", root.artifactName(artifact)).
			Child(html.Span().Class("tok-code").Text(artifactKindCode(artifact.Kind)))

		tokStyle := "z-index: 3; position: relative; place-self: center; pointer-events: none; width: 24px; height: 24px; border-radius: 50%; font-weight: 800; font-size: 10px; display: inline-flex; align-items: center; justify-content: center; background: var(--color-background); border: 2px solid var(--color-primary); color: var(--color-primary); box-shadow: 0 1px 4px rgba(0,0,0,0.3);"
		switch artifact.Status {
		case StatusWarn:
			tokStyle = "z-index: 3; position: relative; place-self: center; pointer-events: none; width: 24px; height: 24px; border-radius: 50%; font-weight: 800; font-size: 10px; display: inline-flex; align-items: center; justify-content: center; background: var(--color-background); border: 2px solid var(--color-accent, #e8a33d); color: var(--color-accent, #e8a33d); box-shadow: 0 1px 4px rgba(0,0,0,0.3);"
			tokEl.Child(applyStyle(html.Span().Class("bang"), "position:absolute;top:-4px;right:-4px;width:12px;height:12px;border-radius:50%;background:var(--color-accent, #e8a33d);color:#fff;font-size:8px;font-weight:800;display:flex;align-items:center;justify-content:center;").Text("!"))
		case StatusCrit:
			tokStyle = "z-index: 3; position: relative; place-self: center; pointer-events: none; width: 24px; height: 24px; border-radius: 50%; font-weight: 800; font-size: 10px; display: inline-flex; align-items: center; justify-content: center; background: rgba(186, 44, 13, 0.2); border: 2px solid var(--color-danger, #ba2c0d); color: var(--color-danger, #ba2c0d); box-shadow: 0 1px 4px rgba(0,0,0,0.3);"
			tokEl.Child(applyStyle(html.Span().Class("bang"), "position:absolute;top:-4px;right:-4px;width:12px;height:12px;border-radius:50%;background:var(--color-danger, #ba2c0d);color:#fff;font-size:8px;font-weight:800;display:flex;align-items:center;justify-content:center;").Text("!"))
		}
		if s.isArtSelected(artifact.ID) {
			tokStyle += " box-shadow: 0 0 0 3px #ffffff, 0 0 6px var(--color-accent); background: var(--color-accent); border-color: var(--color-accent); color: #ffffff;"
		}
		applyStyle(tokEl, fmt.Sprintf("grid-row: %d; grid-column: %d; ", cell.Row, cell.Col)+tokStyle)
		out = append(out, tokEl)
	}
	if s.dragFloor == floorID {
		if mq := s.drag.marqueeElement(); mq != nil {
			out = append(out, mq)
		}
	}
	return out
}

func (s *Stage3Artefactos) buildFloorCards() []*dom.Element {
	root := s.Root
	s.boardCols, s.boardRows = root.Cols, root.Rows
	s.artLayers = s.artLayers[:0]
	var cards []*dom.Element

	for _, i := range root.shownFloors() {
		fl := &root.Floors[i]

		floorCard := html.Article().Class(clsFloor)
		fHeader := html.Div().Class(clsFloorHeader).
			Child(
				html.Span().Class(clsFloorBadge).Text(fmt.Sprint(fl.Position)),
				html.Span().Class(clsFloorName).Text(fl.Name),
			)

		gridStyle := boardGridStyle(root.Cols, root.Rows, false) + " cursor: pointer; touch-action: none; user-select: none; -webkit-user-select: none;"
		gridEl := applyStyle(html.Div().Class("grid", clsBoard), gridStyle)
		for _, rect := range floorSurfaceRects(fl, root.Rooms, "", plain) {
			gridEl.Child(rect)
		}
		for _, outline := range root.roomOutlines(fl.ID, "", plain, nameTop) {
			gridEl.Child(outline)
		}

		tokNodes := dom.NewNodes(s.floorTokenElements(fl.ID)...)
		s.artLayers = append(s.artLayers, floorArtLayer{floorID: fl.ID, tokens: tokNodes})
		gridEl.Child(html.Div().StyleProp("display", "contents").BindChildren(tokNodes))

		gridEl.OnPointerDown(func(e dom.Event) {
			row, col, ok := eventCell(e, root.Cols, root.Rows)
			if !ok {
				return
			}
			coord := FormatCell(row, col)
			if s.IsPlacing {
				room := FindRoomByCell(root.Rooms, fl.ID, coord)
				if room == nil || FindArtifactByCell(root.Artifacts, fl.ID, coord) != nil {
					return
				}
				if s.PlacingKind == ArtifactAgenda {
					for _, a := range root.Artifacts {
						if a.RoomID == room.ID && a.Kind == ArtifactAgenda {
							return
						}
					}
				}
				s.IsPlacing = false
				root.saveArtifact(ArtifactData{
					RoomID: room.ID, FloorID: fl.ID, Kind: s.PlacingKind, Cell: coord, Status: StatusOk,
				})
				return
			}

			hit := FindArtifactByCell(root.Artifacts, fl.ID, coord)
			if hit != nil {
				if !s.isArtSelected(hit.ID) {
					s.SelectedArtifactID = hit.ID
					s.selectedArtIDs = []string{hit.ID}
				}
				s.dragKind = dragMoveSet
				s.dragFloor = fl.ID
				s.drag.begin(row, col)
				s.movingArts = s.movingArts[:0]
				for _, a := range root.Artifacts {
					if a.FloorID == fl.ID && s.isArtSelected(a.ID) {
						s.movingArts = append(s.movingArts, movedArtifact{art: a, cell: a.Cell})
					}
				}
				s.repaintTokens()
				if s.asideNodes != nil {
					s.asideNodes.Set(s.asideContent())
				}
				return
			}

			// Arrastrar en vacío dibuja el mismo marco de selección múltiple que en «Espacios».
			s.dragKind = dragMarquee
			s.dragFloor = fl.ID
			s.drag.beginMarquee(row, col)
			s.repaintTokens()
		}).
			OnPointerMove(func(e dom.Event) {
				if s.dragKind == dragNone || s.dragFloor != fl.ID {
					return
				}
				row, col, ok := eventCell(e, root.Cols, root.Rows)
				_, _, changed := s.drag.step(row, col)
				if !ok || !changed {
					return
				}
				switch s.dragKind {
				case dragMarquee:
					s.drag.mqR1, s.drag.mqC1 = row, col
					s.repaintTokens()
				case dragMoveSet:
					dr, dc := s.drag.delta(row, col)
					next := make([]string, len(s.movingArts))
					allowed := func(coord string) bool {
						other := FindArtifactByCell(root.Artifacts, fl.ID, coord)
						return other == nil || s.isArtSelected(other.ID)
					}
					for idx, ma := range s.movingArts {
						shifted, ok := shiftCoords([]string{ma.art.Cell}, dr, dc, root.Rows, root.Cols, allowed)
						if !ok {
							return
						}
						next[idx] = shifted[0]
					}
					for idx := range s.movingArts {
						s.movingArts[idx].cell = next[idx]
					}
					s.drag.moved = dr != 0 || dc != 0
					s.repaintTokens()
				}
			}).
			OnPointerUp(func(dom.Event) { s.endArtifactDrag(fl.ID) }).
			OnPointerLeave(func(dom.Event) { s.endArtifactDrag(fl.ID) })

		floorCard.Key(fmt.Sprintf("floor-s3-%d-%s-%dx%d", s.boardGen, fl.ID, root.Cols, root.Rows)).
			Child(fHeader, gridEl)

		cards = append(cards, floorCard)
	}

	return cards
}

func (s *Stage3Artefactos) endArtifactDrag(floorID string) {
	kind := s.dragKind
	if kind == dragNone || s.dragFloor != floorID {
		return
	}
	s.dragKind = dragNone
	switch kind {
	case dragMarquee:
		s.drag.marqueeOn = false
		s.selectedArtIDs = nil
		s.SelectedArtifactID = ""
		for _, a := range s.Root.Artifacts {
			if a.FloorID == floorID && s.drag.inMarquee([]string{a.Cell}) {
				s.selectedArtIDs = append(s.selectedArtIDs, a.ID)
			}
		}
		if len(s.selectedArtIDs) == 1 {
			s.SelectedArtifactID = s.selectedArtIDs[0]
		}
		s.repaintTokens()
		if s.asideNodes != nil {
			s.asideNodes.Set(s.asideContent())
		}
	case dragMoveSet:
		if s.drag.moved && len(s.movingArts) > 0 {
			updated := make([]ArtifactData, 0, len(s.movingArts))
			for _, ma := range s.movingArts {
				a := ma.art
				a.Cell = ma.cell
				// Si se soltó dentro de otro espacio, se vincula a ese espacio automáticamente.
				if rm := FindRoomByCell(s.Root.Rooms, floorID, a.Cell); rm != nil {
					a.RoomID = rm.ID
				}
				updated = append(updated, a)
			}
			s.movingArts = nil
			s.Root.saveArtifactsBatch(updated)
		} else {
			s.movingArts = nil
			s.repaintTokens()
		}
	}
}

func catalogItem(kind, code string, s *Stage3Artefactos, root *RootView) *dom.Element {
	btn := html.Button().Class(clsItem).Attr("type", "button").Attr("name", ButtonPlace(kind))
	if s.IsPlacing && s.PlacingKind == kind {
		btn.SetState(widget.Selected) // elegido: el próximo toque en una celda libre lo ubica
	}
	btn.Child(
		html.Span().Class("ic").Text(code+" · "),
		html.Span().Text(artifactKindLabel(kind)),
	)
	btn.OnClick(func(dom.Event) {
		s.IsPlacing = true
		s.PlacingKind = kind
		s.SelectedArtifactID = ""
		root.Refresh()
	})
	return btn
}

func artifactKindCode(kind string) string {
	switch kind {
	case ArtifactAgenda:
		return "AG"
	case ArtifactPC:
		return "PC"
	case ArtifactPrinter:
		return "IMP"
	case ArtifactGastro:
		return "GAS"
	case ArtifactChair:
		return "SD"
	case ArtifactECG:
		return "ECG"
	case ArtifactMonitor:
		return "MON"
	case ArtifactSupply:
		return "INS"
	default:
		return "EQ"
	}
}

// artifactKindLabel es el nombre de un tipo de equipo, traducido. Un solo lugar para cada nombre:
// lo usan el catálogo, la etiqueta del equipo seleccionado y las alertas.
func artifactKindLabel(kind string) string {
	return lang.Translate(string(artifactKindKey(kind))).String()
}

func artifactKindKey(kind string) lang.Text {
	switch kind {
	case ArtifactAgenda:
		return "Medical agenda"
	case ArtifactPC:
		return "Computer"
	case ArtifactPrinter:
		return "Printer"
	case ArtifactGastro:
		return "Gastroscope"
	case ArtifactChair:
		return "Dental chair"
	case ArtifactECG:
		return "Electrocardiograph"
	case ArtifactMonitor:
		return "Vital signs monitor"
	case ArtifactSupply:
		return "Clinical supplies"
	default:
		return "Equipment"
	}
}

// setArtifactStatus cambia el estado de un equipo y lo guarda; al pasar a alerta sin motivo,
// le pone el motivo por defecto de ese estado.
func setArtifactStatus(root *RootView, a ArtifactData, status, defaultReason string) {
	a.Status = status
	if a.Reason == "" {
		a.Reason = defaultReason
	}
	root.saveArtifact(a)
}

// networkDeviceField es «Equipo de red»: cuál computador o impresora de device_manager es este artefacto. Al elegirlo
// se guarda, y quien tiene turno en este espacio puede entrar desde ese PC.
func networkDeviceField(root *RootView, art ArtifactData) *dom.Element {
	sel := dom.NewElement("select").Class(clsInput).Attr("name", FieldDeviceID)
	none := html.Option("", lang.Translate("Not linked").String())
	if art.DeviceID == "" {
		none.Attr("selected", "")
	}
	sel.Child(none)
	for _, d := range root.Devices {
		opt := html.Option(d.ID, d.Label)
		if d.ID == art.DeviceID {
			opt.Attr("selected", "")
		}
		sel.Child(opt)
	}
	sel.OnChange(func(e dom.Event) {
		a := art
		a.DeviceID = e.TargetValue()
		root.saveArtifact(a)
	})
	return html.Label().Class(clsField).Text(lang.Translate("Network device").String()).Child(sel)
}

// rebuildAside vuelve a armar el panel lateral: el equipo seleccionado y el catálogo.
func (s *Stage3Artefactos) rebuildAside() {
	if s.asideNodes != nil {
		s.asideNodes.Set(s.asideContent())
	}
}

// asideContent es el panel lateral: el equipo seleccionado (si hay) y el catálogo para ubicar uno nuevo.
func (s *Stage3Artefactos) asideContent() []*dom.Element {
	root := s.Root
	var out []*dom.Element

	var selectedArt *ArtifactData
	if s.SelectedArtifactID != "" {
		for i := range root.Artifacts {
			if root.Artifacts[i].ID == s.SelectedArtifactID {
				selectedArt = &root.Artifacts[i]
				break
			}
		}
	}

	if selectedArt != nil {
		roomName := "Sin asignar"
		for _, rm := range root.Rooms {
			if rm.ID == selectedArt.RoomID {
				roomName = rm.Name
				break
			}
		}

		inspectorPanel := html.Div().Class(clsPanel).
			Child(
				html.Div().Class("rm-sel-header").
					Child(
						html.Span().Class(clsPanelTitle).Text(lang.Translate("Selected equipment").String()),
						html.Button().Class(clsButton).Text("✕").
							OnClick(func(dom.Event) {
								s.SelectedArtifactID = ""
								root.Refresh()
							}),
					),
				html.Div().Class("sel-card").
					Child(
						applyStyle(html.Div().Class("tok", "sel"),
							"width:28px;height:28px;border-radius:50%;background:var(--color-primary);color:#fff;display:flex;align-items:center;justify-content:center;font-weight:800;").
							Child(html.Span().Text(artifactKindCode(selectedArt.Kind))),
						html.Div().Class("rm-sel-details").
							Child(
								html.Strong().Text(root.artifactName(*selectedArt)),
								html.Span().Class(clsField).Text(lang.Translate("Location").String()+": "+roomName+" ("+selectedArt.Cell+")"),
							),
					),
				html.Label().Class(clsField).Text(lang.Translate("Status").String()).
					Child(
						html.Div().Class(clsSeg).
							Child(
								func() *dom.Element {
									btn := html.Button().Class(clsSegItem).Text(lang.Translate("Normal").String())
									if selectedArt.Status == StatusOk {
										btn.SetState(widget.Selected)
									}
									return btn.OnClick(func(dom.Event) {
										setArtifactStatus(root, *selectedArt, StatusOk, "")
									})
								}(),
								func() *dom.Element {
									btn := html.Button().Class(clsSegItem).Text(lang.Translate("Warning").String())
									if selectedArt.Status == StatusWarn {
										btn.SetState(widget.Selected)
									}
									return btn.OnClick(func(dom.Event) {
										setArtifactStatus(root, *selectedArt, StatusWarn, lang.Translate("Needs periodic review").String())
									})
								}(),
								func() *dom.Element {
									btn := html.Button().Class(clsSegItem).Text(lang.Translate("Critical").String())
									if selectedArt.Status == StatusCrit {
										btn.SetState(widget.Selected)
									}
									return btn.OnClick(func(dom.Event) {
										setArtifactStatus(root, *selectedArt, StatusCrit, lang.Translate("Out of service").String())
									})
								}(),
							),
					),
			)

		leased := html.Input("checkbox").Attr("aria-label", lang.Translate("Leased").String())
		if selectedArt.Leased {
			leased.Attr("checked", "checked")
		}
		inspectorPanel.Child(html.Label().Class(clsField).Child(
			leased.OnChange(func(dom.Event) {
				a := *selectedArt
				a.Leased = !a.Leased
				root.saveArtifact(a)
			}),
			html.Span().Text(lang.Translate("Leased").String()+" — "+lang.Translate("belongs to a third party that provides a service here").String()),
		))

		if roomlayout.KindHasNetwork(selectedArt.Kind) {
			inspectorPanel.Child(networkDeviceField(root, *selectedArt))
		}

		if selectedArt.Status != StatusOk {
			reasonInput := html.Label().Class(clsField).Text(lang.Translate("Alert reason").String()).
				Child(
					html.Input("text").Class(clsInput).
						Attr("value", selectedArt.Reason).
						OnChange(func(e dom.Event) {
							a := *selectedArt
							a.Reason = e.TargetValue()
							root.saveArtifact(a)
						}),
				)
			inspectorPanel.Child(reasonInput)
		}

		deleteBtn := html.Button().Class(clsDanger).
			Text(lang.Translate("Remove from map").String()).
			OnClick(func(dom.Event) {
				s.SelectedArtifactID = ""
				root.deleteArtifact(selectedArt.ID)
			})
		inspectorPanel.Child(deleteBtn)

		out = append(out, inspectorPanel)
	}

	// Catalog Panel
	catalogPanel := html.Div().Class(clsPanel).
		Child(
			html.Span().Class(clsPanelTitle).Text(lang.Translate("Equipment catalog").String()),
			html.P().Class(clsField).Text(lang.Translate("Touch an item to place it on the map").String()+":"),
			placingHint(s, root),
			html.Div().Class("cat").
				Child(
					catalogItem(ArtifactAgenda, "AG", s, root),
					catalogItem(ArtifactPC, "PC", s, root),
					catalogItem(ArtifactPrinter, "IMP", s, root),
					catalogItem(ArtifactGastro, "GAS", s, root),
					catalogItem(ArtifactChair, "SD", s, root),
					catalogItem(ArtifactECG, "ECG", s, root),
					catalogItem(ArtifactMonitor, "MON", s, root),
					catalogItem(ArtifactSupply, "INS", s, root),
				),
		)

	out = append(out, catalogPanel)
	return out
}

// placingHint dice, en el panel que se arma de nuevo en cada Refresh, qué equipo se está ubicando y cómo cancelarlo;
// sin equipo elegido es un nodo vacío.
func placingHint(s *Stage3Artefactos, root *RootView) *dom.Element {
	hint := html.Div()
	if !s.IsPlacing {
		return hint
	}
	return hint.Class(clsItem).Child(
		html.Span().Class(clsItemName).Text(artifactKindLabel(s.PlacingKind)+": "+lang.Translate("Touch a free cell inside a room to place it").String()),
		html.Button().Class(clsButton).Attr("type", "button").Text(lang.Translate("Cancel").String()).
			OnClick(func(dom.Event) {
				s.IsPlacing = false
				root.Refresh()
			}),
	)
}
