# Pulir los íconos y los destacados de la barra del reproductor

Feature: unificar el ícono de pausa con el resto, destacar aleatorio y repetir cuando están activos, y destacar el volumen solo mientras se cambia.
Estado: en curso. Rama: `feat/playing-context-and-cover-resize` (misma rama, commit propio).

## Specs

S1. Los íconos de la barra de estado del reproductor (junto a "Reproduciendo"/"En pausa" y los separadores de aleatorio, repetir y volumen) usan la misma familia visual: misma altura, una celda de ancho cada uno, sin presentación de emoji a color. El ícono de pausa deja de verse distinto del de reproducción.

S2. Aleatorio se destaca cuando está activado y se ve normal cuando está en off. El destacado es más brillante que el texto normal (blanco/negrita sobre el mismo fondo): hoy el estado activado se ve igual que el inactivo.

S3. Repetir se destaca cuando está en cualquier modo distinto de off (lista o pista, del modo que ya exista) y se ve normal cuando está en off.

S4. Volumen se destaca solo cuando el usuario lo cambia, y por unos pocos segundos: con cada cambio el plazo se reinicia, y al vencer vuelve al estilo normal sin que quede destacado para siempre ni parpadeando.

S5. El ancho de la barra no cambia por estos estilos: mismo número de celdas, mismo `lipgloss.Width` de la línea del título y del resto del layout, en los tres temas (estándar, oscuro, claro) y en los dos idiomas.

S6. Los estados activos se distinguen por color y además por un atributo tipográfico, para que se entiendan en un terminal sin color. El texto visible (palabras) no cambia, así que las capturas documentadas de `docs/UI-PLAN.md` y `odd/tasks/tui-reformulation.md` solo cambian si cambia un glifo; si cambia, se regeneran.

S7. Sin cambios en la lógica de teclas ni en los comandos: apretar la tecla de aleatorio, repetir o volumen hace exactamente lo mismo que hoy.

## Tasks

- T1 — Unificar el ícono de pausa con la familia de íconos de la barra. Specs: S1, S6.
- T2 — Destacar aleatorio cuando está activado y repetir cuando no está en off. Specs: S2, S3, S5, S6.
- T3 — Destacar el volumen solo mientras se cambia, con vencimiento a los pocos segundos. Specs: S4, S5.
- T4 — Verificación: build, vet, pruebas de `internal/ui`, y regenerar capturas si un glifo cambia. Specs: todas.

## Log

L1 (pedido del usuario, literal): "algunos cambios pequeños me saca un poco el tema del icono de pause es muy diferente comparado los los otros iconos, tambien cuando esta la reproduccion aleatorio no aparece como con color blanco destacada lo mismo pasa con el repetir cuando no este en off deberia estar destaca y el volumen deberia estar destaca solo cuando se cambia y por unos pocos segundos"

L2 (implementación y decisiones):
- Glifo de pausa: `❚❚` (dos U+275A) en lugar de `⏸`, que llega con presentación de emoji en varios terminales y descuadra la barra. El bloque macizo combina con `⇄`, `↻` y `▶`.
- El aleatorio y la repetición usan el estado optimista que ya existía (`shuffleWanted()`, `repeatWanted()`), así el destacado no espera confirmación del daemon.
- El volumen se destaca con un instante (`volumeShownAt`) comparado contra el reloj del modelo (`m.clock()`), que las pruebas ya sustituyen: sin esperas reales. Vence a los 3 s y cada cambio reinicia el plazo.
- `playerBoxStateStyled` pasó de función libre a método para poder leer el estado; el texto y los espacios se conservan iguales entre destacado y reposo, y una prueba compara el ancho en los tres temas y los dos idiomas.
- `TestPlayerRefinementContrast` se actualizó: el volumen dejó de ser un valor primario permanente y ahora se exige atenuado en reposo.

L3 (pedido de seguimiento, literal): "quedo perfecto lo unico que si agregaria seria que cuando el usuario cambia un ajuste aparece un mensaje de preferencias guardadaes ese mensaje despues de unos segundos deberia desaparecer"

L4 (implementación): el aviso «Preferences saved. / Preferencias guardadas.» vivía en un booleano (`m.saved`) que quedaba fijo hasta el siguiente cambio. Ahora se guarda también el instante (`savedAt`) y el aviso se muestra solo mientras no venza `playerPreferencesFlashFor` (3 s); el latido del modelo se mantiene mientras esté vigente, para que se apague solo incluso en pausa.

L5 (pedido del usuario, literal): "ahora no veo en mensaje y para el volumen no es necesario es para cuando se agregue o quita una cancion para la lista o cuando se haga aleatorio y se haga repetir"

L6 (implementación): los avisos de acción ahora usan un mecanismo único con vencimiento (`playerFlashFor` = 3 s): aleatorio («Shuffle on./off.», «Aleatorio activado./desactivado.»), repetición («Repeat: all./one./off.») y la escritura de lista («Saved to X.» / «Removed X from Y.»), que antes quedaba fijo hasta la próxima acción. Los fallos de escritura siguen permanentes: el vencimiento aplica solo a la confirmación. El latido del modelo se mantiene mientras alguno de esos avisos está vigente. El destacado del volumen queda como estaba.
