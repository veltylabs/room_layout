package roomlayout

import (
	"webtyp.com/crud"
	"webtyp.com/fmt"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// trimmed quita los espacios de un texto y rechaza que quede vacío: es el «Trim» de los antiguos Save* como regla.
// Ejemplo: name, err := trimmed("name", "  Box 1 ")   // "Box 1"
func trimmed(field, value string) (string, error) {
	v := fmt.TrimSpace(value)
	if v == "" {
		return "", &model.FieldError{Field: field, Err: ErrBlankName}
	}
	return v, nil
}

// checkNameFree rechaza un nombre que ya usa otro espacio activo (exceptId es el propio espacio al actualizar, "" al
// crear). Compara sin mayúsculas ni espacios de más: «Dental 1» y «dental  1» son el mismo nombre (D19).
// Ejemplo: err := checkNameFree(tx, "Dental 1", "")   // ErrNameAlreadyExists si otro activo ya se llama así
func checkNameFree(tx crud.Tx, name, exceptId string) error {
	rows, err := allRows(tx, func() model.Model { return &Room{} }, storage.Eq(Room_.IsActive, true))
	if err != nil {
		return err
	}
	want := nameKey(name)
	for _, r := range rows {
		rm := r.(*Room)
		if rm.Id != exceptId && nameKey(rm.Name) == want {
			return ErrNameAlreadyExists
		}
	}
	return nil
}

// nameKey es la forma de un nombre con la que se comparan dos espacios: minúsculas y un solo espacio entre palabras.
// Ejemplo: nameKey("  Dental   1 ")   // "dental 1"
func nameKey(name string) string {
	lower := fmt.ToLower(name)
	out := make([]byte, 0, len(lower))
	space := false
	for i := 0; i < len(lower); i++ {
		c := lower[i]
		if c == ' ' || c == '\t' {
			space = len(out) > 0
			continue
		}
		if space {
			out = append(out, ' ')
			space = false
		}
		out = append(out, c)
	}
	return string(out)
}

// checkRoomUnused rechaza borrar un espacio que tiene turnos (activos o no) o equipos: ese se desactiva (D21).
// Ejemplo: err := checkRoomUnused(tx, "r1")   // ErrRoomInUse si tiene turnos o equipos
func checkRoomUnused(tx crud.Tx, roomId string) error {
	_, hasShift, err := firstRow(tx, func() model.Model { return &RoomShift{} }, storage.Eq(RoomShift_.RoomId, roomId))
	if err != nil {
		return err
	}
	_, hasArtifact, err := firstRow(tx, func() model.Model { return &RoomArtifact{} }, storage.Eq(RoomArtifact_.RoomId, roomId))
	if err != nil {
		return err
	}
	if hasShift || hasArtifact {
		return ErrRoomInUse
	}
	return nil
}

// deleteRoomCategories borra las categorías habilitadas de un espacio (antes de borrarlo).
// Ejemplo: err := deleteRoomCategories(tx, "r1")
func deleteRoomCategories(tx crud.Tx, roomId string) error {
	rows, err := allRows(tx, func() model.Model { return &RoomCategory{} }, storage.Eq(RoomCategory_.RoomId, roomId))
	if err != nil {
		return err
	}
	for _, r := range rows {
		c := r.(*RoomCategory)
		if err := tx.Delete(&RoomCategory{}, model.JoinKey(c.RoomId, c.CategoryId)); err != nil {
			return err
		}
	}
	return nil
}

// checkFloorFree rechaza borrar un piso que todavía tiene salas.
// Ejemplo: err := checkFloorFree(tx, "f1")   // ErrFloorInUse si tiene salas
func checkFloorFree(tx crud.Tx, floorId string) error {
	_, found, err := firstRow(tx, func() model.Model { return &Room{} }, storage.Eq(Room_.FloorId, floorId))
	if err != nil {
		return err
	}
	if found {
		return ErrFloorInUse
	}
	return nil
}

// checkRoomExists rechaza un vínculo con una sala que no existe.
// Ejemplo: err := checkRoomExists(tx, "r1")   // ErrNotFound si no existe
func checkRoomExists(tx crud.Tx, roomId string) error {
	var r Room
	if err := tx.ReadOne(&r, roomId); err != nil {
		return notFound(err, ErrNotFound)
	}
	return nil
}

// categoryIn dice si la categoría está entre las opciones que entrega el lector de categorías de la app.
// Ejemplo: ok := categoryIn(options, "cat1")
func categoryIn(options []fmt.KeyValue, categoryId string) bool {
	for _, opt := range options {
		if opt.Key == categoryId {
			return true
		}
	}
	return false
}

// checkCategoryNotInUse rechaza quitar a una sala una categoría que un turno activo suyo todavía usa.
// Ejemplo: err := checkCategoryNotInUse(tx, "r1", "cat1")   // ErrCategoryInUse si hay un turno activo
func checkCategoryNotInUse(tx crud.Tx, roomId, categoryId string) error {
	_, found, err := firstRow(tx, func() model.Model { return &RoomShift{} },
		storage.Eq(RoomShift_.RoomId, roomId), storage.Eq(RoomShift_.CategoryId, categoryId), storage.Eq(RoomShift_.IsActive, true))
	if err != nil {
		return err
	}
	if found {
		return ErrCategoryInUse
	}
	return nil
}
