# Player scene fidelity and theme consistency

Branch `fix/fidelidad-navegador-y-tarea` · base `f679c11` · reference `design/setup-flow-proposals/02-guided-split.html` (`playerPanel` 579, `playerWide` 612, `playerNarrow` 628, `catalogWide` 666).
Delivery: local work-unit commits; no push, no pull request. Checks: isolated native View/Update fixtures, `go test ./... -count=1`, `go vet ./...`, build, and native captures at 108×23 and 64×22 in the three themes.

## Specs
- S1 — “el reproductor no sigue el mismo diseño de la maqueta”. Follow the artboard player scenes as the visual spec: header context, cover slot, status, columns and queue organization, playing-versus-focused distinction, legend. Map it onto the existing renderers; do not copy the artboard HTML and do not invent data.
- S2 — “ademas el reproductor tiene los temas diferentes, el claro se ve difernete en la configuracion y en el reproductor igual los otros temas”. Decision: one palette source per theme, shared by the guided setup and the guided player. `guidedPlayerStyles` must consume the same per-theme guided palette the setup already uses instead of falling back to `config.Palette()` for `dark` and `light`; surface, body, muted, dim, rule, accent, banner, selection, success, warning and failure must agree between the two surfaces in `standard`, `dark` and `light`.
- S3 — “el reproductor sin catalogo se ve igual que con catalogo”. Decision: the no-catalog scene follows the artboard exactly — centered 96-column panel with its own context, `●` status with “sin catálogo · reproducción local” (local playback) on the right, and no device, shuffle or repeat segment. It must be visually distinct from the catalog scene, not the same frame with another heading.
- S4 — Preserve real behavior: live playback, cover and initials fallback, focus, search, queue, controls and bindings, masked key, authorization fencing, optional playback without the Web API, and every established shortcut. No new dependency and no fabricated sample data, percentages or device names.
- S5 — Scope of this document is S2 and S3. The remaining artboard gaps of S1 that are not part of S2 or S3 stay recorded as later work and are not implemented here.

## Tasks
- T1 [pending] S2 | Single per-theme guided palette shared by setup and player | bounded worker | commit pending.
- T2 [pending] S3 | No-catalog scene as its own artboard composition | bounded worker | commit pending.
- T3 [pending] S1,S4 | Native captures and regression proof in the three themes and both presets | parent | commit pending.

## Log
- L1 — “el reproductor no sigue el mismo diseño de la maqueta ademas el reproductor tiene los temas diferentes, el claro se ve difernete en la configuracion y en el reproductor igual los otros temas, el reproductor sin catalogo se ve igual que con catalogo”.
- L2 — Diagnosis before any change: `guidedPlayerStyles` (`internal/ui/player_guided.go:15-34`) only applies the artboard palette when the theme is not `dark` or `light`, so those themes drop the `#111720`/`#f8fafc` surface and take rules, dim text and state colours from `config.Palette()` (`internal/config/preferences.go:36-58`), while setup keeps its own palette for all three themes (`internal/ui/setup_split.go:307-330`). `catalog := m.library.source != nil` (`player_guided.go:49`) does switch branches and `api` is nil whenever authorization is skipped or fails (`internal/ui/setup.go:516-520`, `internal/app/setup_service.go:88-96`), but both branches share the banner, the playback box interior, the trailing rule and both legend halves, so the scenes read as identical.
- L3 — User decisions taken through a structured question: one palette source per theme shared with configuration; the no-catalog scene follows the artboard exactly, including its centered panel and its own status without device/shuffle/repeat; scope is the theme and no-catalog defects now, with the rest of S1 as later work.
