package roomlayout

import (
	"webtyp.com/input"
	"webtyp.com/model"
)

// Constantes de estado del tablero.
const (
	BoardStatusFree   = "free"
	BoardStatusBusy   = "busy"
	BoardStatusClosed = "closed"
)

// Duración mínima de slot público.
const MinPublicSlotMinutes = 15

// Constantes para días de la semana.
const (
	WeekdaySunday    = "0"
	WeekdayMonday    = "1"
	WeekdayTuesday   = "2"
	WeekdayWednesday = "3"
	WeekdayThursday  = "4"
	WeekdayFriday    = "5"
	WeekdaySaturday  = "6"
)

// Topics de eventos.
const (
	TopicFloorSaved               = "room_layout.floor.saved"
	TopicFloorDeleted             = "room_layout.floor.deleted"
	TopicRoomSaved                = "room_layout.room.saved"
	TopicRoomDeactivated          = "room_layout.room.deactivated"
	TopicRoomDeleted              = "room_layout.room.deleted"
	TopicShiftSaved               = "room_layout.shift.saved"
	TopicShiftDeleted             = "room_layout.shift.deleted"
	TopicShiftOccurrenceCancelled = "room_layout.shift.occurrence_cancelled"
	TopicShiftOccurrenceMoved     = "room_layout.shift.occurrence_moved"
)

// Errores de dominio: cada uno lleva su tipo (model.NotFound, model.Conflict o
// model.Invalid), y crud responde con el estado que corresponde.
//
// Ejemplo: if model.KindOf(err) == model.ErrorConflict { ... }
const (
	ErrNotFound           model.NotFound = "not found"
	ErrTenantRequired     model.Invalid  = "tenant id is required"
	ErrNameAlreadyExists  model.Conflict = "another active space already has that name"
	ErrRoomInUse          model.Conflict = "the space has shifts or equipment: deactivate it instead"
	ErrFloorInUse         model.Conflict = "floor still has rooms"
	ErrInvalidRange       model.Invalid  = "start must be before end, both within 00:00 and 24:00"
	ErrInvalidDate        model.Invalid  = "invalid date, expected YYYY-MM-DD"
	ErrInvalidWeekday     model.Invalid  = "day_of_week must be 0..6"
	ErrUnknownCategory    model.Invalid  = "unknown category"
	ErrUnknownOccupant    model.Invalid  = "unknown occupant"
	ErrOccupantRequired   model.Invalid  = "an occupant is required (id or label)"
	ErrCategoryNotAllowed model.Invalid  = "room is not enabled for this category"
	ErrCategoryInUse      model.Conflict = "category still has active shifts in this space"
	ErrRoomOverlap        model.Conflict = "room already has a shift in that time range"
	ErrOccupantOverlap    model.Conflict = "occupant has a conflicting shift at the requested time"
	ErrOutsideBounds      model.Invalid  = "shift is outside the establishment's opening hours for that date"
	ErrInvalidArea        model.Invalid  = "invalid cells, expected column,row,width,height separated by ;"
	ErrNotWeekly          model.Invalid  = "only a weekly shift can have one occurrence cancelled"
	ErrBlankName          model.Invalid  = "the name cannot be blank"
	ErrFieldNotEditable   model.Invalid  = "this field cannot be changed"
	ErrNotOwnShift        model.Invalid  = "you can only manage your own shifts"
)

var FloorModel = model.Definition{
	Name:  "room_floor",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "cols", Type: model.Int()},
		{Name: "rows", Type: model.Int()},
		{Name: "grid_locked", Type: model.Bool()},
		{Name: "habitable_cells", Type: model.Text()},
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "name", Type: input.Text(), Label: "Name", Item: model.ItemLabel, NotNull: true, Permitted: model.Permitted{Minimum: 1, Maximum: 60}},
		{Name: "position", Type: input.Number(), Label: "Position", OmitEmpty: true},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

var RoomModel = model.Definition{
	Name:  "room_space",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.AddMyBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "room_type", Type: model.Text()}, // tipo de espacio que define la app (p. ej. "box", "shared", "store", "leased")
		{Name: "cells", Type: model.Text()},
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "floor_id", Type: input.Select(), Label: "Floor", Ref: &FloorModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}}},
		// El nombre identifica el espacio ante las personas: único entre los activos del tenant (sin código aparte, D19).
		{Name: "name", Type: input.Text(), Label: "Name", Item: model.ItemLabel, NotNull: true, Permitted: model.Permitted{Minimum: 1, Maximum: 120}},
		{Name: "notes", Type: input.Textarea(), Label: "Notes", OmitEmpty: true},
		{Name: "is_active", Type: input.Checkbox(), Label: "Active"},
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

var RoomArtifactModel = model.Definition{
	Name:  "room_artifact",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.HaveNoBusinessRule,
		Read:   model.AddMyBusinessRule,
		Update: model.HaveNoBusinessRule,
		Delete: model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "room_id", Type: model.Text(), NotNull: true},
		{Name: "kind", Type: model.Text(), NotNull: true, Item: model.ItemLabel},
		{Name: "cell", Type: model.Text(), NotNull: true},
		{Name: "status", Type: model.Text(), NotNull: true},
		{Name: "reason", Type: model.Text()},
		{Name: "next_maintenance", Type: model.Text()},
		{Name: "items", Type: model.Text()},
		// Id blando del equipo de red (device_manager) que es este artefacto: un PC o una impresora; vacío si no
		// tiene red (un gastroscopio). Con él, quien tiene turno en este espacio puede entrar desde ese PC.
		// Este módulo no importa device_manager: la app le entrega los equipos por una interfaz.
		{Name: "device_id", Type: model.Text(), OmitEmpty: true},
		// Arrendado: el equipo es de un tercero que presta un servicio en el espacio (D18); se dibuja distinto, y si
		// tiene red se enlaza igual a su equipo para habilitar la entrada.
		{Name: "leased", Type: model.Bool(), OmitEmpty: true},
	},
}

var RoomCategoryModel = model.Definition{
	Name:  "room_category",
	Allow: model.Create | model.Read | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "room_id", Type: model.Text(), Ref: &RoomModel, DB: &model.FieldDB{PK: true, RefColumn: "id"}, NotNull: true},
		{Name: "category_id", Type: model.Text(), DB: &model.FieldDB{PK: true}, NotNull: true},
	},
}

var RoomShiftModel = model.Definition{
	Name:  "room_shift",
	Allow: model.Create | model.Read | model.Update | model.Delete,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.AddMyBusinessRule,
		Update: model.AddMyBusinessRule,
		Delete: model.AddMyBusinessRule,
	},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), DB: &model.FieldDB{PK: true}, OmitEmpty: true, ServerOnly: true},
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "room_id", Type: model.Text(), Ref: &RoomModel, DB: &model.FieldDB{RefColumn: "id"}, NotNull: true},
		{Name: "category_id", Type: model.Text(), OmitEmpty: true}, // obligatorio solo en espacios clínicos (D31)
		{Name: "occupant_id", Type: model.Text(), OmitEmpty: true},
		{Name: "occupant_label", Type: model.Text(), OmitEmpty: true, Item: model.ItemLabel}, // lo completa la regla con el nombre del ocupante; sin ocupante lo envía quien llama
		{Name: "day_of_week", Type: model.Int(), OmitEmpty: true},     // turno semanal: 0 = domingo … 6 = sábado; en uno con fecha lo calcula la regla
		{Name: "specific_date", Type: model.UnixTime(), OmitEmpty: true},
		{Name: "start_min", Type: model.Int(), OmitEmpty: true}, // minutos desde la medianoche; la regla exige 0 ≤ inicio < fin ≤ 1440
		{Name: "end_min", Type: model.Int(), NotNull: true},
		{Name: "is_active", Type: model.Bool(), OmitEmpty: true, ServerOnly: true}, // la regla lo deja en true
		{Name: "updated_at", Type: model.NanoTime(), OmitEmpty: true, ServerOnly: true},
	},
}

var RoomShiftCancellationModel = model.Definition{
	Name:  "room_shift_cancellation",
	Allow: model.Create | model.Read,
	Rules: model.Rules{
		Create: model.AddMyBusinessRule,
		Read:   model.HaveNoBusinessRule,
	},
	Fields: model.Fields{
		{Name: "tenant_id", Type: model.Text(), NotNull: true, ServerOnly: true},
		{Name: "shift_id", Type: model.Text(), Ref: &RoomShiftModel, DB: &model.FieldDB{PK: true, RefColumn: "id"}, NotNull: true},
		{Name: "specific_date", Type: model.UnixTime(), DB: &model.FieldDB{PK: true}, NotNull: true},
		{Name: "moved_to_room_id", Type: model.Text(), Label: "Target room", OmitEmpty: true, Ref: &RoomModel, DB: &model.FieldDB{RefColumn: "id"}}, // si la ocurrencia se movió: la sala destino
	},
}

var RoomShiftFormModel = model.Definition{
	Name: "room_shift_form",
	Fields: model.Fields{
		{Name: "id", Type: input.Text(), OmitEmpty: true},
		{Name: "room_id", Type: input.Select(), NotNull: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}}},
		{Name: "category_id", Type: input.Select(), OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}}},
		{Name: "occupant_id", Type: input.Select(), OmitEmpty: true, Permitted: model.Permitted{Letters: true, Numbers: true, Extra: []rune{'-', '_'}}},
		{Name: "occupant_label", Type: input.Text(), OmitEmpty: true, Permitted: model.Permitted{Maximum: 120}},
		{Name: "day_of_week", Type: input.Select(), OmitEmpty: true},
		{Name: "date", Type: input.Date(), OmitEmpty: true},
		{Name: "start", Type: input.Hour(), NotNull: true},
		{Name: "end", Type: input.Hour(), NotNull: true},
	},
}

// CategoryOptionModel es una opción de categoría de atención (lo que el lector de categorías de la app responde).
var CategoryOptionModel = model.Definition{
	Name: "category_option", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "label", Type: model.Text(), OmitEmpty: true},
	},
}

// OccupantOptionModel es una opción de ocupante (profesional o persona) que puede tener un turno.
var OccupantOptionModel = model.Definition{
	Name: "occupant_option", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "label", Type: model.Text(), OmitEmpty: true},
		{Name: "area", Type: model.Text(), OmitEmpty: true}, // Deps.Areas: la especialidad, para filtrar por área
	},
}

// DeviceOptionModel son los equipos de red para elegir al tocar un PC en el mapa (Deps.Devices).
var DeviceOptionModel = model.Definition{
	Name: "device_option", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "id", Type: model.Text(), OmitEmpty: true},
		{Name: "label", Type: model.Text(), OmitEmpty: true},
	},
}

// DayBlockOptionModel son los bloques mañana/tarde de cada día de la semana según el horario de la clínica (D9).
var DayBlockOptionModel = model.Definition{
	Name: "day_block_option", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "day_of_week", Type: model.Int(), OmitEmpty: true},
		{Name: "morning_start", Type: model.Int(), OmitEmpty: true},
		{Name: "morning_end", Type: model.Int(), OmitEmpty: true},
		{Name: "afternoon_start", Type: model.Int(), OmitEmpty: true},
		{Name: "afternoon_end", Type: model.Int(), OmitEmpty: true},
		{Name: "is_open", Type: model.Bool(), OmitEmpty: true},
	},
}

// DayShiftModel es un turno de un día. Filtro: room_id (opcional) y date ("AAAA-MM-DD", opcional: hoy).
var DayShiftModel = model.Definition{
	Name: "day_shift", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.Text(), OmitEmpty: true}, // filtro
		{Name: "shift_id", Type: model.Text(), OmitEmpty: true},
		{Name: "room_id", Type: model.Text(), OmitEmpty: true}, // filtro y dato
		{Name: "room_name", Type: model.Text(), OmitEmpty: true},
		{Name: "category_id", Type: model.Text(), OmitEmpty: true},
		{Name: "category_label", Type: model.Text(), OmitEmpty: true},
		{Name: "occupant_id", Type: model.Text(), OmitEmpty: true},
		{Name: "occupant_label", Type: model.Text(), OmitEmpty: true},
		{Name: "start", Type: model.Text(), OmitEmpty: true},
		{Name: "end", Type: model.Text(), OmitEmpty: true},
		{Name: "is_weekly", Type: model.Bool(), OmitEmpty: true},
	},
}

// BoardRoomModel es una fila del tablero de salas. Filtro: category_id y artifact_kind (opcionales: espacios con un
// tipo de artefacto, por ejemplo un gastroscopio).
var BoardRoomModel = model.Definition{
	Name: "board_room", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "category_id", Type: model.Text(), OmitEmpty: true},   // filtro
		{Name: "artifact_kind", Type: model.Text(), OmitEmpty: true}, // filtro
		{Name: "room_id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: model.Text(), OmitEmpty: true},
		{Name: "floor_name", Type: model.Text(), OmitEmpty: true},
		{Name: "floor_position", Type: model.Int(), OmitEmpty: true},
		{Name: "category_labels", Type: model.Text(), OmitEmpty: true},
		{Name: "equipment_labels", Type: model.Text(), OmitEmpty: true},
		{Name: "status", Type: model.Text(), OmitEmpty: true},
		{Name: "current_occupant_label", Type: model.Text(), Label: "Current occupant", OmitEmpty: true},
		{Name: "current_until", Type: model.Text(), OmitEmpty: true},
		{Name: "next_start", Type: model.Text(), OmitEmpty: true},
		{Name: "next_occupant_label", Type: model.Text(), Label: "Next occupant", OmitEmpty: true},
		{Name: "today", Type: model.Text(), OmitEmpty: true},
	},
}

// FreeRoomModel es una sala libre. Filtro: date, start y end ("AAAA-MM-DD", "HH:MM", "HH:MM": los tres requeridos por la regla) y category_id (opcional).
var FreeRoomModel = model.Definition{
	Name: "free_room", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.Text(), OmitEmpty: true},        // filtro
		{Name: "start", Type: model.Text(), OmitEmpty: true},       // filtro
		{Name: "end", Type: model.Text(), OmitEmpty: true},         // filtro
		{Name: "category_id", Type: model.Text(), OmitEmpty: true}, // filtro
		{Name: "room_id", Type: model.Text(), OmitEmpty: true},
		{Name: "name", Type: model.Text(), OmitEmpty: true},
		{Name: "floor_name", Type: model.Text(), OmitEmpty: true},
		{Name: "equipment_labels", Type: model.Text(), OmitEmpty: true},
	},
}

// PublicSlotModel es un hueco libre que el público puede ver (la app lo declara público). Filtro: date (requerida por la regla) y category_id (opcional).
var PublicSlotModel = model.Definition{
	Name: "public_slot", Wire: true, Allow: model.Read, Rules: model.Rules{Read: model.AddMyBusinessRule},
	Fields: model.Fields{
		{Name: "date", Type: model.Text(), OmitEmpty: true},        // filtro
		{Name: "category_id", Type: model.Text(), OmitEmpty: true}, // filtro
		{Name: "room_name", Type: model.Text(), OmitEmpty: true},
		{Name: "floor_name", Type: model.Text(), OmitEmpty: true},
		{Name: "start", Type: model.Text(), OmitEmpty: true},
		{Name: "end", Type: model.Text(), OmitEmpty: true},
	},
}

// Definition declara el módulo room_layout en el marco crud-by-declaration.
var Definition = model.ModuleDefinition{
	Name: "room_layout",
	Entities: []model.Definition{
		FloorModel, RoomModel, RoomArtifactModel, RoomCategoryModel,
		RoomShiftModel, RoomShiftCancellationModel,
		CategoryOptionModel, OccupantOptionModel, DeviceOptionModel, DayBlockOptionModel, DayShiftModel, BoardRoomModel, FreeRoomModel, PublicSlotModel,
	},
}
