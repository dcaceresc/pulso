# Configuration delivery chain
Tracker branch `feat/configuracion-integracion` → `master`. The tracker is draft/no-merge until the setup slices have been reviewed and integrated.

## Specs
- S1 — “hay que preparlas las pr a modo chain pr pero tengo ciertas cambios que hacer sobre todo a nivel de reproductor por lo cual la pr sera de la configuracion”. Prepare a feature-branch chain for setup only. Do not include the player redesign.
- S2 — “mis preocupaciones son si realmente el modo sin catalogo es util no se si tiene sentido ocupar esto sin el catalogo”. Keep the existing optional-catalog fallback for this chain; the design and value of a dedicated player mode are outside this delivery.

## Tasks
- T1 S1–S2 | Isolate the setup slices on the integration chain.
- T2 S1–S2 | Check each slice independently before preparing PR drafts.
- T3 S1 | Prepare Spanish tracker and child drafts; no push or PR creation.

## Log
- L1 — “hay que preparlas las pr a modo chain pr pero tengo ciertas cambios que hacer sobre todo a nivel de reproductor por lo cual la pr sera de la configuracion (mis preocupaciones son si realmente el modo sin catalogo es util no se si tiene sentido ocupar esto sin el catalogo)”.
- L2 — Selected `feature-branch-chain`: each child targets its immediate parent. Local base `origin/master` at `1a79b85` for preparation only; confirm the remote default and policy before publishing. Keep tests/docs with their behavior; do not shrink review slices by deleting coverage.

## Sequence

1. `feat/configuracion-01-instalacion` — install offer and recovery.
2. `feat/configuracion-02-emparejamiento` — key, pairing and diagnostics.
3. `feat/configuracion-03-catalogo-opcional` — optional catalog and browser authorization.
4. `feat/configuracion-04-navegador` — guided setup navigator.
5. `feat/configuracion-05-fidelidad` — guided setup visual fidelity.
6. `feat/configuracion-06-actividad` — indeterminate installation activity.
