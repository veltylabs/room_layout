package ui

import (
	"webtyp.com/components/stepindicator"
	"webtyp.com/dom"
	"webtyp.com/fmt"
	"webtyp.com/html"
	"webtyp.com/lang"
	"webtyp.com/layout"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
	"webtyp.com/widget"
)

const (
	NameRoomMap = widget.Name("room-map")
)

type options struct {
	label string
}

type Option func(*options)

func WithLabel(label string) Option {
	return func(o *options) {
		o.label = label
	}
}

type RootView struct {
	dom.Element

	caller router.Caller
	ids    model.IDGenerator

	ActiveStage    int // StagePlan … StageOperation
	ActiveStageSig *dom.SignalString
	stages         *layout.Deck // monta solo la etapa activa (layout.NewStepDeck)
	ActiveFloor    int

	verCount int
	VerSig   *dom.SignalString
	notifier view.Notifier // los avisos de la plataforma: «Guardado» o el error al leer o guardar

	newOccupant OccupantForm // alta de ocupantes desde el mapa (Steps.NewOccupant); nil = no se ofrece

	Cols int
	Rows int

	Floors     []FloorData
	Rooms      []RoomData
	Inactive   []RoomData // espacios desactivados (remodelación): solo se listan en el filtro de «Espacios» (D21)
	Artifacts  []ArtifactData
	Shifts     []ShiftData
	Doctors    []DoctorData
	Devices    []DeviceData   // equipos de red para vincular un PC (device_option)
	Categories []CategoryData // especialidades del catálogo (category_option, D8)
	DayBlocks  []DayBlockData // bloques mañana/tarde del horario de la clínica (day_block_option, D9)

	stage1 *Stage1Planta
	stage2 *Stage2Espacios
	stage3 *Stage3Artefactos
	stage4 *Stage4Operacion
}

// Etapas del mapa, en el orden del indicador de pasos. El mapa abre en StageOperation (NewMap).
const (
	StagePlan      = 0 // dibujar la planta
	StageSpaces    = 1 // marcar los boxes
	StageEquipment = 2 // ubicar los equipos
	StageOperation = 3 // asignar profesionales y ver la ocupación
)

func (r *RootView) WidgetName() widget.Name { return NameRoomMap }
func (r *RootView) WidgetKind() widget.Kind { return widget.Tabs }

func (r *RootView) Init(_ dom.Ctx) {
	if r.ActiveStageSig == nil {
		r.ActiveStageSig = dom.NewString(fmt.Sprint(r.ActiveStage))
	}
	if r.stages == nil {
		r.stages = layout.NewStepDeck(r.ActiveStageSig)
	}
	if r.VerSig == nil {
		r.VerSig = dom.NewString("0")
	}
	r.stage1 = &Stage1Planta{Root: r}
	r.stage2 = &Stage2Espacios{Root: r}
	r.stage3 = &Stage3Artefactos{Root: r}
	r.stage4 = &Stage4Operacion{Root: r}
	r.reload()
}

func (r *RootView) GoToStage(idx int) {
	if idx < 0 {
		idx = 0
	}
	if idx > StageOperation {
		idx = StageOperation
	}
	r.ActiveStage = idx
	if r.stages != nil {
		r.stages.Open(fmt.Sprint(idx))
	}
	r.Refresh()
}

// Refresh avisa que cambiaron los datos: las celdas que escuchan VerSig se repintan, y el panel lateral de la etapa
// activa se vuelve a armar. Es fino a propósito: «Espacios» lo llama en cada celda que se pinta al arrastrar, y
// redibujar la etapa entera ahí rehacía las celdas bajo el puntero y congelaba la pantalla.
func (r *RootView) Refresh() {
	r.verCount++
	if r.VerSig != nil {
		r.VerSig.Set(fmt.Sprint(r.verCount))
	}
	if r.ActiveStageSig != nil {
		r.ActiveStageSig.Set(fmt.Sprint(r.ActiveStage))
	}
	if p := r.activeAside(); p != nil {
		p.rebuildAside()
	}
}

// asideRebuilder es una etapa cuyo panel lateral muestra lo seleccionado (un equipo, un espacio) y se arma de nuevo en
// cada Refresh.
type asideRebuilder interface{ rebuildAside() }

// activeAside es la etapa activa si tiene panel lateral que se arma de nuevo; nil si no.
func (r *RootView) activeAside() asideRebuilder {
	switch {
	case r.ActiveStage == StageEquipment && r.stage3 != nil:
		return r.stage3
	case r.ActiveStage == StageOperation && r.stage4 != nil:
		return r.stage4
	}
	return nil
}

// header es el encabezado de las etapas de diseño: los cuatro pasos y, a la derecha, lo que la
// etapa agregue (el selector de piso).
func (r *RootView) header(active int, actions ...dom.Component) *dom.Element {
	stepper := &stepindicator.StepIndicator{
		Steps:    []stepindicator.Step{{Label: "Floor plan"}, {Label: "Spaces"}, {Label: "Equipment"}, {Label: "Operation"}},
		Active:   active,
		OnChange: r.GoToStage,
	}
	return html.Header().Class(clsHeader).Child(stepper, html.Div().Class(clsActions).Child(actions...))
}

// shownFloors son los índices de los pisos que se dibujan: todos, en la misma fila que «Operación» (dos a la vista
// si caben, uno si no; PartFloorStrip). ActiveFloor sigue siendo el piso que se está editando.
func (r *RootView) shownFloors() []int {
	if r.ActiveFloor < 0 || r.ActiveFloor >= len(r.Floors) {
		r.ActiveFloor = 0
	}
	out := make([]int, len(r.Floors))
	for i := range r.Floors {
		out[i] = i
	}
	return out
}

// isActiveFloor responde si floorID es el piso que se está editando.
func (r *RootView) isActiveFloor(floorID string) bool {
	return r.ActiveFloor >= 0 && r.ActiveFloor < len(r.Floors) && r.Floors[r.ActiveFloor].ID == floorID
}

// stageHelp es la línea bajo los pasos: para qué sirve la etapa activa, y lo que la etapa agregue (una leyenda).
func stageHelp(text lang.Text, extra ...dom.Component) *dom.Element {
	return html.Div().Class(clsHelpLine).Child(html.Span().Text(lang.Translate(text).String())).Child(extra...)
}

func (r *RootView) RebuildAllFloors() {
	switch r.ActiveStage {
	case 0:
		if r.stage1 != nil {
			r.stage1.RebuildFloors()
		}
	case 1:
		if r.stage2 != nil {
			r.stage2.RebuildFloors()
		}
	case 2:
		if r.stage3 != nil {
			r.stage3.RebuildFloors()
		}
	case 3:
		if r.stage4 != nil {
			r.stage4.RebuildFloors()
		}
	}
	r.Refresh()
}

func (r *RootView) NewID() string {
	if r.ids != nil {
		return r.ids.NewID()
	}
	return fmt.Sprint(r.Cols*1000 + len(r.Rooms)*100 + len(r.Artifacts) + 1)
}

// AddFloor crea un piso nuevo y lo guarda en el momento; el servidor le pone su id.
//
// Ejemplo: mapa.AddFloor("Piso 3")
// Cuadrícula con la que nace el primer piso de un mapa vacío: después se ajusta con los botones de «Planta».
const (
	DefaultGridCols = 22
	DefaultGridRows = 34
)

func (r *RootView) AddFloor(name string) {
	if r.Cols <= 0 || r.Rows <= 0 {
		r.Cols, r.Rows = DefaultGridCols, DefaultGridRows
	}
	r.ActiveFloor = len(r.Floors)
	r.saveFloor(FloorData{Name: name, Position: len(r.Floors) + 1})
}

func (r *RootView) Render() *dom.Element {
	if r.ActiveStageSig == nil {
		r.Init(nil)
	}

	container := html.Div().Class(NameRoomMap.Root().String())

	container.Child(
		r.stages.Show(fmt.Sprint(StagePlan), func() *dom.Element { return r.stage1.Render() }),
		r.stages.Show(fmt.Sprint(StageSpaces), func() *dom.Element { return r.stage2.Render() }),
		r.stages.Show(fmt.Sprint(StageEquipment), func() *dom.Element { return r.stage3.Render() }),
		r.stages.Show(fmt.Sprint(StageOperation), func() *dom.Element { return r.stage4.Render() }),
	)

	return container
}
