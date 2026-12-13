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
- [Uninstalling](#uninstalling)
- [Diagnostics and troubleshooting](#diagnostics-and-troubleshooting)
- [Tests](#tests)
- [Known limits](#known-limits)
- [Repository layout](#repository-layout)

## Recommended install

You need **Go 1.26.0 or later** to install Pulso and a **Spotify Premium** account to use it. Run these commands from any directory.

```sh
go install github.com/dcaceresc/pulso/cmd/pulso@latest
pulso
```

If the terminal cannot find `pulso`, run `go env GOBIN`. If it prints a path, add that directory to `PATH`. If it prints an empty line, run `go env GOPATH` and add the `bin` subdirectory of the first path instead. Open a new terminal after the change. On Windows the executable is named `pulso.exe`.

Run `pulso version` to check which version you are running. The installed executable can run without Go. To update it with `pulso update`, you need Go in `PATH` and access to the Go module service. The command replaces the executable you invoked and keeps your preferences and Spotify session. On Windows it keeps the previous executable with the `.pulso-old` suffix until the next update. If your version predates `pulso update`, run the install command again.

## First launch

Run `pulso`. The wizard shows the current task and prompts you when it needs your input.

1. **Install.** If Spotify Soloist is missing, select **Install Soloist** with `Enter` or `Y`. Pulso downloads the official build into your user directory without administrator privileges. If installation fails, press `r` to retry the download or `c` to check the status again.
2. **Key.** If Pulso needs to start Soloist, it reuses the saved key. If prompted for one, [create it in Spotify and paste it into the wizard](#pairing-soloist).
3. **Pair.** If pairing is required, [select the device in Spotify](#pairing-soloist).
4. **Catalog.** Pulso tries to restore your Spotify session. If it needs a new approval, follow the steps to [connect the catalog](#connecting-spotify-for-search-playlist-listing-and-adding-or-removing-tracks). The player opens automatically when setup is complete.

Press `Esc` or `Ctrl+C` to exit the wizard. If the manual download link is hidden, enlarge the terminal.

## Pairing Soloist

1. If the wizard asks for a key, create it in the [Spotify developer dashboard](https://developer.spotify.com/dashboard/soloist), paste it into Pulso and press `Enter`. The key starts with `spak_` and is personal.
2. Connect your phone and computer to the same local network. In the Spotify app on your phone, play something, open the device picker and select the name shown by Pulso.
3. Once connected, Pulso moves on to the catalog. To check the connection immediately, press `Enter` on the pairing screen.

When Pulso starts Soloist, the device is usually called `pulso-<host>` or **Pulso**. If Soloist was already running, it keeps its name. If the wizard says “Device name: unknown,” look for the Soloist entry in Spotify's device picker.

Pulso saves the key after using it to start Soloist. If saving fails, the wizard tells you, and you will need to enter the key again the next time Pulso starts Soloist. If you mistyped the key and pairing does not advance, press `b`, correct it and submit it again.

### Pairing diagnostics

If Spotify does not show the device, check that the phone and computer are on the same network and that guest Wi-Fi, client isolation or a VPN is not blocking discovery.

The wizard checks the local address, interfaces that might compete with it and the firewall. `● OK` means it found nothing to review, `● Review` flags a possible problem and `● Blocked` indicates a confirmed block. Soloist advertises one address at startup. If it picks a container bridge or a VPN address, disconnect that interface, restart Soloist and pair before reconnecting it.

When `d` appears, press it to see the findings and proposed commands. If `a` appears, press it once to review the confirmation and again to apply the rules. Enlarge the terminal if the details do not fit in full. `Enter` returns to pairing and `Esc` quits Pulso.

Soloist's TCP port changes between launches. If you need a manual rule, limit access to your local network. On Windows, “Not verified” means the diagnostic could not confirm the inbound access status.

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

The catalog uses the **Spotify Web API** for search, the library and playlists. The wizard needs an authorized session to complete setup.

1. Create an app in the [Spotify developer dashboard](https://developer.spotify.com/dashboard) and copy its 32-character hexadecimal **Client ID**.
2. In the app settings, add exactly `http://127.0.0.1:8888/callback` as a redirect URI.
3. Enter the Client ID in Pulso and press `Enter`. If an ID is already shown, press `Enter` to use it or `e` to edit it. You can also set `PULSO_SPOTIFY_CLIENT_ID` before starting Pulso.
4. Approve access in your browser. If it does not open, use the link shown in Pulso. Enlarge the terminal if the full link does not fit. If port 8888 is busy, free it before retrying.

While approval is pending, you can press `e` to change the Client ID or `Esc` to quit. If the attempt fails, press `Enter` to retry from the same step.

Pulso saves and refreshes your session. It may ask for approval again if it loses access or if an older session lacks permissions. Once the player is open, playback and its controls use Soloist and can keep working if the catalog fails.

## Daily use

- **[1] Search.** Enter a track name and press `Enter`. Use `↑` and `↓` to browse the results. Pulso loads more when you move past the end.
- **[2] Library.** Open Albums, Discover, Followed artists, Liked songs, Podcasts or Recently played. Sections are sorted by the active language.
- **[3] Playlists.** Select a playlist and press `Enter` to open it. If Spotify restricts access to its tracks, you can still play the whole playlist.
- **[4] Content.** Shows the current section, playlist, search results or queue. Press `c` to return to the queue.
- **Playback.** Shows status, modes and volume. It gains focus when you use a playback control. Brief notifications appear in the upper right.

Playlists and their tracks appear as soon as the first page arrives. Pulso loads the following pages in the background, up to 50 items per request.

| Size | What you see | Player | Cover |
| --- | --- | --- | --- |
| width ≥ 60 and height ≥ 22 | five panels with visible focus | 4 interior rows | yes (7×4) |
| width ≥ 80 and height ≥ 20 and height ≤ 21 | one library row above the table (classic fallback) | 5 interior rows | yes (7×4) |
| width ≥ 40 and height ≥ 12 outside the rows above | the library row and the player, and the table when the height leaves rows for its header | 6 interior rows at 40×12 | no |
| width < 40 or height < 12 | one message with the minimum size, no frame | — | — |

The guided view uses a cover slot of seven columns by four rows. In the classic view, the resolved band decides the size. The wide and medium bands use twelve columns by six rows, and the compact band uses seven columns by four rows. The minimum band spends none of its columns on artwork. See the [UI plan](docs/UI-PLAN.md) for screenshots and layout details.

Pulso shows initials while it loads the cover. It prefers the Kitty graphics protocol, uses Sixel when the terminal advertises it and Kitty does not respond, and falls back to colored blocks if neither graphics mode is available. Choose a mode explicitly with `PULSO_COVER=kitty`, `PULSO_COVER=sixel` or `PULSO_COVER=blocks`.

Quitting Pulso pauses playback. Soloist keeps running in the background and retains its pairing.

## Shortcuts

Press `?` in the player to see the shortcuts. Press `?` or `Esc` to close help and return to the previous panel.

| Scope | Key | Action |
| --- | --- | --- |
| Global | `q` / `Ctrl+C` | Quit |
| Global | `Space` | Play or pause |
| Global | `n` / `b` | Next or previous track |
| Global | `+` / `-` | Volume |
| Global | `←` / `→` | Seek back or forward 10 seconds |
| Global | `r` | Repeat: off, context, track |
| Global | `d` | Discover songs similar to the playing track |
| Global | `,` | Open Settings |
| Global | `?` | Open help |
| Global | `Esc` | Back to the table or cancel what has the focus |
| Panel | `1` / `/` | Search |
| Panel | `2` | Library |
| Panel | `3` | Playlists |
| Panel | `4` | Content |
| Content | `c` | Return to the queue |
| Library and Playlists | `j` / `k`, `Enter` | Move the cursor, open the selection |
| Playlists | `s` | Play the selected playlist on shuffle |
| Table | `j` / `k`, `Enter` | Move the cursor, activate the row |
| Table | `a` / `x` | Save the playing track or remove the selected one |

The `↑` and `↓` arrow keys move the cursor just like `j` and `k`. In **Content**, `Enter` plays the selected search result. On a track in an open playlist, `Enter` starts the whole playlist and keeps its context for skipping between tracks.

While the search field is active, letters, numbers and punctuation are entered as text. `Esc` returns to **Content**, and `Ctrl+C` quits Pulso.

With a playlist selected in **Playlists**, `s` starts that playlist and enables shuffle once Soloist confirms the context. The first track may start before shuffle takes effect. Elsewhere in the player, `s` toggles shuffle for the current playback. If Autoplay is enabled, Spotify decides what plays after a playlist ends.

`d` starts a track similar to the one playing. If your Spotify app lacks access to recommendations or no track is playing, Pulso shows a notice.

### Adding and removing tracks

- **Add with `a`.** While a track plays, select a playlist with `↑`, `↓`, `j` or `k`, then press `Enter` to save it. Pulso confirms the change when Spotify accepts it.
- **Remove with `x`.** Open an editable playlist, highlight a track and press `Enter` to confirm. Pulso removes one occurrence and refreshes the playlist. If Spotify reports that the playlist changed, Pulso reloads it and asks you to confirm again. If there is no selected track in an editable playlist, `x` shows a notice.
- `Esc` cancels the chooser or confirmation. In the guided view, enlarge the terminal if the full confirmation does not fit, then press `x` again. If you resize the terminal during confirmation, reopen the confirmation before proceeding.

If write permission is missing, Pulso offers to authorize again in the browser. If you approve, Pulso retries the operation once.

## Language and themes

Pulso starts in Spanish when no language preference is saved. Press `,` from the wizard or the player to open **Settings**. In the search field, the comma is entered as text.

Use `↑` and `↓` in the menu to choose **Language** or **Theme**. Press `Enter` or `→` to open it, then use `↑` and `↓` to select an option. Press `Enter` or `Space` to apply and save it. Press `Esc` or `←` to return to the menu, then `Esc` to close Settings. Choose Spanish or English and the standard, dark or light theme.

## Where data lives

Pulso stores configuration in `%APPDATA%\pulso` on Windows and `$XDG_CONFIG_HOME/pulso` on Linux, where the default is `~/.config/pulso`.

| File | Contents |
| --- | --- |
| `spotify-session.json` | Authorized Spotify session and expiry |
| `preferences.json` | Language and theme |
| `bin/soloist.exe` or `bin/soloist` | Soloist copy downloaded by Pulso |
| `client-id` | Previous Client ID file, removed after Pulso migrates it to the credential store |

On Windows, the Soloist key and Client ID are stored in **Credential Manager** as `pulso:soloist-key` and `pulso:spotify-client-id`. On Linux they are stored as `soloist-key` and `spotify-client-id` files in the configuration directory, with `0600` permissions.

Soloist stores pairing data in `%LOCALAPPDATA%\soloist\data` on Windows. On Linux it uses `$STATE_DIRECTORY` when set, or `$XDG_DATA_HOME/soloist`, where the default is `~/.local/share/soloist`.

## Uninstalling

Run `pulso uninstall` to remove the Pulso executable you invoked, the Soloist copy installed by Pulso, credentials, preferences, the Spotify session, and Soloist data and cache. Any other copy of the Pulso executable remains available.

1. Review the paths and credentials listed by the command. To proceed, type `uninstall` and press `Enter`.
2. If Soloist is running, answer `y` to `Close it and continue? [y/N]` to let the command stop it. If Soloist stays running, the command stops before deleting anything.
3. Check the result for each target. `Removed` means it was deleted, `Absent` means it was already missing, and `Failed` means an error occurred. If cleanup fails, Pulso keeps its executable so you can retry.

To use Pulso again, follow the [recommended installation](#recommended-install) and repeat Spotify pairing and authorization.

## Diagnostics and troubleshooting

`pulso doctor` reports Soloist's daemon, WebSocket and sign-in state without installing or starting anything. Use `pulso doctor --data-dir PATH` when your instance keeps its data elsewhere.

| Symptom | What to check |
| --- | --- |
| The device does not appear in Spotify | See [pairing diagnostics](#pairing-diagnostics) |
| No sound | Check the system audio output, including PipeWire or PulseAudio on Linux |
| Pulso asks for the Client ID again, Spotify rejects the URI, or port 8888 is busy | Review how to [connect the catalog](#connecting-spotify-for-search-playlist-listing-and-adding-or-removing-tracks) |
| Pulso cannot restore authorization | Try approving access again. See [where data lives](#where-data-lives) if you need to remove the session file to start over |
| Soloist exits with code 10 | The build expired. Follow the wizard's instructions to update Soloist |
| A playlist shows no tracks | See [playlist access limits](#known-limits) |

## Tests

```sh
go test ./...
go vet ./...
```

Tests use local fixtures and fake transports: no real Spotify requests and no credentials.

## Known limits

- You can edit existing playlists where your account has write access. Use Spotify to create, rename or delete playlists.
- In development mode, Spotify exposes tracks from playlists you own or collaborate on. Pulso can play a whole playlist even if Spotify does not expose its tracks.
- Search loads up to ten results per page.
- Pulso estimates progress between Soloist reports. The displayed time can drift by less than a second.

See the [installation requirements](#recommended-install) and [platforms](README.en.md#platforms).

## Repository layout

```text
cmd/pulso   entry point
internal    application, configuration, integrations, UI and tests
docs        plan, roadmap and UI plan
odd         feature documents and their logs
```

Contributor rules are in [AGENTS.md](AGENTS.md).
