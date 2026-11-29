# room_layout
<img src="docs/img/badges.svg">

Módulo de distribución arquitectónica y ocupación de espacios de atención (pisos, espacios, equipamiento en plano, turnos y disponibilidad) construido sobre [`crud`](https://github.com/webtyp/crud). Detalles de diseño en [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## ¿Por qué existe?

Un centro clínico u operativo necesita una única configuración física donde definir sus pisos, espacios, equipos y quién ocupa cada lugar, y derivar de ahí la agenda y el acceso desde los PC del recinto.

- **Sin esto**: Cada aplicación duplica persistencia de salas, validaciones de solape, cálculo de disponibilidad y listas separadas de equipos por profesional.
- **Con esto**: Pisos, espacios, artefactos (`room_artifact`), turnos semanales/fechados y disponibilidad se gestionan con contratos declarativos, detección de solapes, aislamiento multi-inquilino y resolución de PC habilitado (`UsesDevice`).

## Antes de comenzar

- Go 1.26+ y `GOPRIVATE=webtyp.com/*,github.com/veltylabs/*`.
- Un `*orm.DB` con las tablas creadas por [migrate/migrate.go](migrate/migrate.go).
- `roomlayout.Deps` ([module.go](module.go)): `IDs`, `TenantID`, `Zone` (`time.Zone`), `Categories`, `Occupants`; opcionales: `Hours`, `Devices`, `Areas`, `OccupantByUser`, `Publisher` y `Clock` (contratos en [interfaces.go](interfaces.go)).

## Guía paso a paso

### Paso 1: Inicialización y uso en Go
Crea el módulo sobre un almacén en memoria, guarda un piso y un espacio activo, y lista los espacios del tenant:

```go
package main

import (
	roomlayout "github.com/veltylabs/room_layout"
	"webtyp.com/fmt"
	"webtyp.com/orm"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
)

type mockCategories struct{}

func (mockCategories) CategoryOptions(_ string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{{Key: "cat1", Value: "Medicina General"}}, nil
}

type mockOccupants struct{}

func (mockOccupants) OccupantOptions(_ string) ([]fmt.KeyValue, error) {
	return []fmt.KeyValue{{Key: "doc1", Value: "Dr. Soto"}}, nil
}

func main() {
	db := orm.New(mem.New())
	ids, _ := unixid.NewUnixID()
	zone, _ := time.LoadZone("America/Santiago")
	mod, err := roomlayout.New(db, roomlayout.Deps{
		IDs: ids, TenantID: "tenant-1", Zone: zone,
		Categories: mockCategories{}, Occupants: mockOccupants{},
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	f, _ := mod.SaveFloor(roomlayout.Floor{TenantId: "tenant-1", Name: "Piso 1", Cols: 10, Rows: 10})
	r, _ := mod.SaveRoom(roomlayout.Room{
		TenantId: "tenant-1", FloorId: f.Id, RoomType: "box", Name: "Box 1", IsActive: true,
	})
	rooms, _ := mod.ListRooms("tenant-1", true)
	fmt.Println("Salas activas:", len(rooms), r.Name)
}
```

Resultado esperado: `Salas activas: 1 Box 1`.

### Paso 2: Integración de pantalla en el navegador
Registra `ui.Screens(d, ui.Steps{NewOccupant: …})` en la composición de tu app para montar la pantalla «Ocupación» (que abre en operación e incluye «Configurar mapa»). Ver ejemplo completo en [seed/demo.go](seed/demo.go).

### Paso 3: Demo interactiva
Desde la raíz del módulo:

```bash
webtyp
```

Resultado esperado: abre la demo sobre `storage/mem` con los pisos y espacios sembrados.

## Mapa de documentación

| Orden | Documento | Qué pregunta responde y cuándo leerlo |
|---|---|---|
| 1 | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | ¿Cómo se organizan las piezas, reglas de dominio, pantallas y contratos de seguridad? |
| 2 | [docs/TESTS.md](docs/TESTS.md) | ¿Qué comportamiento protege cada prueba e historia de usuario? |
| 3 | [docs/diagrams/database.md](docs/diagrams/database.md) | ¿Qué tablas y columnas persiste el módulo? |
| 4 | [docs/diagrams/SHIFT_RULES.md](docs/diagrams/SHIFT_RULES.md) | ¿Cómo se validan horarios, apertura, categorías y solapamientos de turnos? |
| 5 | [docs/diagrams/ROOM_CATEGORY.md](docs/diagrams/ROOM_CATEGORY.md) | ¿Cómo se valida el vínculo entre espacio y categoría? |

### Entidades y proyecciones `crud`

| Recurso | Acciones | Tipo |
|---|---|---|
| `room_floor`, `room_space`, `room_artifact`, `room_shift` | `Create`, `Read`, `Update`, `Delete` | Tabla persistida |
| `room_category` | `Create`, `Read`, `Delete` | Tabla (clave compuesta) |
| `room_shift_cancellation` | `Create`, `Read` | Tabla persistida |
| `category_option`, `occupant_option`, `device_option`, `day_block_option`, `day_shift`, `board_room`, `free_room` | `Read` | Proyección |
| `public_slot` | `Read` (público) | Proyección sin sesión |
