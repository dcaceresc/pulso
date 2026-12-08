# Pulso workspace UI

The workspace as it ships: one screen with library, track list and queue, and the player as a guided scene from 60×22, with the classic box fallback below that floor. Keyboard first, Unicode glyphs only, playlists first.

## Layout

At **60 columns by 22 rows** and above, five bordered panels share the screen. The active panel uses the theme accent on its entire border. Search spans the top. Library sits above Playlists on the left, and Content uses the space on the right. Playback spans the bottom with the compact 7×4 cover. Below that floor the classic fallback preserves playback and uses a shared space for catalog navigation.

Playback and session notices appear as a toast at the upper right with theme-accent text and the normal surface background. The destructive removal confirmation must fit completely before Enter can confirm it. Resizing dismisses a pending confirmation in the guided layout.

The mockups below are the app's own render at the size each heading names, not a drawing of an intended screen. Current Markdown snapshots omit trailing blank cells; an empty line still represents one full blank row. Tests restore only that final padding to the declared width, reject overwide records, independently require exact dimensions of the actual Go View, and compare decoded expected rows byte-for-byte. Visible text, internal alignment and row counts are never normalized.

### Five panels — 120×34

From 108 columns and 22 rows the guided catalog scene keeps three columns: the 22-column library, the track list and the 25-column queue with its real context. Extra width goes to the track list. The playback strip is the shared four rows with the compact 7×4 cover and no outer frame.

```
Pulso                                                                                               reproductor | Pistas
┌─ [1] Búsqueda ───────────────────────────────────────────────────────────────────────────────────────────────────────┐
│/ Buscar: escribe para buscar                                                                                         │
└──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
┌─ [2] Biblioteca ───────────────┐ ┌─ [4] Contenido · PISTAS · Rock Chileno · 42 canciones ────────────────────────────┐
│› Álbumes                       │ │›  1  Tren al Sur                          Los Prisioneros                     5:36│
│  Artistas que sigo             │ │·  2  Estrechez de Corazón                 Los Prisioneros                     6:21│
│  Canciones que me gustan       │ │·  3  Llueve sobre la Ciudad               Los Bunkers                         3:56│
│  Descubrir                     │ │·  4  Página dos                           Artista                             3:20│
│  Pódcasts                      │ │                                                                                   │
│  Reproducidos recientemente    │ │                                                                                   │
└────────────────────────────────┘ │                                                                                   │
┌─ [3] Listas de reproducción ───┐ │                                                                                   │
│> ♪ Rock Chileno · ana          │ │                                                                                   │
│  Jazz · beto                   │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
│                                │ │                                                                                   │
└────────────────────────────────┘ └───────────────────────────────────────────────────────────────────────────────────┘
┌─ ● Reproduciendo  Aleatorio: activado · Repetición: Todo  Volumen: 85%                                   ● Conectado ┐
│   ┌─────┐  Estrechez de Corazón                                                                                      │
│   │     │  Los Prisioneros                                                                                           │
│   │ EC  │  La Cultura de la Basura                                                                                   │
│   └─────┘  0:00 / 6:21 (-6:21)  ╸────────────────────────────────────────────────────────────────────────────────────│
└──────────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘
Pausa: <Espacio> | Abrir: <Enter> | Configuración: , | Mover: <↑↓> | Ayuda: ? | Salir: q                          v0.1.2
```

### Five panelsed — 100×30

The same five panels fit the narrow reference width.

### Guided stacked — 80×24

The compact reference keeps the cover and all five panel headings visible.

```
Pulso                                                       reproductor | Pistas
┌─ [1] Búsqueda ───────────────────────────────────────────────────────────────┐
│/ Buscar: escribe para buscar                                                 │
└──────────────────────────────────────────────────────────────────────────────┘
┌─ [2] Biblioteca ────────────┐ ┌─ [4] Contenido · PISTAS · Rock Chileno · 42… ┐
│› Álbumes                    │ │›  1  Tren al Sur          Los Prisioner… 5:36│
│  Artistas que sigo          │ │·  2  Estrechez de Corazón Los Prisioner… 6:21│
│  Canciones que me gustan    │ │·  3  Llueve sobre la Ciu… Los Bunkers    3:56│
│  Descubrir                  │ │·  4  Página dos           Artista        3:20│
│  Pódcasts                   │ │                                              │
│  Reproducidos recientemente │ │                                              │
└─────────────────────────────┘ │                                              │
┌─ [3] Listas de reproducción ┐ │                                              │
│> ♪ Rock Chileno · ana       │ │                                              │
│  Jazz · beto                │ │                                              │
│                             │ │                                              │
└─────────────────────────────┘ └──────────────────────────────────────────────┘
┌─ ● Reproduciendo  Volumen: 85%                                   ● Conectado ┐
│   ┌─────┐  Estrechez de Corazón                                              │
│   │     │  Los Prisioneros                                                   │
│   │ EC  │  La Cultura de la Basura · Aleatorio: activado · Repetición: Todo  │
│   └─────┘  0:00 / 6:21 (-6:21)  ╸────────────────────────────────────────────│
└──────────────────────────────────────────────────────────────────────────────┘
Pausa: <Espacio> | Abrir: <Enter> | Configuración: , | Salir: q           v0.1.2
```

### Minimum band — 40×12

Below the guided floor — narrower than 60 columns or shorter than 22 rows — the classic fallback starts at 40 columns and 12 rows: the library switcher and the player box, and the table too when the height leaves rows for its header and one track; at 40×12 it does not, so only the switcher row is drawn.

```
Pulso                            playing
Buscar: escribe para buscar     @usuario
────────────────────────────────────────
BIBLIOTECA: ♪ Rock Chileno  l biblioteca
┌─ ▶ Reproduciendo ▸ Volumen: 85% ─────┐
│  Estrechez de Corazón                │
│  Los Prisioneros                     │
│  La Cultura de la Basura             │
│  0:00 / 6:21 (-6:21)                 │
│  ╸───────────────────────────────────│
│                                      │
└──────────────────────────────────────┘
```

### Guided reference captures — 108×23 and 64×22

These frames show the same panels at 108×23 and 64×22. The player and setup wizard share the Standard, Dark and Light palettes. Sixel and half-block art use the same first row and column of the Playback interior.

<!-- guided-player-captures -->

#### 108×23 — catalog

```text
Pulso                                                                                   reproductor | Pistas
┌─ [1] Búsqueda ───────────────────────────────────────────────────────────────────────────────────────────┐
│/ Buscar: escribe para buscar                                                                             │
└──────────────────────────────────────────────────────────────────────────────────────────────────────────┘
┌─ [2] Biblioteca ───────────────┐ ┌─ [4] Contenido · PISTAS · Rock Chileno · 42 canciones ────────────────┐
│› Álbumes                       │ │›  1  Tren al Sur                    Los Prisioneros               5:36│
│  Artistas que sigo             │ │▶  2  Estrechez de Corazón           Los Prisioneros               6:21│
│  Canciones que me gustan       │ │·  3  Llueve sobre la Ciudad         Los Bunkers                   3:56│
│  Descubrir                     │ │·  4  Página dos                     Artista                       3:20│
│  Pódcasts                      │ │                                                                       │
│  Reproducidos recientemente    │ │                                                                       │
└────────────────────────────────┘ │                                                                       │
┌─ [3] Listas de reproducción ───┐ │                                                                       │
│> ♪ Rock Chileno · ana          │ │                                                                       │
│  Jazz · beto                   │ │                                                                       │
└────────────────────────────────┘ └───────────────────────────────────────────────────────────────────────┘
┌─ ● Reproduciendo  Aleatorio: activado · Repetición: Todo  Volumen: 37%                       ● Conectado ┐
│   ┌─────┐  Estrechez de Corazón                                                                          │
│   │     │  Los Prisioneros                                                                               │
│   │ EC  │  La Cultura de la Basura                                                                       │
│   └─────┘  1:02 / 6:21 (-5:19)  ━━━━━━━━━━━╸─────────────────────────────────────────────────────────────│
└──────────────────────────────────────────────────────────────────────────────────────────────────────────┘
Pausa: <Espacio> | Abrir: <Enter> | Configuración: , | Mover: <↑↓> | Ayuda: ? | Salir: q              v0.1.2
```

#### 64×22 — catalog

```text
Pulso                                       reproductor | Pistas
┌─ [1] Búsqueda ───────────────────────────────────────────────┐
│/ Buscar: escribe para buscar                                 │
└──────────────────────────────────────────────────────────────┘
┌─ [2] Biblioteca ────────────┐ ┌─ [4] Contenido · PISTAS · R… ┐
│› Álbumes                    │ │›  1  Tren al Sur         5:36│
│  Artistas que sigo          │ │▶  2  Estrechez de Coraz… 6:21│
│  Canciones que me gustan    │ │·  3  Llueve sobre la Ci… 3:56│
│  Descubrir                  │ │·  4  Página dos          3:20│
│  Pódcasts                   │ │                              │
│  Reproducidos recientemente │ │                              │
└─────────────────────────────┘ │                              │
┌─ [3] Listas de reproducción ┐ │                              │
│> ♪ Rock Chileno · ana       │ │                              │
└─────────────────────────────┘ └──────────────────────────────┘
┌─ ● Reproduciendo  Volumen: 37%                   ● Conectado ┐
│   ┌─────┐  Estrechez de Corazón                              │
│   │     │  Los Prisioneros                                   │
│   │ EC  │  La Cultu… · Aleatorio: activado · Repetición: Todo│
│   └─────┘  1:02 / 6:21 (-5:19)  ━━━━╸────────────────────────│
└──────────────────────────────────────────────────────────────┘
Pausa: <Espacio> | Abrir: <Enter> | Salir: q              v0.1.2
```

<!-- /guided-player-captures -->

### Insufficient band

Below 40 columns or 12 rows one centred row says `Minimum 40×12 · now 39×11`; there is no frame.

## Sizes (one matrix)

The guided scene takes over from 60 columns and 22 rows; below that floor the classic fallback keeps the previous ladder, where the width conditions are floors and the height decides: a height that misses a band falls to the next richer shape that fits, never to the poorest. The guided panels adjust their widths within the same layout. This matrix is the single source of truth and is copied from the feature document.

| Band | Condition | Zones | Player box | Cover | Proof |
| --- | --- | --- | --- | --- | --- |
| Guided | width ≥ 60 and height ≥ 22 | five focusable panels | 4 rows | yes (7×4) | 64×22, 108×23 |
| Compact | width ≥ 80 and height ≥ 20 and height ≤ 21 | library switcher + table | 5 interior rows | yes (7×4) | 80×20 |
| Minimum | width ≥ 40 and height ≥ 12 outside the rows above | library switcher and the player box, and the table when the height leaves rows for its header | 6 interior rows at 40×12 | no | 40×12 |
| Insufficient | width < 40 or height < 12 | size message, no frame | — | — | 39×11 |

In the guided scene the catalog playback strip always has four rows for the compact cover, track title, artist, album and progress. The title and artist use separate rows, and the playing track keeps the play icon in Content. Its row uses the theme accent outside focus and the standard selection style when focused. Its cover is always the compact 7×4 slot. Below the floor, the compact fallback keeps five interior rows and the same compact slot; the minimum fallback keeps six interior rows at 40×12 and no slot. Playing, the connected device, and active shuffle and repeat modes use the theme accent. Inactive modes, separators and the progress bar stay muted. Playback gains focus when a transport shortcut sends a command. The bottom row shows keyboard controls on the left and the Pulso version on the right. Mode and volume labels use the name and value separated by a colon. On narrow terminals the modes can move into the album row. Action and session toasts expire after three seconds. Settings opens from setup and playback with `,`. Use the vertical arrows in the focused panel. Enter or Right opens a category. Enter or Space applies an option. Esc or Left returns to the menu, and Esc in the menu closes Settings. The table cedes rows first; no row overflows the width.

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
| Global | `,` | Open Settings |
| Global | `?` | Full key reference |
| Global | `Esc` | Back to the table or cancel what has the focus |
| Panel | `1` / `/` | Search |
| Panel | `2` | Library categories |
| Panel | `3` | Playlists |
| Panel | `4` | Content |
| Content | `c` | Return to the queue |
| Library | `j` / `k`, `Enter` | Move the cursor, open the playlist |
| Library | `s` | Play the selected playlist shuffled |
| Table | `j` / `k`, `Enter` | Move the cursor, play the row |
| Table | `a` / `x` | Save the playing track / remove the highlighted row |

`?` opens the full-screen help, which groups every control by scope — global, zones, library, table, search. The real session state — status, remote device, shuffle, repeat and volume — is drawn by the single guided strip beside the artwork, so the help no longer adds session rows. `?` or `Esc` closes help. Focus has no cycle. The guided layouts supplement help with a short, contextual legend — one left-aligned list with the action first and the key second, shared in shape with the wizard footer; classic layouts still omit it. `s` outside the library is shuffle for the current playback; in the library it plays the selected playlist shuffled.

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

For a live check, start a playlist with more than ten tracks, open Queue with `c`, and scroll past the tenth entry. Skip a track or toggle shuffle and confirm that the list and upcoming count refresh. The queue reflects the entries currently available from Soloist. [Soloist WebSocket API](https://developer.spotify.com/documentation/soloist/reference/websocket-api)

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
| Queue | Soloist `get_queue` | requests all available upcoming entries on connection and refreshes when a broadcast reaches Soloist’s ten-entry cap; the count describes the upcoming entries received |
| Seek | `seek` command and `position_sync` | delivered; the bar moves at once and Soloist corrects it |
| Saving the playing track | `POST /v1/playlists/…/items` with `uris` and Soloist's `item.uri` | delivered; needs the write scopes, recovered with one explicit reauthorization |
| Removing a playlist track | `DELETE /v1/playlists/…/items` with `items` and the playlist's `snapshot_id` | delivered; removes one occurrence, reads the listing again on a stale snapshot and reuses the same single reauthorization |
| Album cover | `album.images` in the responses above, plus one narrow track query | delivered; standard library decode, 24-bit half blocks over the guided 7×4-cell slot and the classic band slots, and the real image over Sixel at the same slot measured in pixels |

Playlist shuffle sends `play` with the playlist URI, waits for acceptance and confirmation of that playlist on the current Soloist session, then sends `set_shuffle`. An intervening observed change away from the confirmed context cancels the pending action. The commands are not atomic: an unobserved context switch between confirmation and command execution can still affect different playback. The first track is not guaranteed to be random. Spotify manages Autoplay; Pulso does not modify or simulate it.

`d` (discover) extracts the id from the playing track's `spotify:track:` URI and sends one request to `/v1/recommendations` with that id as the only seed and twenty tracks, which is the endpoint's default page; the response is read with the track shape of the playlist items — name, artists, duration, URI and cover — and the endpoint uses the playlist scopes the session already has, so no authorization changes. Soloist accepts one target per `play`, so the key starts one of the returned tracks, chosen at random, through the same playback path and Spotify's Autoplay continues from there: Pulso never builds a queue of its own. A session with nothing playing, or an item that is not a Spotify track, sends no request — never an empty seed — and a toast says why. A `403` means this Spotify app has no access to recommendations: a localized toast says so, playback is untouched, no fallback list is invented and nothing is retried, and any other failure is reported without naming Spotify's response body.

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
