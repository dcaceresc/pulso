# Guided player across terminal sizes
Branch `fix/fidelidad-navegador-y-tarea` · base `cead04b` · Stage 1 only. No push or PR.
Reference: `design/setup-flow-proposals/02-guided-split.html`; preserve existing guided compositions, defer Stage 2 and Stage 3 redesigns.

## Specs
- S1 — “Unificar las reglas que eligen el diseño según el tamaño de la terminal. Mantener la misma paleta y el mismo fondo al pasar de Configuración a Reproductor, incluso en la vista compacta.” Guided eligibility shares the setup floor (60 cols × 22 rows). Keep the player’s stacked/split width threshold at 108 columns so the three-column table has room. Leave the constrained fallback below the floor intact.
- S2 — “En **80×24, 100×24 y 120×30**, el reproductor ya no vuelve al diseño anterior mientras Configuración mantiene el guiado. En tema claro, no reaparece el fondo del terminal.” Verify TrueColor in both catalog modes and three themes; keep 64×22 and 108×23 intact. Align cover slot, drawing and Sixel geometry; preserve usable navigation, controls and real local playback.
- S3 — “Añadir pruebas de redimensionado y de orden de secciones: que la salida coincida con `docs/UI-PLAN.md` no basta para dar el diseño por aprobado.” Stage 1 checks routing on resize and unchanged section order at the existing presets, with native captures in both catalog modes and the three themes. Later stages own composition parity against the artboard.

## Tasks
- T1 [done] S1–S3 | Implement shared eligibility and preserve player behavior | bounded writer | Stage 1 work-unit commit.
- T2 [done] S1–S3 | Verify boundary behavior, captures, regression suite and independent checks | parent + independent verifier | same work-unit commit.

## Log
- L1 — “comienza con Etapa 1”.
- L2 — Reproduced at `cead04b`: raw TrueColor `#f8fafc` in setup and absent from both player modes at 80×24, 100×24 and 120×30. Guided eligibility was incorrectly limited to two disjoint width pockets and 22–25 rows. Setup and player can share the same minimum, without forcing the same column breakpoints for different content.
- L3 — Shared floor at 60×22; player stacks below 108 columns and splits from 108. Cover requests, placement, encoding and repaint agree on the guided 7×4 slot. The old preset captures at 64×22 and 108×23 are unchanged, and independent baseline comparisons found no differences below the floor.
- L4 — Independent verification found a clipped removal prompt, missing context for an empty queue, and displaced inline session state in the local scene. Corrected confirmation wrapping and fit checks in both guided layouts, invalidated pending confirmations on guided resize, and restored real context for the empty queue. The local composition still omits device and modes; the existing `?` help now exposes live state in both languages. The earlier inline-state assertion still fails by design, but updated independent help, prompt, queue and resize checks passed, with no removal dispatched by the canceled/unfittable prompt. No live Spotify or physical Sixel display was exercised.
- L5 — Parent inspected comparative PNGs at 80×24, 100×24 and 120×30 in the three themes and both modes. `go test ./... -count=1`, `go vet ./...`, `go build ./...`, `git diff --check` and gofmt readback all passed. This establishes theme continuity, not full artboard parity. Risk: item 3 (shared rendering, Sixel geometry and existing confirmation/navigation behavior). Keep routing, behavior safeguards and the breakpoint-dependent tests/docs together; separating them would put superseded layouts or a known interaction regression into an intermediate change. This is one larger local work unit; avoid bundling it with other stages for review or publishing.
