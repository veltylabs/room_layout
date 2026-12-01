package ui

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/crud"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/msgtype"
	"webtyp.com/router"
	"webtyp.com/time"
	"webtyp.com/view"
)

// NewMap arma el mapa del recinto sobre las operaciones del módulo: al abrir lee los pisos,
// boxes, equipos y personal del servidor, y cada cambio se guarda en el momento. Abre siempre en
// «Operación», que es el uso de todos los días; dibujar la planta es la excepción («Configurar mapa»).
//
// Ejemplo: mapa := ui.NewMap(caller)
func NewMap(caller router.Caller) *RootView {
	return &RootView{caller: caller, ActiveStage: StageOperation}
}

// operation arma la operación de una entidad del módulo.
func operation(entity model.Model, action model.Action) router.Operation {
	return router.Operation{Module: roomlayout.ModelName, Entity: entity.ModelName(), Action: action}
}

// readAll es lo que pide una lectura completa (el tope de una página de crud).
var readAll = &crud.ReadArgs{Limit: crud.MaxPage}

// UseNotifier recibe los avisos de la plataforma: la app la llama al montar la pantalla.
func (r *RootView) UseNotifier(n view.Notifier) { r.notifier = n }

// savedAndReload confirma un guardado: avisa «Guardado» o error traducido (via view.NotifySave) y relee.
func (r *RootView) savedAndReload(err error) {
	if !view.NotifySave(r.notifier, err) {
		return
	}
	r.reload()
}

// notify muestra un aviso de la plataforma; sin plataforma (pruebas) no hay dónde mostrarlo.
func (r *RootView) notify(t msgtype.Type, msg string) {
	if r.notifier != nil {
		r.notifier.Notify(t, msg, view.Auto())
	}
}

// reload vuelve a leer todo del servidor y redibuja: el mapa muestra siempre lo guardado.
func (r *RootView) reload() {
	if r.caller == nil {
		return
	}
	floors := &roomlayout.FloorList{}
	r.caller.Call(operation(&roomlayout.Floor{}, model.Read), readAll, floors, func(err error) {
		if r.failed(err) {
			return
		}
		rooms := &roomlayout.RoomList{}
		r.caller.Call(operation(&roomlayout.Room{}, model.Read), readAll, rooms, func(err error) {
			if r.failed(err) {
				return
			}
			arts := &roomlayout.RoomArtifactList{}
			r.caller.Call(operation(&roomlayout.RoomArtifact{}, model.Read), readAll, arts, func(err error) {
				if r.failed(err) {
					return
				}
				occ := &roomlayout.OccupantOptionList{}
				r.caller.Call(operation(&roomlayout.OccupantOption{}, model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.OccupantOption{}}, occ, func(err error) {
					if r.failed(err) {
						return
					}
					if r.failed(r.fill(*floors, *rooms, *arts, *occ)) {
						return
					}
					devs := &roomlayout.DeviceOptionList{}
					r.caller.Call(operation(&roomlayout.DeviceOption{}, model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.DeviceOption{}}, devs, func(err error) {
						if r.failed(err) {
							return
						}
						r.Devices = make([]DeviceData, 0, len(*devs))
						for _, d := range *devs {
							r.Devices = append(r.Devices, DeviceData{ID: d.Id, Label: d.Label})
						}
						shifts := &roomlayout.RoomShiftList{}
						r.caller.Call(operation(&roomlayout.RoomShift{}, model.Read), readAll, shifts, func(err error) {
							if r.failed(err) {
								return
							}
							r.fillShifts(*shifts)
							cats := &roomlayout.CategoryOptionList{}
							r.caller.Call(operation(&roomlayout.CategoryOption{}, model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.CategoryOption{}}, cats, func(err error) {
								if err == nil {
									r.Categories = make([]CategoryData, 0, len(*cats))
									for _, c := range *cats {
										r.Categories = append(r.Categories, CategoryData{ID: c.Id, Label: c.Label})
									}
								}
								blocks := &roomlayout.DayBlockOptionList{}
								r.caller.Call(operation(&roomlayout.DayBlockOption{}, model.Read), &crud.ReadArgs{Limit: crud.MaxPage, Filter: &roomlayout.DayBlockOption{}}, blocks, func(err error) {
									if err == nil && len(*blocks) > 0 {
										r.DayBlocks = make([]DayBlockData, 0, len(*blocks))
										for _, b := range *blocks {
											r.DayBlocks = append(r.DayBlocks, DayBlockData{
												DayOfWeek:      int(b.DayOfWeek),
												MorningStart:   b.MorningStart,
												MorningEnd:     b.MorningEnd,
												AfternoonStart: b.AfternoonStart,
												AfternoonEnd:   b.AfternoonEnd,
												IsOpen:         b.IsOpen,
											})
										}
									}
									r.RebuildAllFloors()
								})
							})
						})
					})
				})
			})
		})
	})
}

// failed muestra el error como aviso de la plataforma (queda hasta que se cierra); los datos
// que había se conservan.
func (r *RootView) failed(err error) bool {
	if err == nil {
		return false
	}
	r.notify(msgtype.Error, view.ErrorMessage(err))
	return true
}

// fill pasa lo leído del servidor al mapa; un piso o box con celdas mal guardadas es un error.
func (r *RootView) fill(floors roomlayout.FloorList, rooms roomlayout.RoomList, arts roomlayout.RoomArtifactList, occ roomlayout.OccupantOptionList) error {
	r.Floors = make([]FloorData, 0, len(floors))
	for _, f := range floors {
		cells, err := splitCells(f.HabitableCells)
		if err != nil {
			return err
		}
		r.Floors = append(r.Floors, FloorData{ID: f.Id, Name: f.Name, Position: int(f.Position), HabitableCells: cells})
		if int(f.Cols) > r.Cols {
			r.Cols = int(f.Cols)
		}
		if int(f.Rows) > r.Rows {
			r.Rows = int(f.Rows)
		}
	}
	if r.ActiveFloor >= len(r.Floors) {
		r.ActiveFloor = 0
	}
	r.Rooms = make([]RoomData, 0, len(rooms))
	r.Inactive = r.Inactive[:0]
	for _, rm := range rooms {
		cells, err := splitCells(rm.Cells)
		if err != nil {
			return err
		}
		data := RoomData{ID: rm.Id, FloorID: rm.FloorId, Name: rm.Name, RoomType: rm.RoomType, Cells: cells}
		if !rm.IsActive {
			r.Inactive = append(r.Inactive, data) // desactivado por remodelación: no se dibuja; se ve en el filtro (D21)
			continue
		}
		r.Rooms = append(r.Rooms, data)
	}
	r.Artifacts = make([]ArtifactData, 0, len(arts))
	for _, a := range arts {
		r.Artifacts = append(r.Artifacts, ArtifactData{
			ID: a.Id, RoomID: a.RoomId, FloorID: r.floorOfRoom(a.RoomId), Kind: a.Kind, Cell: a.Cell,
			Status: a.Status, Reason: a.Reason, NextMaintenance: a.NextMaintenance, Items: a.Items, DeviceID: a.DeviceId, Leased: a.Leased,
		})
	}
	r.Doctors = make([]DoctorData, 0, len(occ))
	for _, o := range occ {
		r.Doctors = append(r.Doctors, DoctorData{ID: o.Id, Name: o.Label, Initials: initials(o.Label), Specialty: o.Area})
	}
	return nil
}

// fillShifts pasa al mapa los turnos semanales activos: son los que arman la semana de cada espacio.
func (r *RootView) fillShifts(list roomlayout.RoomShiftList) {
	r.Shifts = r.Shifts[:0]
	for _, sh := range list {
		if !sh.IsActive || sh.SpecificDate != 0 {
			continue
		}
		r.Shifts = append(r.Shifts, ShiftData{
			ID: sh.Id, RoomID: sh.RoomId, OccupantID: sh.OccupantId, OccupantLabel: sh.OccupantLabel, CategoryID: sh.CategoryId,
			DayOfWeek: int(sh.DayOfWeek), StartHour: time.FormatMinutes(int(sh.StartMin)), EndHour: time.FormatMinutes(int(sh.EndMin)),
			StartMin: sh.StartMin, EndMin: sh.EndMin,
		})
	}
}

// deleteShift quita un turno del espacio y relee el mapa.
func (r *RootView) deleteShift(id string) {
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomShiftList{} })
	lister.(view.Deleter).Delete([]string{id}, r.savedAndReload)
}

// updateShift mueve o ajusta un turno semanal existente (sala, día, inicio/fin) en el servidor y relee el mapa.
func (r *RootView) updateShift(id, roomID string, dayOfWeek int, startMin, endMin int64, onOK func()) {
	if r.caller == nil || id == "" {
		return
	}
	args := &crud.UpdateArgs{
		IDs:    []string{id},
		Fields: []string{roomlayout.RoomShift_.RoomId, roomlayout.RoomShift_.DayOfWeek, roomlayout.RoomShift_.StartMin, roomlayout.RoomShift_.EndMin},
		Record: &roomlayout.RoomShift{RoomId: roomID, DayOfWeek: int64(dayOfWeek), StartMin: startMin, EndMin: endMin},
	}
	r.caller.Call(operation(&roomlayout.RoomShift{}, model.Update), args, nil, func(err error) {
		if !view.NotifySave(r.notifier, err) {
			return
		}
		if onOK != nil {
			onOK()
		}
		r.reload()
	})
}

// repeatShift duplica un turno semanal existente en los días destino elegidos y guarda en un lote atómico.
func (r *RootView) repeatShift(sh ShiftData, targetDays []int) {
	if len(targetDays) == 0 {
		return
	}
	var batch []*roomlayout.RoomShift
	for _, wd := range targetDays {
		if wd == sh.DayOfWeek {
			continue
		}
		batch = append(batch, &roomlayout.RoomShift{
			RoomId:        sh.RoomID,
			OccupantId:    sh.OccupantID,
			OccupantLabel: sh.OccupantLabel,
			CategoryId:    sh.CategoryID,
			DayOfWeek:     int64(wd),
			StartMin:      sh.StartMin,
			EndMin:        sh.EndMin,
		})
	}
	r.saveShifts(batch, nil)
}

func (r *RootView) floorOfRoom(roomID string) string {
	for _, rm := range r.Rooms {
		if rm.ID == roomID {
			return rm.FloorID
		}
	}
	return ""
}

// saveFloor guarda un piso con el tamaño de cuadrícula actual. Un piso nuevo va con ID "".
func (r *RootView) saveFloor(f FloorData) {
	r.save(func() model.TableSlice { return &roomlayout.FloorList{} }, f.ID, floorColumns,
		&roomlayout.Floor{Name: f.Name, Position: int64(f.Position), Cols: int64(r.Cols), Rows: int64(r.Rows), HabitableCells: joinCells(f.HabitableCells)})
}

// Bordes de la cuadrícula del edificio para añadir o quitar filas/columnas desde un lado específico.
const (
	EdgeTop    = "top"
	EdgeBottom = "bottom"
	EdgeLeft   = "left"
	EdgeRight  = "right"
)

// ResizeEdge añade (delta=+1) o quita (delta=-1) una fila o columna en el borde indicado (top, bottom, left, right).
// Al añadir o quitar arriba/izquierda desplaza las celdas de pisos, espacios y equipos para conservar el plano.
// Si al quitar el borde está ocupado, avisa exactamente qué bloquea (piso, espacio o equipo).
func (r *RootView) ResizeEdge(edge string, delta int) {
	if delta == 0 {
		return
	}
	isRow := edge == EdgeTop || edge == EdgeBottom
	if isRow {
		next := r.Rows + delta
		if next < 4 || next > 40 {
			return
		}
	} else {
		next := r.Cols + delta
		if next < 6 || next > 40 {
			return
		}
	}

	if delta < 0 {
		if blocker := r.edgeBlocker(edge); blocker != "" {
			r.notify(msgtype.Warning, blocker)
			return
		}
	}

	shiftRow, shiftCol := 0, 0
	switch edge {
	case EdgeTop:
		r.Rows += delta
		shiftRow = delta // +1 baja todo 1 fila; -1 sube todo 1 fila
	case EdgeBottom:
		r.Rows += delta
	case EdgeLeft:
		r.Cols += delta
		shiftCol = delta // +1 corre todo 1 col a la derecha; -1 a la izquierda
	case EdgeRight:
		r.Cols += delta
	}

	if shiftRow != 0 || shiftCol != 0 {
		r.shiftAllCells(shiftRow, shiftCol)
		for _, rm := range r.Rooms {
			r.saveRoom(rm)
		}
		for _, a := range r.Artifacts {
			r.saveArtifact(a)
		}
	}
	r.gridChanged()
}

// edgeBlocker comprueba si el borde que se quiere quitar tiene celdas ocupadas en pisos, espacios o equipos,
// y devuelve un aviso concreto con el nombre de lo que bloquea.
func (r *RootView) edgeBlocker(edge string) string {
	matches := func(c roomlayout.Cell) bool {
		switch edge {
		case EdgeTop:
			return c.Row == 1
		case EdgeBottom:
			return c.Row == r.Rows
		case EdgeLeft:
			return c.Col == 1
		case EdgeRight:
			return c.Col == r.Cols
		}
		return false
	}
	for _, rm := range r.Rooms {
		for _, s := range rm.Cells {
			if c, ok := roomlayout.ParseCell(s); ok && matches(c) {
				return lang.Translate("Cannot shrink: space is on that edge").String() + " (" + rm.Name + ")"
			}
		}
	}
	for _, a := range r.Artifacts {
		if c, ok := roomlayout.ParseCell(a.Cell); ok && matches(c) {
			return lang.Translate("Cannot shrink: equipment is on that edge").String() + " (" + r.artifactName(a) + ")"
		}
	}
	for _, f := range r.Floors {
		for _, s := range f.HabitableCells {
			if c, ok := roomlayout.ParseCell(s); ok && matches(c) {
				return lang.Translate("Cannot shrink: floor plan is drawn on that edge").String() + " (" + f.Name + ")"
			}
		}
	}
	return ""
}

func (r *RootView) shiftAllCells(dRow, dCol int) {
	shiftList := func(cells []string) []string {
		out := make([]string, 0, len(cells))
		for _, s := range cells {
			if c, ok := roomlayout.ParseCell(s); ok {
				out = append(out, roomlayout.Cell{Col: c.Col + dCol, Row: c.Row + dRow}.String())
			}
		}
		return out
	}
	for i := range r.Floors {
		r.Floors[i].HabitableCells = shiftList(r.Floors[i].HabitableCells)
	}
	for i := range r.Rooms {
		r.Rooms[i].Cells = shiftList(r.Rooms[i].Cells)
	}
	for i := range r.Artifacts {
		if c, ok := roomlayout.ParseCell(r.Artifacts[i].Cell); ok {
			r.Artifacts[i].Cell = roomlayout.Cell{Col: c.Col + dCol, Row: c.Row + dRow}.String()
		}
	}
}

// ResizeGrid cambia el tamaño de la cuadrícula del edificio y guarda los pisos. Nunca deja fuera
// lo dibujado: si la cuadrícula quedaría más chica que alguna planta, espacio o equipo, no cambia
// y lo avisa.
//
// Ejemplo: mapa.ResizeGrid(22, 38)
func (r *RootView) ResizeGrid(cols, rows int) {
	minCols, minRows := r.usedExtent()
	if cols < minCols || rows < minRows {
		r.notify(msgtype.Warning, lang.Translate(msgGridTooSmall).String())
		r.Refresh()
		return
	}
	r.Cols, r.Rows = cols, rows
	r.gridChanged()
}

// msgGridTooSmall avisa que achicar la cuadrícula dejaría fuera parte del plano.
const msgGridTooSmall lang.Text = "The grid cannot be smaller than what is already drawn"

// usedExtent es la columna y la fila más lejanas que ocupa algo dibujado, en cualquier piso.
func (r *RootView) usedExtent() (cols, rows int) {
	grow := func(cells []string) {
		for _, s := range cells {
			if c, ok := roomlayout.ParseCell(s); ok {
				cols, rows = max(cols, c.Col), max(rows, c.Row)
			}
		}
	}
	for _, f := range r.Floors {
		grow(f.HabitableCells)
	}
	for _, rm := range r.Rooms {
		grow(rm.Cells)
	}
	for _, a := range r.Artifacts {
		grow([]string{a.Cell})
	}
	return cols, rows
}

// gridChanged redibuja y guarda todos los pisos con el nuevo tamaño de cuadrícula.
func (r *RootView) gridChanged() {
	r.RebuildAllFloors()
	for _, f := range r.Floors {
		r.saveFloor(f)
	}
}

// saveRoom guarda un box. Uno nuevo va con ID "".
func (r *RootView) saveRoom(rm RoomData) {
	r.save(func() model.TableSlice { return &roomlayout.RoomList{} }, rm.ID, roomColumns,
		&roomlayout.Room{FloorId: rm.FloorID, Name: rm.Name, RoomType: rm.RoomType, Cells: joinCells(rm.Cells), IsActive: true})
}

// saveArtifact guarda un equipo del mapa. Uno nuevo va con ID "".
func (r *RootView) saveArtifact(a ArtifactData) {
	r.save(func() model.TableSlice { return &roomlayout.RoomArtifactList{} }, a.ID, artifactColumns,
		&roomlayout.RoomArtifact{RoomId: a.RoomID, Kind: a.Kind, Cell: a.Cell, Status: a.Status, Reason: a.Reason, NextMaintenance: a.NextMaintenance, Items: a.Items, DeviceId: a.DeviceID, Leased: a.Leased})
}

// saveRoomsBatch actualiza varios espacios movidos juntos y relee una sola vez al terminar.
func (r *RootView) saveRoomsBatch(rooms []RoomData) {
	if r.caller == nil || len(rooms) == 0 {
		return
	}
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomList{} })
	updater := lister.(view.Updater)
	var saveNext func(idx int)
	saveNext = func(idx int) {
		rm := rooms[idx]
		rec := &roomlayout.Room{FloorId: rm.FloorID, Name: rm.Name, RoomType: rm.RoomType, Cells: joinCells(rm.Cells), IsActive: true}
		if idx == len(rooms)-1 {
			updater.Update([]string{rm.ID}, rec, roomColumns, r.savedAndReload)
			return
		}
		updater.Update([]string{rm.ID}, rec, roomColumns, func(err error) {
			if r.failed(err) {
				return
			}
			saveNext(idx + 1)
		})
	}
	saveNext(0)
}

// deactivateRoom desactiva un espacio por remodelación: deja de dibujarse y sus turnos pasados siguen existiendo (D21).
func (r *RootView) deactivateRoom(id string) {
	r.setRoomActive(id, false, r.savedAndReload)
}

// reactivateRoom vuelve a poner en el mapa un espacio desactivado (falla si otro activo ya usa su nombre).
func (r *RootView) reactivateRoom(id string) {
	r.setRoomActive(id, true, r.savedAndReload)
}

func (r *RootView) setRoomActive(id string, active bool, done func(error)) {
	args := &crud.UpdateArgs{IDs: []string{id}, Fields: []string{roomlayout.Room_.IsActive}, Record: &roomlayout.Room{IsActive: active}}
	r.caller.Call(operation(&roomlayout.Room{}, model.Update), args, nil, done)
}

// isRoomInUse dice si el servidor rechazó borrar un espacio porque tiene turnos o equipos: borrar un espacio solo
// tiene ese conflicto (roomlayout.ErrRoomInUse), y el error del cliente rpc conserva su tipo.
func isRoomInUse(err error) bool {
	return model.KindOf(err) == model.ErrorConflict
}

// deleteRoom borra un espacio sin turnos ni equipos. Si el servidor responde que está en uso, inUse decide qué
// ofrecer (desactivarlo); cualquier otro error se avisa como siempre (D21).
func (r *RootView) deleteRoom(id string, inUse func()) {
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomList{} })
	lister.(view.Deleter).Delete([]string{id}, func(err error) {
		if err != nil && isRoomInUse(err) {
			inUse()
			return
		}
		r.savedAndReload(err)
	})
}

// saveArtifactsBatch actualiza varios equipos movidos juntos y relee una sola vez al terminar.
func (r *RootView) saveArtifactsBatch(arts []ArtifactData) {
	if r.caller == nil || len(arts) == 0 {
		return
	}
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomArtifactList{} })
	updater := lister.(view.Updater)
	var saveNext func(idx int)
	saveNext = func(idx int) {
		a := arts[idx]
		rec := &roomlayout.RoomArtifact{
			RoomId: a.RoomID, Kind: a.Kind, Cell: a.Cell,
			Status: a.Status, Reason: a.Reason, NextMaintenance: a.NextMaintenance, Items: a.Items, DeviceId: a.DeviceID, Leased: a.Leased,
		}
		if idx == len(arts)-1 {
			updater.Update([]string{a.ID}, rec, artifactColumns, r.savedAndReload)
			return
		}
		updater.Update([]string{a.ID}, rec, artifactColumns, func(err error) {
			if r.failed(err) {
				return
			}
			saveNext(idx + 1)
		})
	}
	saveNext(0)
}

// deleteArtifact borra un equipo del mapa.
func (r *RootView) deleteArtifact(id string) {
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomArtifactList{} })
	lister.(view.Deleter).Delete([]string{id}, r.savedAndReload)
}

// Columnas que el mapa cambia al editar algo que ya existe (id y tenant los escribe el servidor).
var (
	floorColumns    = []string{roomlayout.Floor_.Name, roomlayout.Floor_.Position, roomlayout.Floor_.Cols, roomlayout.Floor_.Rows, roomlayout.Floor_.HabitableCells}
	roomColumns     = []string{roomlayout.Room_.FloorId, roomlayout.Room_.Name, roomlayout.Room_.RoomType, roomlayout.Room_.Cells, roomlayout.Room_.IsActive}
	artifactColumns = []string{roomlayout.RoomArtifact_.RoomId, roomlayout.RoomArtifact_.Kind, roomlayout.RoomArtifact_.Cell,
		roomlayout.RoomArtifact_.Status, roomlayout.RoomArtifact_.Reason, roomlayout.RoomArtifact_.NextMaintenance, roomlayout.RoomArtifact_.Items, roomlayout.RoomArtifact_.DeviceId, roomlayout.RoomArtifact_.Leased}
)

// save escribe un registro por el mismo camino que las pantallas de lista y relee al terminar: uno nuevo (id "") se
// crea (view.Saver); uno que ya existe se actualiza en las columnas que el mapa edita (view.Updater). Antes todo iba
// por Saver, que solo crea, y editar un piso, un espacio o un equipo ya guardado se rechazaba.
func (r *RootView) save(newList func() model.TableSlice, id string, columns []string, rec model.Model) {
	if r.caller == nil {
		return
	}
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}}, newList)
	if id == "" {
		lister.(view.Saver).Save([]model.Model{rec}, r.savedAndReload)
		return
	}
	lister.(view.Updater).Update([]string{id}, rec, columns, r.savedAndReload)
}

// splitCells lee los rectángulos guardados (roomlayout.EncodeArea) como celdas del mapa.
func splitCells(s string) ([]string, error) {
	area, err := roomlayout.DecodeArea(s)
	if err != nil {
		return nil, err
	}
	cells := make([]string, len(area))
	for i, c := range area {
		cells[i] = c.String()
	}
	return cells, nil
}

// joinCells guarda las celdas del mapa como rectángulos (roomlayout.EncodeArea).
func joinCells(cells []string) string {
	area := make([]roomlayout.Cell, 0, len(cells))
	for _, s := range cells {
		if c, ok := roomlayout.ParseCell(s); ok {
			area = append(area, c)
		}
	}
	return roomlayout.EncodeArea(area)
}

// initials: la primera letra de las dos primeras palabras ("Ana Torres" → "AT").
func initials(name string) string {
	out := ""
	for _, w := range fmt.Convert(name).Split(" ") {
		if w != "" && len(out) < 2 {
			out += w[:1]
		}
	}
	return out
}

// dayBlock devuelve los bloques mañana/tarde del día (1=Lun..6=Sáb) según el horario de la clínica (D9).
func (r *RootView) dayBlock(day int) DayBlockData {
	for _, b := range r.DayBlocks {
		if b.DayOfWeek == day {
			return b
		}
	}
	return DayBlockData{
		DayOfWeek:      day,
		MorningStart:   roomlayout.MorningStartMin,
		MorningEnd:     roomlayout.MorningEndMin,
		AfternoonStart: roomlayout.AfternoonStartMin,
		AfternoonEnd:   roomlayout.AfternoonEndMin,
		IsOpen:         day != 0,
	}
}

// saveShifts guarda uno o más turnos semanales en una sola operación atómica (D8 habilita la especialidad en la sala).
func (r *RootView) saveShifts(shifts []*roomlayout.RoomShift, onOK func()) {
	if r.caller == nil || len(shifts) == 0 {
		return
	}
	recs := make([]model.Model, len(shifts))
	for i, sh := range shifts {
		recs[i] = sh
	}
	lister := view.NewCallerLister(r.caller, view.Ops{Module: roomlayout.ModelName, Page: view.Page{First: view.All}},
		func() model.TableSlice { return &roomlayout.RoomShiftList{} })
	lister.(view.Saver).Save(recs, func(err error) {
		if !view.NotifySave(r.notifier, err) {
			return
		}
		if onOK != nil {
			onOK()
		}
		r.reload()
	})
}

var (
	_ dom.Component     = (*RootView)(nil)
	_ view.UsesNotifier = (*RootView)(nil)
)
