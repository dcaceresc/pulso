# Marcar la lista que suena y arreglar el pixelado de la carátula al redimensionar

Feature: identificar en Library la lista de la que proviene la canción actual, y evitar que la carátula se degrade a medios bloques cuando cambia el tamaño de la terminal.
Estado: en curso. Rama: `feat/playing-context-and-cover-resize`.

## Specs

S1. En Library, la lista de la que proviene lo que está sonando se marca en el panel de listas y en el selector compacto (`librarySwitcher`), con un glifo además del color: el nombre se muestra precedido por `♪ ` y con el color de acento. La marca es distinta de la selección del cursor (`"> "`), y ambas pueden convivir en la misma fila sin pisarse.

S2. La marca se resuelve por URI de lista cuando la URI está disponible, y solo cae a comparación exacta de nombre cuando no lo está. Nunca se marca una lista por coincidencia parcial, y nunca se marcan dos listas a la vez.

S3. La marca aparece al reproducir desde Library (Enter en la tabla reproduce la lista) y también cuando la reproducción empieza desde otro dispositivo, si la lista de Library coincide con el contexto que reporta Soloist. Si lo que suena no es una lista de Library, no se marca ninguna fila.

S4. El estado del reproductor conserva la URI del contexto separada del texto que se muestra: `PlaylistContext` sigue siendo el texto de la cola y la carátula como hoy, y la URI queda disponible para comparar. Un evento que no trae contexto limpia la marca.

S5. Al redimensionar la terminal con Sixel activo, la carátula se vuelve a escalar con calidad desde la imagen original. Un fallo de medición de celda durante el resize no degrada la carátula al raster de medios bloques: se conserva la última celda válida y Sixel sigue activo.

S6. Redimensionar varias veces seguidas mantiene la relación de aspecto y no deja la carátula estirada ni recortada.

S7. Sin regresiones: en terminales sin Sixel el respaldo de medios bloques se comporta como hoy, y la carátula tampoco queda estirada al redimensionar.

## Tasks

- T1 — Conservar la celda válida en el resize de la carátula y no degradar a medios bloques; re-medir como en el arranque cuando corresponda. Specs: S5, S6, S7.
- T2 — Guardar la URI del contexto de reproducción en el estado del reproductor, sin cambiar el texto que ya se muestra. Specs: S4.
- T3 — Marcar la lista que suena en el panel de listas y en el selector compacto. Specs: S1, S2, S3.
- T4 — Documentación del marcador en las instrucciones ES/EN. Specs: S1.
- T5 — Verificación: build, vet, pruebas de `internal/ui` y `internal/soloist`, y prueba manual del resize con Sixel si el terminal lo soporta.

## Log

L1 (pedido del usuario, literal): "perfecto pr mergeada hay que hacer unos cambios de mejora de calida de vida, si estoy escuando una cancion de una lista en library debe estar marcada la lista para saber donde estoy escuando, ademas encontre un bug si cambio de tamaño la terminal las imagenes de la caratula se pixelea altiro tengo que salir y entrar para que funcione"

L2 (mapa previo, evidencia):
- Listas: `internal/ui/library.go:75-101` (`libraryState`), filas en `internal/ui/player.go:2919-2936` (`libraryRows`), selector compacto `:2887-2896` (`librarySwitcher`). Hoy sólo existe la marca de selección `"> "`.
- Origen de reproducción: `activateSelection` (`player.go:984-1027`), caso tabla → `m.playURI(m.library.playlist.URI)` (`:1017`).
- Contexto: `soloist.State.PlaylistContext` (`internal/soloist/transport.go:57-58`) calculado por `playlistLabel()` (`:193-210`), que prefiere el nombre y descarta la URI; se asigna en `:605` y `:619`.
- Carátula: único protocolo Sixel (`internal/ui/cover_sixel.go:26-43`); escalado desde el original con clave que incluye tamaño (`cover.go:115-118`, `:247-270`); resize en `cover_sixel.go:160-177`; medición de celda por ioctl `cover_cell_linux.go:10-17` y vacío en otros sistemas (`cover_cell_other.go:6`).

L3 (causa raíz del bug, hipótesis con evidencia): `coverGraphics.resize` (`cover_sixel.go:160-177`) asigna `s.cell = coverCell{}` cuando `coverWindowCell` devuelve una medición inválida. Con la celda vacía, `sixel.active()` es falso (`:155`), la carátula cae a `covers.rows(...)` (`cover.go:227-240`), que pinta un raster de medios bloques precalculado a 12×12 o 7×8 píxeles estirado a la ranura: eso es el pixelado que se ve. Al entrar de cero, `newCoverSixel()` mide con `sixel.CellSize` (`:149-157`) y Sixel queda activo. La celda en píxeles depende de la fuente, no del tamaño de la ventana, así que descartarla en el resize no tiene sentido.

L4 (verificación de capturas): el marcador cambia las capturas documentadas, así que se regeneraron 7 líneas en `docs/UI-PLAN.md` y `odd/tasks/tui-reformulation.md` (fila de la lista y selector compacto). La captura de carátula de E6 no lleva el marcador porque su fixture no declara contexto de lista, y se dejó como estaba.
