# Pulso workspace UI

The workspace as it ships: one screen with library, track list and queue, and the player as a guided scene from 60×22, with the classic box fallback below that floor. Keyboard first, Unicode glyphs only, playlists first.

## Layout

From the shared floor of **60 columns by 22 rows** the player is the guided scene: a full-width banner, the playback status, the catalog search row and a rule, then the body and the adjacent seven-row playback block, with the contextual legend on the last row. Below that floor the classic fallback keeps the previous composition: two header rows, one rule, its zones and the player box. Every row measures the window width exactly; the table is the only part that gives up rows.

- **Banner:** in the guided scenes, `Pulso` on the left of the accent bar and the player context on the right. With a catalog the right side adds `catalog`; the local scene keeps only `player` and puts its truthful local context on the next row. The fallback keeps the session word on the right instead.
- **Status and search:** the guided catalog writes the real playback connection and `catalog active`, then `/ Search:`; the guided local scene has neither idle search nor account chrome and offers its connection action inside the panel. The fallback keeps the `Search:` field with its cursor or placeholder and the Spotify account label (`@name`) until it does not fit.
- **Zones:** the guided split composes library, track list and queue as columns separated by ` │ `; the guided stack places the one-row library switcher and the track heading above the list, with a queue summary below the playback block. The fallback keeps the classic boxes: each one has its title on the top border and an accented whole frame, including heading and horizontal runs, while it has the focus; inactive frames and headings are muted gray. The library lists playlists with the owner when the name leaves room; the table names what it shows — the open playlist and its total, the submitted query and its total, or `Playback` with the queue length — and the queue ends with the `CONTEXT` block.
- **Player block:** the guided catalog scene always draws the same seven rows: top border, title, artist, album and playback status beside the compact 7×4 cover, then the time line `elapsed / total (remaining)` with the bar and volume. The local scene has its own composition with a standalone status row, progress, numbered queue, note and connection action; its 96-column panel has 18 rows at 108×23 and 17 at the 22-row floor. The fallback player box keeps its own band-resolved interior and border. The player never takes the focus.

In the guided panoramic layout, a session sentence too long for its column — such as a confirmation or permission notice — moves above the playback block at full width, and the column keeps only its state mark. The guided layout caps exceptional multi-row notices to leave space for playback and navigation; the local scene keeps an ordinary notice row. In both guided layouts the destructive remove confirmation is wrapped by words at the window width and promoted above the playback block: Enter never acts on clipped text. If it cannot be shown completely, the existing removal-failure notice is used and nothing is removed. A window resize dismisses a pending removal confirmation in the guided scenes, so Enter cannot execute a prompt that was drawn for another size; classic layouts keep their resize behavior. Below the floor the fallback keeps its own promotion and clipping rules.

The mockups below are the app's own render at the size each heading names, not a drawing of an intended screen. Current Markdown snapshots omit trailing blank cells; an empty line still represents one full blank row. Tests restore only that final padding to the declared width, reject overwide records, independently require exact dimensions of the actual Go View, and compare decoded expected rows byte-for-byte. Visible text, internal alignment and row counts are never normalized.

### Guided split — 120×34

From 108 columns and 22 rows the guided catalog scene keeps three columns: the 22-column library, the track list and the 25-column queue with its real context. Extra width goes to the track list. The playback block is the shared seven rows with the compact 7×4 cover.

```
Pulso                                                                                             reproductor · catálogo
● Reproducción conectada                                                                                 catálogo activo
/ Buscar: escribe para buscar
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
BIBLIOTECA             │ PISTAS · Rock Chileno · 42 canciones                                │ COLA
────────────────────── │ ─────────────────────────────────────────────────────────────────── │ ─────────────────────────
> ♪ Rock Chileno · ana │ ›  1  Tren al Sur              Los Prisioneros         5:36 en foco │ 1  Huelga de Dolores 4:18
  Jazz · beto          │ ·  2  Estrechez de Corazón     Los Prisioneros         6:21         │
                       │ ·  3  Llueve sobre la Ciudad   Los Bunkers             3:56         │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │
                       │                                                                     │ CONTEXTO
                       │                                                                     │ Rock Chileno
                       │                                                                     │ 1 en cola
┌─ AHORA ──────────────────────────────────────────────────────────────────────────────────────────────────────────────┐
│  ┌─────┐  Estrechez de Corazón                                                                                       │
│  │     │  Los Prisioneros                                                                                            │
│  │ EC  │  La Cultura de la Basura                                                                                    │
│  └─────┘  ● Reproduciendo · ⇄ activado · ↻ todo                                                                      │
│  0:00 / 6:21 (-6:21)  ╸─────────────────────────────────  Volumen 85%                                                │
└──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s  ·  l biblioteca · / buscar · c cola                                          ? ayuda · q salir
```

### Guided stacked — 100×30

With a catalog, between 60 and 107 columns the guided scene stacks: the one-row library switcher, the track heading and the list, the shared seven-row playback block and the queue summary below it. `c` returns the queue to the focused list and `/` opens the catalog search.

### Guided stacked — 80×24

The same stacked scene at the compact reference size. The playback block keeps its compact 7×4 cover, the queue summary names the next titles and the legend points to `c queue`.

```
Pulso                                                     reproductor · catálogo
● Reproducción conectada                                         catálogo activo
/ Buscar: escribe para buscar
────────────────────────────────────────────────────────────────────────────────
BIBLIOTECA: ♪ Rock Chileno                                          l biblioteca
PISTAS · Rock Chileno · 42 canciones
›  1  Tren al Sur                    Los Prisioneros                5:36 en foco
·  2  Estrechez de Corazón           Los Prisioneros                6:21
·  3  Llueve sobre la Ciudad         Los Bunkers                    3:56





┌─ AHORA ──────────────────────────────────────────────────────────────────────┐
│  ┌─────┐  Estrechez de Corazón                                               │
│  │     │  Los Prisioneros                                                    │
│  │ EC  │  La Cultura de la Basura                                            │
│  └─────┘  ● Reproduciendo · ⇄ activado · ↻ todo                              │
│  0:00 / 6:21 (-6:21)  ╸─────────────────────  Volumen 85%                    │
└──────────────────────────────────────────────────────────────────────────────┘
COLA  Huelga de Dolores
────────────────────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s  ·  c cola                            ? ayuda · q salir
```

### Minimum band — 40×12

Below the guided floor — narrower than 60 columns or shorter than 22 rows — the classic fallback starts at 40 columns and 12 rows: the library switcher and the player box, and the table too when the height leaves rows for its header and one track; at 40×12 it does not, so only the switcher row is drawn.

```
Pulso                            playing
Buscar: escribe para buscar     @usuario
────────────────────────────────────────
BIBLIOTECA: ♪ Rock Chileno  l biblioteca
┌─ ▶ ▸ ⇄ activado ▸ ↻ todo ▸ 85% ──────┐
│  Estrechez de Corazón                │
│  Los Prisioneros                     │
│  La Cultura de la Basura             │
│  0:00 / 6:21 (-6:21)                 │
│  ╸───────────────────────────────────│
│                                      │
└──────────────────────────────────────┘
```

### Guided reference captures — 108×23 and 64×22

The two player presets in `02-guided-split.html` (108×23 panoramic and 64×22 narrow) are the reference sizes of the guided scene. These address audit items **1–2 and 14–17** in [the visual audit](auditoria-visual-navegador-y-tarea.md).

- **1–2: Header and palette.** `Pulso` sits on a full-width cyan bar with the localized player context on the right. In Standard, the guide supplies charcoal `#111720`, text `#e7eef8`, secondary `#98a5b8`, dim `#7b8a9f`, rules `#344052`, cyan `#62d6ee`, inverse selection `#a4ecfa`, and green/yellow/red status roles `#7ed9a0`, `#e8c56f`, `#ef8f8f`. Light and Dark take the same per-theme guided palette from a single source shared with the setup wizard — Light `#f8fafc` surface with `#1d4ed8` accent, Dark `#111720` surface with `#60a5fa` accent — so surface, rules and status roles agree between both surfaces; the other layouts are unchanged.
- **14: Now playing and keys.** The catalog modes use the same five interior rows plus top and bottom edges. The title, artist and album sit beside the cover; playback status and modes sit on its last row, and elapsed/total/remaining, the proportionate bar and actual volume follow below. The local scene keeps the compact cover but moves the status to its own row below the artwork, before progress. The footer points to live bindings; when editing search, `Esc` backs out and `Ctrl+C` quits. The full key reference is still `?`.
- **15–16: Catalog.** From 108 columns, library/tracks/queue use **22/55/25** cells at 108 columns, separated by ` │ `; extra width goes to tracks. Queue entries show order and known duration; context shows the actual playback playlist if Soloist names it, and the queue count. From 60 to 107 columns, the library selection and list title sit above the track list. The summary after playback shows up to two titles on the first line, then a third with its known duration and the remaining count if present. A track is marked as playing by the live URI, never by title. The focused row is separately inverse and can also be the playing row. `l`, `/`, `c` and the existing cursor keep their behavior.
- **17: Local player.** The local scene is its own composition in both presets. The shared accent banner (`Pulso` / localized player context) opens it, followed by a truthful context line — “Local playback · catalog optional” — and a full rule; no setup-complete message is claimed. From 96 columns the artboard panel is centered at 96 columns; below that the outer frame disappears and the narrow scene keeps only the artwork box. The rule sits directly above the panel because its optional blank is deferred before any data row. The heading, cover and metadata, standalone playback status, progress, simple numbered local queue, unavailable-feature note and real connection action follow the artboard order, with the note tucked under the queue rather than after a large void. Only the panoramic status row repeats the local playback note on the right; no device, shuffle or repeat segment is drawn. There is no idle library, account or search chrome. When connection is supported, `l` then `Enter` uses the existing catalog connection action; it does not interrupt local transport.

**Retained native differences:** The player uses the real 7×4 slot rather than the prototype's 8×3 texture: the Sixel image starts on the first artwork row of the scene — the catalog box anchor, the centered local panel's own column and row, or the borderless local margin — and the existing half-block or initials fallback occupies exactly the same row and column. Progress is not placed over the artwork. Native playback state, device, volume and durations replace demo values; there is no invented setup-complete message, named Spotify account, fixed playlist categories (songs/albums/artists), or fabricated queue context. Catalog availability does not certify a live Spotify connection; the status line describes the playback connection. A queue with no duration leaves it off. The local title reflects actual play/pause/disconnection rather than always saying it is playing. The mock's `Esc` exit is not adopted; it would contradict the live bindings. Terminals without truecolor can approximate the Standard colors.

Deterministic native frame captures: `go test ./internal/ui -run '^TestPlayerGuidedSplitPresets$' -count=1 -v` renders the four frames from fake state without invoking the player or network.

<!-- guided-player-captures -->

#### 108×23 — catalog

```text
Pulso                                                                                 reproductor · catálogo
● Reproducción conectada                                                                     catálogo activo
/ Buscar: escribe para buscar
────────────────────────────────────────────────────────────────────────────────────────────────────────────
BIBLIOTECA             │ PISTAS · Rock Chileno · 42 canciones                    │ COLA
────────────────────── │ ─────────────────────────────────────────────────────── │ ─────────────────────────
> ♪ Rock Chileno · ana │ ›  1  Tren al Sur          Los Prisioneros 5:36 en foco │ 1  Huelga de Dolores 4:18
  Jazz · beto          │ ▶  2  Estrechez de Corazón Los Prisioneros 6:21 sonando │ 2  Mañana en el pue… 3:36
                       │ ·  3  Llueve sobre la Ciu… Los Bunkers     3:56         │
                       │                                                         │
                       │                                                         │
                       │                                                         │ CONTEXTO
                       │                                                         │ Rock Chileno
                       │                                                         │ 2 en cola
┌─ AHORA ──────────────────────────────────────────────────────────────────────────────────────────────────┐
│  ┌─────┐  Estrechez de Corazón                                                                           │
│  │     │  Los Prisioneros                                                                                │
│  │ EC  │  La Cultura de la Basura                                                                        │
│  └─────┘  ● Reproduciendo · ⇄ activado · ↻ todo                                                          │
│  1:02 / 6:21 (-5:19)  ━━━━━╸────────────────────────────  Volumen 37%                                    │
└──────────────────────────────────────────────────────────────────────────────────────────────────────────┘
────────────────────────────────────────────────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s  ·  l biblioteca · / buscar · c cola                              ? ayuda · q salir
```

#### 108×23 — local playback

```text
Pulso                                                                                            reproductor
Reproducción local · catálogo opcional
────────────────────────────────────────────────────────────────────────────────────────────────────────────
      ┌─ REPRODUCIENDO · SIN CATÁLOGO ───────────────────────────────────────────────────────────────┐
      │                                                                                              │
      │  ┌─────┐  Estrechez de Corazón                                                               │
      │  │     │  Los Prisioneros                                                                    │
      │  │ EC  │  La Cultura de la Basura                                                            │
      │  └─────┘                                                                                     │
      │                                                                                              │
      │  ● Reproduciendo                                            sin catálogo · reproducción local│
      │                                                                                              │
      │  1:02 / 6:21 (-5:19)  ━━━━━╸────────────────────────────  Volumen 37%                        │
      │                                                                                              │
      │  ── COLA LOCAL ──────────────────────────────────────────────────────────────────────────────│
      │  ›  1  Huelga de Dolores · Los Miserables                                                4:18│
      │  ·  2  Mañana en el puerto · Cuarteto Mistral                                            3:36│
      │                                                                                              │
      │  Sin catálogo: búsqueda, listas y edición no disponibles.                                    │
      │  Conectar catálogo · l luego Enter                                                           │
      └──────────────────────────────────────────────────────────────────────────────────────────────┘
────────────────────────────────────────────────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s                                                                   ? ayuda · q salir
```

#### 64×22 — catalog

```text
Pulso                                     reproductor · catálogo
● Reproducción conectada                         catálogo activo
/ Buscar: escribe para buscar
────────────────────────────────────────────────────────────────
BIBLIOTECA: ♪ Rock Chileno                          l biblioteca
PISTAS · Rock Chileno · 42 canciones
›  1  Tren al Sur            Los Prisioneros        5:36 en foco
▶  2  Estrechez de Corazón   Los Prisioneros        6:21 sonando
·  3  Llueve sobre la Ciudad Los Bunkers            3:56



┌─ AHORA ──────────────────────────────────────────────────────┐
│  ┌─────┐  Estrechez de Corazón                               │
│  │     │  Los Prisioneros                                    │
│  │ EC  │  La Cultura de la Basura                            │
│  └─────┘  ● Reproduciendo · ⇄ activado · ↻ todo              │
│  1:02 / 6:21 (-5:19)  ━━━╸──────────────────  Volumen 37%    │
└──────────────────────────────────────────────────────────────┘
COLA  Huelga de Dolores · Mañana en el puerto
────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s  ·  c cola            ? ayuda · q salir
```

#### 64×22 — local playback

```text
Pulso                                                reproductor
Reproducción local · catálogo opcional
────────────────────────────────────────────────────────────────
REPRODUCIENDO · SIN CATÁLOGO

  ┌─────┐  Estrechez de Corazón
  │     │  Los Prisioneros
  │ EC  │  La Cultura de la Basura
  └─────┘

  ● Reproduciendo

  1:02 / 6:21 (-5:19)  ━━━╸──────────────────  Volumen 37%

  COLA LOCAL
  ›  1  Huelga de Dolores · Los Miserables                  4:18
  ·  2  Mañana en el puerto · Cuarteto Mistral              3:36

  Sin catálogo: búsqueda, listas y edición no disponibles.
  Conectar catálogo · l luego Enter
────────────────────────────────────────────────────────────────
Espacio Pausa · ← → 10 s                       ? ayuda · q salir
```

<!-- /guided-player-captures -->

### Insufficient band

Below 40 columns or 12 rows one centred row says `Minimum 40×12 · now 39×11`; there is no frame.

## Sizes (one matrix)

The guided scene takes over from 60 columns and 22 rows; below that floor the classic fallback keeps the previous ladder, where the width conditions are floors and the height decides: a height that misses a band falls to the next richer shape that fits, never to the poorest. Inside the guided scene the width alone chooses between the stacked and split compositions. This matrix is the single source of truth and is copied from the feature document.

| Band | Condition | Zones | Player box | Cover | Proof |
| --- | --- | --- | --- | --- | --- |
| Guided panoramic | width ≥ 108 and height ≥ 22 | library, track list and queue/context columns | 7 rows | yes (7×4) | 108×23, 120×30 |
| Guided narrow | width ≥ 60 and width ≤ 107 and height ≥ 22 | catalog below 108 columns: library switcher, track list and queue summary; the local scene uses the 96-column panel from 96 columns and is borderless only below 96 | 7 rows (the local scene grows with its queue) | yes (7×4) | 64×22, 80×24 |
| Compact | width ≥ 80 and height ≥ 20 and height ≤ 21 | library switcher + table | 5 interior rows | yes (7×4) | 80×20 |
| Minimum | width ≥ 40 and height ≥ 12 outside the rows above | library switcher and the player box, and the table when the height leaves rows for its header | 6 interior rows at 40×12 | no | 40×12 |
| Insufficient | width < 40 or height < 12 | size message, no frame | — | — | 39×11 |

In the guided scene the catalog playback block always has seven rows: top border, four metadata rows and the progress row, then the bottom border. The local scene keeps the compact 7×4 cover but puts the status on its own row below the artwork; its panoramic panel is 18 rows at 108×23 and 17 at the 22-row floor, while the borderless form applies only below 96 columns. Its cover is always the compact 7×4 slot. Below the floor, the compact fallback keeps five interior rows and the same compact slot; the minimum fallback keeps six interior rows at 40×12 and no slot. Playback status, volume and times use bold normal terminal foreground; the frame, secondary modes, separators and bar stay muted. The player never takes focus. The table cedes rows first; no row overflows the width.

## Controls (one key, one action)

`q` is the application exit: it only quits while no text field has the focus; `Ctrl+C` always quits. Inside the workspace `Esc` never quits: it returns to the table or cancels what has the focus, and the setup wizard is the one surface that still exits on `Esc`.

| Scope | Key | Action |
| --- | --- | --- |
| Global | `q` / `Ctrl+C` | Quit |
| Global | `Space` | Play / pause |
| Global | `n` / `b` | Next / previous track |
| Global | `+` / `-` | Volume |
| Global | `←` / `→` | Back / forward 10 s |
| Global | `r` | Repeat: off → all → one |
| Global | `d` | Discover songs similar to the playing track |
| Global | `F2` / `F3` | Language / theme |
| Global | `?` | Full key reference |
| Global | `Esc` | Back to the table or cancel what has the focus |
| Zone | `l` | Library |
| Zone | `/` | Search (the field swallows `q`, `s`, `r`, `+`, `-`) |
| Zone | `c` | The table shows the queue and takes the focus (the guided queue column is informative only) |
| Library | `j` / `k`, `Enter` | Move the cursor, open the playlist |
| Library | `s` | Play the selected playlist shuffled |
| Table | `j` / `k`, `Enter` | Move the cursor, play the row |
| Table | `a` / `x` | Save the playing track / remove the highlighted row |

`?` opens the full-screen help, which groups every control by scope — global, zones, library, table, search — and shows the real session state: status, remote device, shuffle, repeat and volume, including in the local guided scene that deliberately keeps them out of the player. `?` or `Esc` closes help. Focus has no cycle. The guided layouts supplement help with a short, contextual legend; classic layouts still omit it. `s` outside the library is shuffle for the current playback; in the library it plays the selected playlist shuffled.

## Cover

The guided scenes always draw the compact cover: a slot of 7 columns by 4 rows — half blocks `▀` with 24-bit colour, where each cell paints two pixels of a 7×8 reduction of the album image, 56 pixels. The classic fallback keeps its band-resolved slots: the wide and medium bands fill a slot of 12 columns by 6 rows, a 12×12 reduction and 144 pixels, and the compact band the same 7×4 slot, a 7×8 reduction and 56 pixels; the resolved band decides it, and the minimum band gets none. The initials block — two letters of the title in a box — stands in whenever there is no image.

- The URL comes from `album.images` in the responses the app already requests (`/v1/search` and `/v1/playlists/…/items`); the playing track that no loaded page brought is resolved with one narrow `GET /v1/tracks/…?fields=album.images`. The image picked is the smallest one meeting the unchanged 640-pixel source target, and the largest available when none reaches it. The single download is reduced once per slot, so a window that changes band draws the other size without asking Spotify again.
- Download and decode use `image/png` and `image/jpeg` from the standard library: no new dependency for the image bytes and no new scope. The download is capped at 4 MiB and the header at one million pixels before decoding; the image is reduced by block average for each slot and drawn with 24-bit colour.
- The first paint shows the initials block and never waits for the image; the result is cached in memory per URL and a failed download is remembered as well, leaving the initials with no notice and no error row.
- The slot rule is shared by drawing and requesting. Every guided scene uses the compact slot of 7×4 cells, also above 108 columns where the track columns have room; the classic fallback keeps its band rule — the wide and medium bands get the 12-column slot, the compact band the one of 7 columns, and the minimum band gets none, so a short window never borrows another band's cover however many rows its cropped box keeps. A window without a slot neither draws nor downloads one, and a window that grows into a slot asks for the image then.
- **Terminal graphics.** When the terminal speaks Sixel the real image is drawn over the slot, scaled to it **in pixels** — columns × cell width, rows × cell height, first measured at start with `sixel.CellSize()` — not to the number of cells, which is what made the cover look pixelated. If the terminal reports cells of 10×20 pixels, the guided 120×34 scene is a 70×80-pixel image and the classic compact 80×20 fallback uses the same 70×80 raster. `github.com/mattn/go-sixel` is the single new dependency: it encodes the image and measures the cell, the same two things `ratatui-image` gives Spotatui. After a resize, Pulso reads the current grid and pixel dimensions from the Linux kernel without reading terminal input. If unavailable or inconsistent with the resize event, it uses half blocks rather than reusing the startup scale. Without a valid startup measurement it also uses blocks until pixel dimensions are known.
- **Detection and override.** The mode is decided once at start: `PULSO_COVER=sixel` or `PULSO_COVER=blocks` imposes it without asking the terminal anything, and without the variable Sixel requires the output to be a terminal that declares the protocol in its DA1 reply (`ESC [ c`, attribute 4). Detection is a heuristic and the user has to be able to force it, which is why the variable exists.
- **Emission.** The image travels inside the frame: the cursor-positioned sequence is prepended to the view's **last line**, so the renderer writes it after every row it covers and none of them paints over it; the sequence then returns the cursor to that line for its own text, which sits below the slot area. The escape is zero-width, so no row changes width and the view still fills the window. Every eligible view carries the sequence: the slot exists, the box is live and encoding succeeds. The key (track, image, window, slot pixels) caches encoded bytes, never delivery, so discarded views cannot consume the image. The slot is blank only after successful encoding; failures preserve half blocks or initials and are not retried for that key. Update compares a damage signature of the image key, absolute placement and exact whole rendered rows intersecting the image. A change requests Bubble Tea's public clear-screen command, repairing the graphic after those text rows; visibility transitions (help, missing slot, disconnect, exit) also invalidate it. Time/bar-only changes below the artwork do not clear the screen or repaint artwork rows. Every View remains self-contained; the signature records frame content, never delivery, and discarded views or rapid image changes cannot consume the image. Deterministic Go fixture visualizations and tea.Program byte tests are not real-terminal visual proof; behavior still depends on the terminal's Sixel support. Decoded covers remain in memory without a bound until exit, one entry per cover and size drawn.
- **Fallback intact.** Without Sixel the view is byte-identical to the half-block rendering: the initials block while there is no image, the 24-bit half blocks once it arrives, and the same box at every supported size. The fallback uses the same below-artwork geometry and uses these compact band sizes and retains readable minimum-size behavior.

## Data

| Element | Source | State |
| --- | --- | --- |
| Playlists and owners | `GET /v1/me/playlists` | delivered, paged |
| Tracks, durations and total | `GET /v1/playlists/…/items` | delivered, paged; a restricted playlist says its contents are unavailable and plays by URI with `Enter` |
| Playlist snapshot for removal | `GET /v1/playlists/…?fields=snapshot_id` | delivered; the items page does not return it, so it is read from the playlist object next to the page, and a missing snapshot only leaves `x` unavailable |
| Search results | `GET /v1/search?type=track` | delivered, ten per request |
| Account handle | `/me` `display_name` | delivered; a missing name shows no label |
| Recommendations for the playing track | `GET /v1/recommendations?seed_tracks=…&limit=20` | delivered; the seed is the id of the playing track, the key starts one of the results at random and Spotify's Autoplay continues from there; no new scope |
| Shuffle, repeat, volume and playing state | Soloist `playback_state.options` and its events | delivered; the box shows what Soloist reported, never an optimistic guess beyond the pending intent |
| Confirmed playlist context | Soloist `playback_state.context` and `context_changed` | delivered; only a validated playlist entity is named |
| Queue | Soloist `get_queue` | delivered; the guided queue column (or summary) and the table's `c` view read it |
| Seek | `seek` command and `position_sync` | delivered; the bar moves at once and Soloist corrects it |
| Saving the playing track | `POST /v1/playlists/…/items` with `uris` and Soloist's `item.uri` | delivered; needs the write scopes, recovered with one explicit reauthorization |
| Removing a playlist track | `DELETE /v1/playlists/…/items` with `items` and the playlist's `snapshot_id` | delivered; removes one occurrence, reads the listing again on a stale snapshot and reuses the same single reauthorization |
| Album cover | `album.images` in the responses above, plus one narrow track query | delivered; standard library decode, 24-bit half blocks over the guided 7×4-cell slot and the classic band slots, and the real image over Sixel at the same slot measured in pixels |

Playlist shuffle sends `play` with the playlist URI, waits for acceptance and confirmation of that playlist on the current Soloist session, then sends `set_shuffle`. An intervening observed change away from the confirmed context cancels the pending action. The commands are not atomic: an unobserved context switch between confirmation and command execution can still affect different playback. The first track is not guaranteed to be random. Spotify manages Autoplay; Pulso does not modify or simulate it.

`d` (discover) extracts the id from the playing track's `spotify:track:` URI and sends one request to `/v1/recommendations` with that id as the only seed and twenty tracks, which is the endpoint's default page; the response is read with the track shape of the playlist items — name, artists, duration, URI and cover — and the endpoint uses the playlist scopes the session already has, so no authorization changes. Soloist accepts one target per `play`, so the key starts one of the returned tracks, chosen at random, through the same playback path and Spotify's Autoplay continues from there: Pulso never builds a queue of its own. A session with nothing playing, or an item that is not a Spotify track, sends no request — never an empty seed — and the notice row says why. A `403` means this Spotify app has no access to recommendations: one localized line says so, playback is untouched, no fallback list is invented and nothing is retried, and any other failure is reported without naming Spotify's response body.

Save keeps Soloist's `item.uri` only when it is a track URI, so a missing or non-track item leaves the action unavailable instead of saving the wrong thing. Both write paths use Spotify's current playlist-items route: adding keeps the `uris` body and removing sends `items` with the playlist's `snapshot_id`. A `403` that does not clearly state that this account cannot change that particular playlist offers one explicit reauthorization with the wizard's browser-and-link presentation and retries once; a refusal that names the playlist the account cannot edit is reported as such without a retry. Playback is never touched and Spotify response bodies are never rendered.

## Out of this slice

Albums, artists, liked songs and podcasts need new scopes and a new authorization, so they stay out. There is no device selection either: Pulso always plays in this console, which is why the box spends no column on a device and only names a remote one in its context line. No endpoint, payload or scope was added for the cover beyond the single narrow track query.

## Constraints and risks

- Playlist contents stay limited to owned or collaborative playlists in Spotify development mode; the fallback is part of the design, not an error.
- Saving and removing a track depend on the Web API write scopes: an older read-only session is recovered with one explicit reauthorization, and a rejection that does not clearly name a playlist the account cannot edit offers that same single reauthorization instead of claiming the playlist cannot be changed.
- Removing a track needs the snapshot of the playlist the row came from; a failed or missing snapshot leaves removal unavailable, a stale snapshot makes Pulso read the listing again and ask again, and duplicates are removed one at a time.
- Search is capped at 10 results per request; the table pages instead of truncating silently.
- Seek and mode commands are best-effort: Soloist confirms dispatch, not the resulting state; the box shows the reported event.
- Text entry swallows `q`, `s`, `r`, `+` and `-` so a search query can contain them.
- Unicode glyph width is fixed at one cell; no emoji, and every state is a glyph plus a word, never colour alone.
- The transport, the setup wizard, pause-on-exit, preferences and the theme system are unchanged; the workspace only consumes them.
