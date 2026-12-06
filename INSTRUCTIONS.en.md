# Pulso instructions

English · [Español (predeterminado)](INSTRUCTIONS.md)

This guide explains how to install, configure and use Pulso. The app targets my personal workflow: listening to Spotify from the terminal on Windows and Linux through Spotify's official player instead of `librespot`.

## Contents

- [Recommended install](#recommended-install)
- [First launch](#first-launch)
- [Pairing Soloist](#pairing-soloist)
- [Connecting Spotify for search, playlist listing and adding or removing tracks](#connecting-spotify-for-search-playlist-listing-and-adding-or-removing-tracks)
- [Daily use](#daily-use)
- [Shortcuts](#shortcuts)
- [Language and themes](#language-and-themes)
- [Where data lives](#where-data-lives)
- [Diagnostics and troubleshooting](#diagnostics-and-troubleshooting)
- [Tests](#tests)
- [Known limits](#known-limits)
- [Repository layout](#repository-layout)

## Recommended install

Install Pulso once from the repository root, then run it from any folder:

```sh
go install ./cmd/pulso
pulso
```

Go 1.22 or newer is only needed to build. The installed binary does not need Go. Audio comes from **Spotify Soloist**, which Pulso downloads into your user directory when missing; no administrator rights and no `PATH` changes.

A `go install` build does not update itself: rerun the command when the repository changes.

## First launch

Running `pulso` with no arguments shows a brief full-screen startup. It checks, in order:

1. Whether Soloist is installed and answering on its local WebSocket.
2. If missing, it explains why it needs Soloist, that the build is Spotify's official one, and the user-folder path where it will install it. Nothing downloads until you ask: choose **Install Soloist** with `Enter` or `Y`. If installation fails, the screen keeps the reason: `r` retries installation and `c` rechecks. `Enter` and `Y` do not repeat the download after a failure. The manual instructions and the official downloads link appear when they fit, never clipped.
3. If Soloist is installed but stopped, it asks for the Soloist key to start it. When the key starts Soloist, it is stored automatically in the system store and reused on the next launches; if saving fails, the pairing screen says so and you will have to type it again next time.
4. If a stored Spotify session is still valid, it goes straight to the player.
5. If there is no stored session, it offers to connect the Spotify catalog to search, list playlists and add or remove tracks. It is optional: playback already works, and `F4: continue without the catalog` leaves the step from its first screen, even when a Client ID is already saved. Enter on the empty field reuses the saved Client ID, exactly as before.

During automatic checks, only large PULSO lettering and a pulse icon appear, centered and adapted to the terminal size. There is no menu, buttons or stage progress: as soon as everything is ready, the player opens automatically, without an added delay. The wizard only shows stages when it needs your intervention (install Soloist, type the key, pair or authorize Spotify).

In the guided views, the top bar places **Pulso** on the left and **setup** on the right. Standard uses a charcoal background and cyan accents; Light and Dark retain their contrast. At 108×23, the 27-column navigator groups Install, Key and Pair as required, with the catalog separate and optional. It shows actual state in symbols and words (`✓` done, `▸` now, `○` pending and `–` skipped). At 64×22 a single line gives the count and current step instead.

The primary action is highlighted inside the task, with its key on the right; alternatives sit below it. `Esc` quits and `F2` and `F3` change language and theme from the footer. The key is masked in its field, with any invalid-key warning directly above it. Very small terminals keep the compact view: fields, warnings and useful keys come first, and guidance appears if it fits.

On a minimum-size terminal the optional marker, the Client ID field and the exits (`F4` and `Esc`) are kept before the saved Client ID details.

## Pairing Soloist

Spotify authorizes the pairing from its own app; it does not happen inside Pulso:

1. Create your Soloist key in the [Spotify developer dashboard](https://developer.spotify.com/dashboard/soloist). You need Spotify Premium and the key is personal: do not share or publish it.
2. Keep the wizard open and connect the phone and the computer to the same local network.
3. In the Spotify app on your phone, play something, open the device picker and select the device the wizard shows. The wizard shows the name Soloist announces before the steps; Soloist already normalises it, and Pulso neither clips nor invents it. When Pulso starts Soloist, the name is `pulso-<host>` (for example, `pulso-laptop`), or **Pulso** when it cannot get the hostname; if Soloist was already running, it keeps the name it was started with. While the wizard does not know the name yet, it shows “Device name: unknown.” and asks you to choose the Soloist entry Spotify lists or the name you gave it when starting it.
4. As soon as Spotify confirms the connection, Pulso opens the player by itself. Enter still works to check immediately.

If the device does not appear, check for guest Wi-Fi, client isolation or a VPN blocking local discovery.

If pairing does not advance because the key was mistyped, press `b`: the wizard returns to the key step with an empty field. Submitting the new key makes Pulso stop the Soloist instance it had started with the previous key and start it again; `Enter` only rechecks the status.

When a freshly typed key starts Soloist, Pulso stores it automatically in the system store. If saving fails, the pairing screen shows the “Could not save the Soloist key…” notice without blocking the flow. A key that does not start with `spak_` is flagged on screen and neither starts the daemon nor gets saved.

### Pairing diagnostics

In the pairing step the wizard diagnoses why the phone may not see the computer and summarises the result with an indicator at the start of the line: `● OK` in green when there is nothing to review, `● Review` in amber when there is a risk but pairing can still work (a container bridge competing for the announcement, for example), and `● Blocked` in red when the diagnosis identifies a policy or rule that prevents access. The word always accompanies the colour, so it still reads on a terminal without colour.

The `d: diagnostics` shortcut appears only when there is something to review: it opens the detail with the findings and, when there is something to apply, the exact commands. The detail separates two groups: `CAUSE` explains the problem with the network, the competing interfaces and the findings, and `COMMANDS` shows what would run, including anything that failed to apply. Diagnosis is not another step: the guided view summarises the local network, interface and proposed changes when they fit. The two-press confirmation is separate from the commands and is offered only when the cause, commands and confirmation warning fit in full. `Enter` returns to the pairing step. When the detail can propose no command, it says so and offers no `a`.

The diagnosis checks three things:

- The address your machine uses to reach the local network.
- The interfaces that compete for the single address Soloist announces: container bridges (Docker's, for example), VPNs and tunnels.
- The firewall state and any blocks the diagnosis can identify.

A bridge or a VPN breaks pairing because Soloist announces one address at startup and offers no option to pin the interface: it can advertise the bridge address instead of your LAN address, and the phone searches the wrong network. The concrete recovery is to start Pulso with that bridge absent, pair, and bring the bridge back afterwards. The advertisement stays valid until Soloist restarts.

Soloist's control port is chosen at startup and changes, so a rule for one port goes stale on the next start. What is recommended is a LAN-scoped allow (for example `sudo ufw allow from 192.168.1.0/24`), which keeps working after the port changes; it is deliberately broader than a single port. On Windows, the wizard reads the effective policy for the LAN interface profile. It marks discovery (UDP 5353) as blocked only if it confirms the profile blocks unsolicited inbound connections across the board. Otherwise it shows “Not verified”; this is not a connectivity test. Soloist's local WebSocket does not reveal the Spotify Connect TCP port, which is shown as unknown.

The wizard never changes the firewall by itself: it only adds rules after a two-step confirmation, with `a: apply rules` and a second `a`. The `a` key appears only when the cause, every proposed command and the confirmation with its consequence fit whole in the task area, using its real width and height even when the navigator or the footer use the rest of the terminal; when they do not, the detail asks you to enlarge the window and does not let you apply them, not even with both presses. A resize that hides part of the warning cancels a pending confirmation. Any other key cancels the apply step, and `Esc` still quits Pulso. It never removes or replaces existing rules, and it needs no administrator rights just to inspect: when it cannot read the rules, it says so on screen instead of assuming they are fine.

### Manual firewall rules

Replace `192.168.1.0/24` with your own LAN prefix. For firewalld and nftables, where the wizard does not propose commands, the manual equivalents are listed below.

**ufw (Debian, Ubuntu):** the discovery rule is already present in the default `before.rules` (`5353/udp` to `224.0.0.251`), so what is usually missing is traffic from the LAN:

```sh
sudo ufw allow from 192.168.1.0/24
```

**firewalld (Fedora, RHEL):**

```sh
sudo firewall-cmd --permanent --add-service=mdns
sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="192.168.1.0/24" accept'
sudo firewall-cmd --reload
```

If your firewalld version has no `mdns` service, replace the first line with `sudo firewall-cmd --permanent --add-port=5353/udp`.

**nftables:**

```sh
sudo nft add rule inet filter input udp dport 5353 accept
sudo nft add rule inet filter input ip saddr 192.168.1.0/24 accept
```

Both nftables rules are lost on reboot: write them in `/etc/nftables.conf` and reload with `sudo nft -f /etc/nftables.conf`. The table and chain names depend on your configuration; use the ones from your input chain.

**Windows Defender Firewall:** the wizard does not offer to change rules. Adding an exception cannot fix a policy that ignores inbound allow rules. If a block is confirmed and the device does not appear in Spotify, ask whoever administers the computer to review the LAN profile policy. If pairing works, do not change the firewall because of a “Not verified” status.

## Connecting Spotify for search, playlist listing and adding or removing tracks

Search, playlist listing and adding or removing a track in a playlist use the **Spotify Web API**, a different authorization from Soloist:

1. Create a free app in the [Spotify developer dashboard](https://developer.spotify.com/dashboard) and copy its **Client ID**. It is 32 hex characters; it is not the Soloist key.
2. In that app's settings, add exactly `http://127.0.0.1:8888/callback` as a redirect URI. Spotify requires the explicit port for local addresses.
3. The wizard asks for the Client ID once and stores it automatically in the system store. You can also set `PULSO_SPOTIFY_CLIENT_ID` before launching.
4. Approve access in the browser Pulso opens. Port 8888 must be free; if something else uses it, close that and retry.

This step is optional and can be skipped from its first screen: `F4` continues without the catalog, without opening the browser or starting authorization, and `s` still works outside the field (inside the field, `s` is text). While authorization is pending, `F4` or `s` cancel the attempt and open the player; `e` changes the Client ID. `Enter` only retries once the attempt has finished, never while it is still pending, so a second authorization never opens and the port in use is not released. The screen explains that Pulso is asking your system to open the browser and shows the real link as a fallback as soon as it has one; it never claims the browser opened. If authorization fails, the wizard stays in this step with `Enter: retry`, `e: edit Client ID` and the skip option, without going back to the install, key or pairing steps. When the complete link does not fit in the task area, the screen says so and asks you to enlarge the window instead of showing a partial or clipped link; enlarging it reveals the exact link, whose rows form a single link.

The guided view switches to **Browser approval** while it waits. `F4` stays in the task and there is no recheck action that would open another authorization. Completing authorization or skipping the catalog goes directly to the player, without a final screen or another keypress.

After the first approval the session is stored and refreshed automatically. You only approve again if you revoke the app in Spotify or delete the session file. Adding or removing a track also needs write permission: an older approval that only allowed reading does not have it, and Pulso offers to approve again at the moment you add or remove. When Spotify rejects the change without a recognizable cause, Pulso offers that same single approval instead of claiming the playlist cannot be changed; only when Spotify clearly states that the account cannot change that particular playlist does the notice repeat it. Playback never depends on this authorization: if it fails or you skip it with `F4` (or `s` outside the field), controls and audio keep working.

## Daily use

The screen is one workspace with three zones and the player at the bottom:

- **Top bar:** search and your Spotify user.
- **Library:** your playlists, with the cursor and the `l` key that brings the focus there. The playlist the playing track comes from is marked with `♪ ` and the accent colour, and it can share a row with the `"> "` cursor.
- **Table:** tracks of the selected playlist, search results, or the queue, with number, title, artist and duration.
- **Queue:** in wide windows a third box shows what comes next and the playback context; `c` brings the queue back into the table and gives it the focus.
- **Player:** with a catalog, above the shared floor, a four-row strip without an outer frame, one row per compact cover row: status, shuffle, repeat and the remote device beside the real cover, then title and artist, album, and the time, bar and volume row. The local scene has its own composition: the shared accent banner with Pulso on the left and the localized player context on the right, a truthful context line — “Local playback · catalog optional” — and a rule, the 96-column panel centered from 96 columns or the same scene without an outer frame only below 96, and in order the title, cover and metadata, the status on its own row, progress, a numbered local queue, the unavailable-feature note and the connection action. The local panel is 18 rows at 108×23 and 17 at the 22-row floor; the optional blank below the rule is deferred before removing a track, notice or control. Below the floor, the classic box at the bottom: its top border carries the state — playing, paused, disconnected —, shuffle, repeat and volume; inside are the cover of the playing track — or a block with its initials when there is no image —, the title, the artist, the album, the time line `elapsed / total (remaining)` and bar together on the final interior row, leaving one blank row below the wide/medium cover and reaching the box's edge without the image indentation. The remote device appears in the top border when space permits, without hiding essential controls. Only the queue context names the playlist.

Upper frames, including headings and horizontal runs, use the theme accent only with focus and muted gray otherwise. The player never takes focus: in the classic fallback its entire frame stays gray, without a focused appearance, with `┌┐` and `└┘` corners, and its panes stack directly without an extra rule or blank row; that space returns to the lists. The guided catalog strip draws no frame: a rule separates it from the body and the queue summary sits below it.

Focus moves only with the zone keys: `l` goes to the library, `/` to search and `c` to the queue. Inside the workspace `Esc` never quits Pulso: it returns to the table or cancels what has the focus; the wizard, in turn, does quit on `Esc`. There is no focus cycle and no key hint line at the bottom either: every zone has its letter, and `?` opens help, the only key reference, which lists them by scope — global, zones, library, table and search — and shows the real session state (status, remote device, shuffle, repeat and volume), including in the local scene that keeps them out of the player.

The window size decides the shape of the screen: from 60 columns and 22 rows the guided scene takes over, and below that floor the classic fallback remains. With a catalog, inside the guided scene only the width chooses between the stacked composition below 108 columns and the panoramic one from 108. In the classic fallback the width conditions are floors and the height decides: when the height misses a band, Pulso uses the next richer shape that does fit, never the poorest.

| Size | What you see | Player | Cover |
| --- | --- | --- | --- |
| width ≥ 108 and height ≥ 22 | library, table and queue with its context in columns | 4 rows | yes (7×4) |
| width ≥ 60 and width ≤ 107 and height ≥ 22 | catalog below 108: library, search, its rule, the track list and the queue summary below the strip; the local scene centers its panel from 96 and drops the enclosing frame only below 96 | 4 rows (the local scene grows with its queue) | yes (7×4) |
| width ≥ 80 and height ≥ 20 and height ≤ 21 | one library row above the table (classic fallback) | 5 interior rows | yes (7×4) |
| width ≥ 40 and height ≥ 12 outside the rows above | the library row and the player, and the table when the height leaves rows for its header | 6 interior rows at 40×12 | no |
| width < 40 or height < 12 | one message with the minimum size, no frame | — | — |

The guided split adds no band or shortcut: from 60 columns and 22 rows the guided scene takes over. From 108 columns, with a catalog, the library (22 columns), table and queue (25 columns) get their columns back; without a catalog the local scene centers its 96-column panel when the window reaches that width and otherwise uses the full width without an outer frame. With a catalog, from 60 to 107 columns (below 108) the scene stacks the library selector, search, its rule, the track list, the player strip with the compact 7×4 cover and a real queue summary below; the session notice follows the summary. The local scene uses the centered panel from 96 columns and draws without an outer frame only below 96; the notice sits above the note and connection action, which stay tucked under the queue. Below the floor the classic fallback keeps its band ladder. Every scene fills the window, keeps focus, cursor, queue and player, and uses initials while the cover is pending. No sample track, playlist or cover is invented.

Current documentation snapshots omit only trailing spaces; an empty line represents one full blank row. Tests restore that padding to the declared width, reject overwide records, independently verify exact Go View dimensions, and compare complete rows byte-for-byte without normalizing visible text, internal alignment or row counts.

Playback status, volume and times use the terminal's normal foreground in bold; the strip's rules, secondary modes, separators and bar remain muted. The player never takes focus. The table is the part that gives up rows and no row overflows the width. The guided scenes always use the compact slot of seven columns by four rows, and the same rule decides when to request and draw the image. The local scene anchors the image on the first row of its own cover, including when the context line shifts it or the outer frame disappears. The classic fallback keeps its two slots and the resolved band decides which: the wide and medium bands spend twelve columns by six rows and the compact band seven columns by four rows. The minimum band spends none on artwork, however many rows its cropped box keeps. In the classic fallback the cover starts on interior row 0, with title, artist and album vertically centered, and the minimum band keeps time and bar on separate rows when they fit. At 40×12 it retains six interior rows, including metadata and progress. Only the guided panoramic split promotes a session sentence that does not fit inside its column — a long authorization notice, for example — to the full width and keeps the short state mark; in the stacked, minimum and local scenes the notice is an ordinary row, wraps, and gives up rows before the connection action.

`a` opens the playlist chooser for the playing track: `↑` `↓` or `j` `k` choose the playlist, the panel title names the targeted playlist, `Enter` saves and `Esc` cancels. The success notice appears only once Spotify confirmed the playlist, and a failure shows as one row that does not interrupt playback.

`x` asks to remove the highlighted track from the open playlist: the confirmation names the track and the playlist, `Enter` removes it and `Esc` cancels. In the guided scenes the confirmation is drawn whole, wrapped by words, above the playback strip's rule; if it cannot fit completely it does not open and the existing removal-failure notice is used, without touching Spotify. A window resize dismisses a pending guided confirmation, so Enter cannot execute text drawn for another size; the classic fallback keeps its behavior. When Spotify accepts, the notice names the track and the playlist, and the playlist is read again so the row disappears. Playback and the queue are never touched.

When the terminal speaks the Sixel graphics protocol — foot and Windows Terminal do — the cover is drawn with the real image, scaled to the slot in pixels rather than to the number of cells, which is what removes the pixelation — with 10×20-pixel cells the guided scene asks for 70×80 pixels and the classic compact fallback uses the same raster; without that protocol, or while the image has not arrived, the box draws the usual half blocks. Detection happens once at start and is a heuristic, so `PULSO_COVER=sixel` forces it and `PULSO_COVER=blocks` turns it off — and skips the startup query in a terminal that never answers. Every view includes the image on its last line, after the rows it covers, with no blocks underneath when encoding succeeds. Only changes to the image, absolute placement, visibility or whole rendered text rows intersecting the image invalidate the screen through Bubble Tea to restore it after the text. Time/bar-only changes in the local scene, below its cover, do not clear the screen or repaint artwork rows; in the catalog strip progress shares the last artwork row, so such a change repaints those four text rows and the image. Encoded bytes are cached, not assumed delivery: discarding a view does not consume the image. Full repainting for graphic damage increases terminal output; decoded covers remain in memory without a bound until exit. Go fixture visualizations and Bubble Tea byte tests do not prove the visual result on a real terminal; that depends on the terminal's Sixel support. Without valid dimensions at startup, Pulso displays blocks. After a resize, Pulso rescales if Linux reports pixel dimensions for the current grid; when the measurement fails, it keeps the last valid cell and Sixel stays active, without degrading the cover to half blocks.

With the search field focused you can type `q`, `s`, `r`, `+` and `-` without triggering shortcuts; `Enter` searches and `Esc` leaves the field. `q` and `Ctrl+C` quit Pulso: `q` quits while no text field has the focus and `Ctrl+C` always quits.

Quitting Pulso pauses playback. Soloist stays in the background with its pairing so the next launch is instant; stop that process from the system if you want it gone.

## Shortcuts

Every key does one thing. `?` opens help, the complete reference by scope: it repeats this table and adds the search field's own keys and `s` as a global shuffle key for the current playback.

| Scope | Key | Action |
| --- | --- | --- |
| Global | `q` / `Ctrl+C` | Quit |
| Global | `Space` | Play or pause |
| Global | `n` / `b` | Next or previous track |
| Global | `+` / `-` | Volume |
| Global | `←` / `→` | Seek back or forward 10 seconds |
| Global | `r` | Repeat: off, context, track |
| Global | `d` | Discover songs similar to the playing track |
| Global | `F2` / `F3` | Language or theme |
| Global | `?` | Help: the only key reference |
| Global | `Esc` | Back to the table or cancel what has the focus |
| Zone | `l` | Library |
| Zone | `/` | Search: `q`, `s`, `r`, `+` and `-` are text |
| Zone | `c` | The table shows the queue and takes the focus; the wide window's column is informative only |
| Library | `j` / `k`, `Enter` | Move the cursor, open the playlist |
| Library | `s` | Play the selected playlist shuffled |
| Table | `j` / `k`, `Enter` | Move the cursor, play the row |
| Table | `a` / `x` | Save the playing track or remove the highlighted row |

The arrows `↑` `↓` move the cursor just like `j` `k`. `s` toggles shuffle for the current playback while the focus is outside the library; there it plays the selected playlist shuffled. A restricted playlist, whose tracks Spotify does not hand over, plays with `Enter`.

`?` or `Esc` close help and return to the zone you came from.

`s` in the library works by playlist URI even when the tracks cannot be listed. Pulso waits for Soloist to accept playback and confirm the playlist context before sending a separate shuffle command. The first track is not guaranteed to be random, and another Spotify client can change the context between confirmation and shuffle. If confirmation does not arrive in time, Pulso does not send shuffle; the playlist may still start playing.

Pulso does not change Autoplay. Entering a playlist plays it in order and, when it ends, playback continues with what Spotify adds; `s` in the library shuffles the list and, when it runs out, continues the same way. When Autoplay is enabled and Spotify continues playback after a playlist ends, Spotify chooses the tracks.

`d` asks Spotify for songs similar to the playing track and starts one of them, chosen at random, so Spotify continues from there with what it hands over next. It uses the same authorization as search and playlists: no new permission. When this Spotify app no longer has access to recommendations, Pulso explains it in one line — “This Spotify app has no access to recommendations.” — and leaves playback untouched; it neither invents a list nor retries. With no Spotify track playing, the key only says why it cannot.

`a` appears only with a track playing and a Spotify catalog that can write. After `Enter`, Pulso waits for Spotify's answer: when it accepts, it shows “Saved to …” with the playlist name; on failure it shows one row such as “Could not save to …” and playback stays as it was. When Spotify answers that the write permission is missing (for example, a session approved before this action existed), Pulso offers to approve again, opens the browser, shows the approval link and retries the save once. A playlist this account cannot edit, or an approval that does not complete, gets no retry. Spotify's response text is never shown.

`x` appears only with a playlist open in the table, a row with a track URI and the snapshot of the playlist you were looking at, which Pulso reads from the playlist object because the items page does not return it; when Spotify does not return one, the key does not appear. In search results, in a restricted playlist or without a catalog that can write the key does nothing. Pulso removes exactly one occurrence: the one that belongs to the snapshot of the listing you were looking at, so a duplicated track keeps its other occurrences and is removed one at a time. After `Enter` it shows “Removed … from …” and reads the playlist again; a failure stays as one row such as “Could not remove … from …”. When Spotify answers that the listing changed since it was read, Pulso reads it again and asks again with the new listing instead of guessing which occurrence to drop. A missing write permission offers the same approval as saving and retries once; a playlist this account cannot edit, or an approval that does not complete, gets no retry. Spotify's response text is never shown, and playback and the queue stay as they were.

## Language and themes

`F2` switches English and Spanish; `F3` cycles standard, dark and light. The choice is stored only when you press one of those keys and applies to both the wizard and the player.

## Where data lives

The files live under your user configuration directory (`%APPDATA%\pulso` on Windows, `~/.config/pulso` on Linux):

| File | Contents |
| --- | --- |
| `client-id` | Previous Client ID file; it is migrated to the store and removed |
| `spotify-session.json` | Spotify session: access token, refresh token and expiry |
| `preferences.json` | Language and theme |
| `bin/soloist.exe` or `bin/soloist` | Soloist copy downloaded by Pulso |

Files are created with private permissions. Pulso never writes tokens to logs or output.

The Soloist key and the Client ID are stored automatically when you enter them in the system's secure store. On Windows they live in **Credential Manager** as generic credentials (`pulso:soloist-key` and `pulso:spotify-client-id`, user `pulso`), visible under “Windows Credentials”; on Linux and other Unix they are stored as the `soloist-key` and `spotify-client-id` files in the same configuration directory, with `0600` permissions. The previous `client-id` file is migrated to the store the first time and then removed. Audio and pairing belong to Soloist, which keeps them in its own directory: `%LOCALAPPDATA%\soloist\data` on Windows, or `$XDG_DATA_HOME/soloist` (`~/.local/share/soloist` by default) on Linux.

## Uninstalling

`pulso uninstall` deletes what Pulso and Soloist keep in your user account. It first prints the absolute path of every target and then waits for a typed confirmation: you must type exactly `uninstall`. A bare Enter or any other word answers "Cancelled; nothing was deleted." and exits 1 without deleting anything.

When Soloist is running the command never deletes on its own: it says so and asks `Close it and continue? [y/N]`. Only `y` or `Y` enumerates every process whose image is the managed Soloist binary and asks them all to stop, then waits until none remain; if any is still alive after the wait, the command aborts without deleting anything. It never terminates a process whose image is not Soloist, and it never sends `SIGKILL`; on Windows it uses the platform's process termination.

It removes the Soloist binary Pulso downloaded (`bin/soloist` or `bin/soloist.exe`), the Soloist key and the Client ID from the credential store, the previous `client-id` file, the Spotify session, the preferences and Soloist's data and cache directories, which hold the pairing and its cache.

Each target is reported as `Removed`, `Absent` or `Failed` with the error. A target that is already gone is not a problem: running the command twice finishes well. If one deletion fails, it is reported and the command continues with the rest, but the exit code is 1; it is 0 only when every target was removed or absent.

To change the Soloist key or the Client ID, run `pulso uninstall` and enter them again, because the uninstall removes them from the store. The pairing with Spotify and the Web API authorization cannot be recovered either: after uninstalling you have to repeat both. The command does not delete the Pulso binary: it prints its path so you can delete it yourself, because `go install` owns it.

```sh
bin="$(go env GOBIN)"; [ -n "$bin" ] || bin="$(go env GOPATH)/bin"
rm "$bin/pulso"
```

On Windows the binary is `pulso.exe` in the same folder. If a path does not belong to Pulso or Soloist, is your home directory, the system root or the directory you are working in, the command refuses to delete and exits without touching anything.

## Diagnostics and troubleshooting

`pulso doctor` reports Soloist's daemon, WebSocket and sign-in state without installing or starting anything. Use `pulso doctor --data-dir PATH` when your instance keeps its data elsewhere.

| Symptom | What to check |
| --- | --- |
| The device does not appear in Spotify | Same local network, no VPN or guest isolation; on Windows, check the pairing diagnostics |
| No sound | System audio output; on Linux, PipeWire or PulseAudio |
| The Client ID is requested again | No Client ID is stored; enter a 32-hex Client ID |
| Spotify rejects the redirect URI | It must be exactly `http://127.0.0.1:8888/callback` |
| Port 8888 is busy | Close whatever uses it and retry |
| Authorization error | Revoke the app in Spotify, delete `spotify-session.json` and approve again |
| Soloist exits with code 10 | The build expired after 90 days; the wizard offers an update |
| Empty playlist | Spotify only exposes tracks of playlists you own or collaborate on; you can still play it whole |

## Tests

```sh
go test ./...
go vet ./...
```

Tests use local fixtures and fake transports: no real Spotify requests and no credentials.

## Known limits

- Does not create, rename or delete playlists: it appends the playing track to an existing playlist and removes one occurrence of a track from the open playlist, always where your account can write.
- Does not save tracks without the Web API write permission, and Spotify development mode only allows editing playlists you own or collaborate on.
- Does not work without Spotify Premium.
- Only plays on platforms Spotify ships Soloist for.
- Search returns ten results per page and requires paging.
- The progress bar interpolates between Soloist reports; it can drift by under a second.
- The first pairing requires the official Spotify app once.
- The cover uses the Sixel protocol or the half block: Kitty's and iTerm2's protocols are not used, and a terminal that does not declare Sixel at startup stays on half blocks unless `PULSO_COVER` says otherwise.

## Repository layout

```
cmd/pulso      entry point
internal/app   code and tests
docs           plan, roadmap and UI plan
odd            feature document and its log
```

Contributor and agent rules live in [AGENTS.md](AGENTS.md).

## Uninstalling

`pulso uninstall` deletes what Pulso and Soloist keep in your user account. It first prints the absolute path of every target and then waits for a typed confirmation: you must type exactly `uninstall`. A bare Enter or any other word answers "Cancelled; nothing was deleted." and exits 1 without deleting anything.

When Soloist is running the command never deletes on its own: it says so and asks `Close it and continue? [y/N]`. Only `y` or `Y` enumerates every process whose image is the managed Soloist binary and asks them all to stop, then waits until none remain; if any is still alive after the wait, the command aborts without deleting anything. It never terminates a process whose image is not Soloist, and it never sends `SIGKILL`; on Windows it uses the platform's process termination.

It removes the Soloist binary Pulso downloaded (`bin/soloist` or `bin/soloist.exe`), the Soloist key and the Client ID from the credential store, the previous `client-id` file, the Spotify session, the preferences and Soloist's data and cache directories, which hold the pairing and its cache.

Each target is reported as `Removed`, `Absent` or `Failed` with the error. A target that is already gone is not a problem: running the command twice finishes well. If one deletion fails, it is reported and the command continues with the rest, but the exit code is 1; it is 0 only when every target was removed or absent.

To change the Soloist key or the Client ID, run `pulso uninstall` and enter them again, because the uninstall removes them from the store. The pairing with Spotify and the Web API authorization cannot be recovered either: after uninstalling you have to repeat both. The command does not delete the Pulso binary: it prints its path so you can delete it yourself, because `go install` owns it.

```sh
bin="$(go env GOBIN)"; [ -n "$bin" ] || bin="$(go env GOPATH)/bin"
rm "$bin/pulso"
```

On Windows the binary is `pulso.exe` in the same folder. If a path does not belong to Pulso or Soloist, is your home directory, the system root or the directory you are working in, the command refuses to delete and exits without touching anything.

