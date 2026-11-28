# Cover repaint correction

Continue `feat/tui-reformulation-e6` after `c9fa0b7`; keep one focused implementation commit with tests and documentation. Publishing is not authorized.

## Specs

- S1 — “tengo un problema llevo varias opciones implementar para la caratula y sigue viendose pixeleada puedes verificar cual sera el problema y darme una solucion por favor”
- S2 — “deje en Picture/Screenshot se ven las imagenes a la mitad se comienzan a pixelar y si en una cancion hago next varias veces o hago back se pixelea totalmente”
- S3 — “genera el plan y genera la implementacion usa la misma rama o genera una rama siguiendo el mismo orden para la pr”

## Tasks

- T1 [S1, S2] done — Reproduce discarded-frame and partial-row repaint failures with deterministic regressions and a real Bubble Tea output capture. Route: parent. Commit: this work-unit commit (`git log -- odd/tasks/cover-repaint.md`).
- T2 [S1, S2] done — Keep graphical frames self-contained, cache encoding rather than delivery, suppress block fallback only when encoding succeeds, and invalidate the renderer through its public clear-screen command when graphics are present. Preserve blocks, playback and existing controls. Document the full-repaint tradeoff. Route: worker (context backstop). Commit: this work-unit commit (`git log -- odd/tasks/cover-repaint.md`).
- T3 [S1–S3] blocked — Functional checks, independent verification and baseline differential passed. Native review awaits user routing configuration for review-resilience; no reviewer ran. Preserve the coherent correction locally without publishing. Route: parent + independent verifier. Commit: this work-unit commit (`git log -- odd/tasks/cover-repaint.md`).

## Log

- L1 — User: “genera el plan y genera la implementacion usa la misma rama o genera una rama siguiendo el mismo orden para la pr”
- L2 — Original report: “tengo un problema llevo varias opciones implementar para la caratula y sigue viendose pixeleada puedes verificar cual sera el problema y darme una solucion por favor”
- L3 — Additional report: “deje en Picture/Screenshot se ven las imagenes a la mitad se comienzan a pixelar y si en una cancion hago next varias veces o hago back se pixelea totalmente”
- L4 — Code diagnosis: block fallback is painted underneath Sixel, while View marks the graphic emitted before the real renderer flushes. Existing cover tests pass but explicitly preserve those two behaviors. Screenshot and the actual terminal are unavailable; no visual reproduction is claimed.
- L5 — Plan: use Bubble Tea's supported full-screen invalidation rather than an external writer, competing goroutine, or synthetic escape markers. The full repaint costs additional terminal output; encoded graphics are cached. Forecast approximately 300–400 authored lines, one focused local commit, delivery strategy ask-on-risk. Risk: item 3 (shared player Update path and rendering used by existing controls). Memory mirror unavailable: no memory tools are active.
- L6 — RED observed: discarded-view test painted blocks underneath the graphical image; real tea.Program did not repaint after a covered album row changed. Both tests exited 1 before the fix. Initial unconditional screen invalidation also looped when a fixture delivered renderer-control messages back to Update; comparing unchanged frames removed that loop. Worker corrected the integration fixture to send changes through Update and fixed a capture-buffer race.
- L7 — Worker GREEN: `go test ./internal/ui -run TestCover -count=1`, `go test ./...`, focused renderer tests with `-race`, and `git diff --check` all exited 0. Runtime terminal and screenshot remain unavailable.
- L8 — Independent verifier passed S1–S3, full suite, all cover tests with race detection and a separate actual tea.Program probe with distinct image payloads, discarded post-Update Views, 20 rapid B→A pairs, help, unavailable state, no-slot resize and Ctrl+C. Stronger probes were folded into the integration test; focused and race checks passed again.
- L9 — Parent differential against c9fa0b7: block-mode views byte-identical at 120×40, 100×30, 80×24 and 60×16 including help/return; CLI --help exit/stdout/stderr identical. Parent `go test ./...` exited 0.
- L10 — Native assessment could not handle intended-untracked declarations through the convenience runner; explicit inspect with both intended paths succeeded. High-risk ordinary review started as review-3b4642c2c15c4aeb, but capture was blocked before any reviewer launched: missing review-resilience model routing. Forecast: transport pi_host_relay, model_runs 3, lenses review-resilience/review-readability/review-reliability. Zero prepared/submitted reviewers; no capture mutation. Actor: user; next step: configure that routing key with an available model and supported thinking setting, then obtain fresh bound STATUS and follow its exact continuation. No automatic retry, recovery or bypass. Review is pending, not approved. These bookkeeping updates postdate the frozen candidate; reconcile native authority rather than assuming the earlier frozen tree includes them.
- L11 — Local work-unit commit preserves the implementation and passing checks on feat/tui-reformulation-e6; push/PR not performed. Closure remains blocked on review routing; actual-terminal visual validation remains unavailable.
