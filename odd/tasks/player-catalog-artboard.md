# Catalog player artboard fidelity
Branch `fix/fidelidad-navegador-y-tarea` · base `a00c267` · Stage 3 only. No push or pull request.
Reference: `design/setup-flow-proposals/02-guided-split.html` (`connectedCover`, `catalogWide`, `catalogNarrow`).

## Specs
- S1 — “Conservar las tres columnas en panorámico y reemplazar el recuadro alto de reproducción por la franja compacta de la maqueta.” Keep library/tracks/queue and render an unboxed playback strip below the body, with actual cover, metadata, state, progress and controls. Use four artwork rows rather than the prototype’s three to retain the existing 7×4 cover and Sixel geometry. Preserve the established header/theme and do not add inert demo library categories.
- S2 — “En estrecho, mostrar **Biblioteca → Buscar → Pistas**, con la cola resumida debajo de la reproducción.” Keep real active playlist, focused search cursor, queue contents, and localized labels. Leave the no-catalog and classic fallback renderers unchanged, including their artwork anchors.
- S3 — “La pista que suena se distingue de la que tiene el foco, y la franja de reproducción no desplaza la biblioteca ni la cola.” Preserve keyboard, selected/playing markers in monochrome, visible live queue summaries, status notices, actual playback and safe destructive confirmation (never clipped/armed without usable prompt). Do not replace live data or keys with examples. Verify wide/narrow and boundaries at 60×22 and 107→108 columns, short and tall terminals.
- S4 — “capturas lado a lado de la maqueta y Pulso en **108×23 y 64×22**.” Standard for artboard comparison, Light/Dark against setup. Keep native regression tests and document intentional differences.

## Tasks
- T1 [done] S1–S3 | Implement catalog-only composition and focused regressions | bounded writer | Stage 3 work-unit commit.
- T2 [blocked] S1–S4 | Verify independent layout and behavior, compare native captures against the artboard | parent checks passed; independent verifier timed out without a verdict | same work-unit commit.

## Log
- L1 — “continua con la etapa 3”.
- L2 — Catalog baseline has existing three columns and playing/focus styles, but draws a seven-row box, orders search ahead of the library in narrow mode, and uses the shared cover anchor. Stage 2 local behavior and Stage 1 review disposition do not belong to this candidate.
- L3 — Implemented a rule-separated, four-row catalog strip and narrow Library → Search → Tracks order, with the current queue below the strip. The four rows retain the real 7×4 cover. Actual queue, state, control legend and removal fit/cancel semantics stay in place. No demo categories or Esc-to-quit copy. As progress shares the fourth artwork row, a Sixel progress tick must refresh that artwork band to preserve it; checked with fixtures, not on a physical terminal.
- L4 — Parent inspected captured native frames side by side with the HTML at 108×23 and 64×22 in Standard and compared Light/Dark against setup. Thirty sampled local/setup frames and 30 classic player frames are byte-identical to their prior native frames. `go test ./... -count=1`, `go vet ./...`, `go build ./...`, gofmt and `git diff --check` passed. Independent verifier `mxb2xipz-k-3cwu` timed out after its tool stalled and gave no verdict; no retry or substitute verdict. No real Spotify or physical Sixel run.
- L5 — Risk: item 3 (artwork anchoring, row budget for destructive confirmations and shared player behavior). The linked tests and captures cross the preferred ~400 authored-line unit; this candidate contains Stage 3 only, not the earlier stages.
