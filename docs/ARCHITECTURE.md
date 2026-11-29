# Arquitectura del módulo `room_layout`

Módulo genérico para la distribución arquitectónica y ocupación de espacios de atención (pisos, espacios, equipamiento en plano, turnos y disponibilidad) construido sobre el framework declarativo `crud`.

---

## 1. Visión general en un minuto

`room_layout` es la configuración única del recinto: administra la infraestructura física (pisos `room_floor`, espacios `room_space` y artefactos ubicados en el plano `room_artifact`) y la asignación semanal o puntual de personas a cada espacio (`room_shift`). De esa única asignación salen la agenda de ocupación y los equipos de red habilitados para el ocupante (`UsesDevice`).

Los espacios se clasifican por tipo (`room_type`: `Clínico`, `Compartido`, `Apoyo`, `Arrendado`) y ciclo de vida (`is_active`: activo o desactivado por remodelación). Los turnos de espacios clínicos se vinculan a una especialidad (`room_category`); en espacios de `Apoyo` o `Compartido` la especialidad es opcional. Las excepciones puntuales se registran como cancelaciones de ocurrencia (`room_shift_cancellation`). Sobre este núcleo se construyen las proyecciones de tablero (`board_room`), salas libres (`free_room`), agenda diaria (`day_shift`), disponibilidad pública (`public_slot`), bloques del día (`day_block_option`) y opciones de equipos (`device_option`).

---

## 2. Piezas y estructura

| Archivo / Carpeta | Rol en el módulo |
|---|---|
| `definition.go` | Declaración central de entidades, proyecciones de lectura, permisos (`Allow`), reglas (`Rules`), topics de eventos y errores de dominio. |
| `definition_gen.go` | Código generado por `definitionc` (estructuras, códecs, helpers de consulta y registro `crud`). |
| `interfaces.go` | Contratos estrechos que la app inyecta en `Deps`: `CategoryReader`, `OccupantReader`, `HoursReader`, `DeviceReader`, `OccupantAreaReader`, `OccupantByUserReader`. |
| `module.go` | `Deps`, `Module`, `New` y publicación de eventos. |
| `checks.go` | Validaciones compartidas entre reglas `crud` y métodos Go (existencia de piso/sala, unicidad de nombre activo, sala sin uso antes de borrar, categorías válidas). |
| `floor.go`, `room.go`, `artifact.go`, `category.go` | Métodos de dominio para pisos, espacios (`SaveRoom`, `DeleteRoom`, `DeactivateRoom`), artefactos (`SaveRoomArtifact`, `UsesDevice`) y categorías. |
| `shift.go`, `shift_tx.go`, `conflict.go`, `block.go` | Turnos (`SaveShift`, `ImportShift`, traslados), validación transaccional (incluyendo habilitación automática de categoría en la misma tx), detección de solapes en lectura (`ShiftConflicts`) y bloques horarios desde `HoursReader`. |
| `own.go` | Resolución de ocupante por usuario (`OccupantByUserReader`) para autogestión (`SeesOwnRecords`). |
| `day.go`, `rows.go`, `order.go`, `store.go`, `cells.go` | Proyecciones diarias, helpers de lectura, orden determinista, `storeFor` multi-inquilino y geometría de celdas (`Rects`). |
| `rule_*.go` | Hooks declarativos de `crud` por entidad y operación. |
| `view.go` | Presentadores de lista para la interfaz (`NewFloorView`, `NewRoomView`, `NewShiftView`). |
| `ui/` | Pantalla «Ocupación» (abre en Operación; «Configurar mapa» en 3 pasos: `Planta y espacios`, `Equipamiento`, `Ocupación`), tablero CSS puro sin celdas DOM (1 listener por piso + arrastre rectangular), y asignación semanal con `webtyp/components/weekgrid`. |
| `seed/` | Semilla inicial y demo ejecutable (`seed/demo.go`). |
| `migrate/` | DDL y orden de creación de tablas. |
| `stories/` | Historias de usuario de punta a punta (`H-ROOM-01..05`). |

---

## 3. Flujos paso a paso

### 3.1 Planta y espacios (`room_floor`, `room_space`)
1. La etapa «Planta y espacios» alterna entre `Espacios` y `Planta` con un selector segmentado (abre en `Planta` automáticamente si no hay celdas útiles). Al editar la planta, la capa de espacios se atenúa con `widget.Receded` y las celdas ocupadas por espacios activos quedan protegidas contra borrado.
2. En ambos modos el arrastre dibuja una vista previa rectangular única para marcar/quitar celdas de golpe.
3. Un espacio se identifica por su `id` y se muestra por su `name` (único entre espacios activos del tenant, sin código aparte).
4. **Borrar vs. desactivar:** `DeleteRoom` elimina el espacio si no tiene turnos ni artefactos. Si está en uso responde `ErrRoomInUse` y la interfaz ofrece `DeactivateRoom` (remodelación), que conserva su historia y su `room_type` original y lo mueve al panel «Espacios desactivados» para reactivarlo luego.

### 3.2 Artefactos y PC habilitado (`room_artifact`, `UsesDevice`)
1. Todo lo ubicado en un espacio (PC, impresora, camilla, agenda, etc.) se modela en `RoomArtifact` con `kind`, `cell`, `status`, `leased` (propio vs. arrendado) y `device_id` (id blando hacia `device_manager` para equipos con red). No tiene código propio: se muestra por tipo y espacio («PC · Dental 1»).
2. Cuando otro módulo (`staff_manager`) consulta si un profesional puede entrar desde un PC, la app delega a `UsesDevice(tenantID, occupantID, deviceID)`: busca el turno activo del ocupante y verifica si el box tiene un artefacto con ese `device_id`.

### 3.3 Guardar e importar turnos (`room_shift`, `weekgrid`)
1. En pantalla («Ocupación»), asignar o mover un turno se hace arrastrando en la grilla semanal `weekgrid` del detalle de sala.
2. `SaveShift` valida rango `[StartMin, EndMin)`, apertura del recinto (`HoursReader` si es fechado) y ausencia de solape en sala y ocupante (`ErrRoomOverlap`, `ErrOccupantOverlap`). En espacios clínicos exige `CategoryId` y habilita la categoría en la sala dentro de la misma transacción si aún no lo estaba; en `Apoyo`/`Compartido` `CategoryId` es opcional.
3. `ImportShift` omite la comprobación de solape para migrar datos históricos sin perder turnos; las alertas (`ShiftConflicts`) calculan y resaltan los solapes en rojo al leer para resolverlos manualmente en el tablero.
4. Ver flujo completo en [docs/diagrams/SHIFT_RULES.md](diagrams/SHIFT_RULES.md) y vínculo de categorías en [docs/diagrams/ROOM_CATEGORY.md](diagrams/ROOM_CATEGORY.md).

### 3.4 Operación y visibilidad en el plano
1. La pantalla «Ocupación» abre directamente en Operación mostrando todos los pisos ajustados al ancho (dos lado a lado en escritorio, uno en teléfono) con barra superior limpia (`Ocupación: N% · M bloques libres`, filtro `selectsearch` de profesionales por nombre y área, y `⚙ Configurar mapa`), columna derecha dedicada a `Alertas` (con detalle de sala arriba al seleccionar y ayuda bajo demanda `(i)`).
2. La semana mini y el `% de ocupación` se muestran solo en espacios con agenda clínica (`Clínico`, y `Arrendado` con artefacto `Agenda`).

---

## 4. Contratos y límites de seguridad

1. **Aislamiento multi-inquilino estricto**: Toda operación pasa por `storeFor(tenantID)`; un tenant vacío se rechaza con `ErrTenantRequired`.
2. **Autogestión por rol (`SeesOwnRecords`)**: Con permiso de registros propios (`practitioner`), las consultas de salas y turnos filtran por el `occupantID` resuelto vía `OccupantByUserReader`; crear, mover o borrar turnos de otro ocupante responde `ErrNotOwnShift`.
3. **Sin acoplamiento entre módulos**: `room_layout` nunca importa `staff_manager`, `device_manager`, `service_catalog` ni `business_calendar`; la app inyecta los lectores de `interfaces.go` y guarda referencias por id blando.
4. **Paridad de validaciones (`checks.go`)**: Los métodos Go y las reglas `crud` ejecutan las mismas validaciones puras.
5. **Atomicidad en traslados y habilitaciones**: Mover ocurrencias y habilitar automáticamente una categoría al guardar un turno ocurren dentro de una única transacción (`store.Atomic`).
