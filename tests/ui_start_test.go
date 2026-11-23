package tests

import (
	"testing"

	"github.com/veltylabs/room_layout/ui"
)

// El mapa abre en «Operación»: es el uso de todos los días (asignar profesionales a sus boxes); dibujar la planta es la
// excepción y se entra desde «Configurar mapa». Antes abría en el paso 1 de 4 (pedido del dueño, 2026-11-21).
func TestMap_OpensInOperation(t *testing.T) {
	if got := ui.NewMap(nil).ActiveStage; got != ui.StageOperation {
		t.Fatalf("the map opens on stage %d, want StageOperation (%d)", got, ui.StageOperation)
	}
}
