# Guardar la clave de Soloist con consentimiento explícito

Feature: persistir la clave de Spotify Soloist en un almacén seguro del sistema, solo después de que el usuario lo autorice, para que Pulso no la vuelva a pedir en cada arranque.
Estado: en curso. Ramas: `feat/soloist-key-store`.

## Specs

S1. Pulso no crea ni automatiza la clave de Soloist: no navega `developer.spotify.com/dashboard/soloist`, no reutiliza la sesión del panel y no envía credenciales a ese panel. La clave se sigue generando a mano en el panel oficial. (Investigación: no existe API pública y los términos del desarrollador prohíben el acceso automatizado.)

S2. Solo después de que la clave arranca Soloist, Pulso pregunta si guardarla. Sin respuesta afirmativa no se guarda nada.

S3. Textos visibles, inglés y español:
   - EN: "Save this key so Pulso stops asking for it?" / ES: "¿Guardo la clave para no volver a pedirla?"
   - EN: "Enter: save | n: do not save" / ES: "Enter: guardar | n: no guardar"
   - EN: "Key saved. Pulso will reuse it on the next start." / ES: "Clave guardada. Pulso la reutilizará en el próximo arranque."
   - EN: "Key not saved. Delete the stored key and reach Spotify to revoke it." / ES: "Clave no guardada. Borrá la guardada y revocá la clave en Spotify."

S4. Almacenamiento por sistema operativo, sin dependencias nuevas:
   - Windows: Administrador de credenciales de Windows (credencial genérica, visible en "Credenciales de Windows"), vía `advapi32.dll` `CredWriteW`/`CredReadW`/`CredDeleteW` con `TargetName` = `pulso:soloist-key` y `UserName` = `pulso`. DPAPI de usuario es el cifrado de fondo del vault; no se usa un archivo propio.
   - Linux y demás Unix: archivo `0600` en el directorio de configuración de usuario de Pulso (`os.UserConfigDir()/pulso/soloist-key`).
   - La clave debe quedar verificable: `cmdkey /list` (Windows) o `ls -l` del archivo (Unix) tienen que mostrarla tras aceptar guardarla.

S4b. Pulso no automatiza la creación de la clave bajo ninguna forma (ver S1). Si la clave guardada falta, se pide como hoy.

S5. Reutilización: cuando Soloist necesita clave y hay una guardada, Pulso arranca con ella sin pedirla. Cuando no hay ninguna, el flujo es el actual (pedirla). Si el usuario rechaza guardar y había una guardada, se borra.

S6. La clave nunca aparece en logs, mensajes de error, ayuda ni salida de `pulso doctor`, y no se agrega ninguna opción nueva a los comandos existentes. La clave solo viaja a `soloist --api-key`.

S7. Al pegar una clave que no empieza con `spak_`, Pulso avisa antes de arrancar el daemon y no la guarda.

## Tasks

- T1 — `internal/secret`: `Save`, `Load`, `Delete` con DPAPI (Windows) y archivo `0600` (Unix), más pruebas de ida y vuelta, permisos y borrado. Specs: S4, S6.
- T2 — Cableado en `internal/app/setup_service.go`: inyección del almacén, carga antes de arrancar y borrado al rechazar. Specs: S5, S6.
- T3 — `internal/ui/setup.go`: fase de consentimiento posterior al arranque, aviso de formato `spak_` y textos bilingües. Specs: S2, S3, S7.
- T4 — Documentación en `INSTRUCTIONS.md`, `INSTRUCTIONS.en.md`, `README.md` y `README.en.md`. Specs: S1, S4, S5.
- T5 — Verificación: `go build ./...`, `go vet ./...`, `go test ./internal/secret ./internal/app ./internal/ui`, y prueba manual del flujo de consentimiento. Specs: todas.

## Log

L1 (pedido del usuario, literal): "quiero que hagas una investigacion si spotify tiene una api para poder crear la key de soloist o la key de desarrollador para que el usuario no tenga que hacerlo sino el propio pulso pueda acceder pero pidiendo permiso al usuario antes"

L2 (decisión del usuario, literal): "Guardar la clave cifrada con permiso previo"

L3 (hallazgos de la investigación, evidencia):
- `https://developer.spotify.com/documentation/soloist/concepts/authentication`: "Generate a key from Spotify Soloist API Key. The account that generates the key must have Spotify Premium." / "Do not share it with other users, publish it, embed it in client-side applications, or include it in distributed scripts."
- `https://developer.spotify.com/documentation/soloist/tutorials/getting-started`: la única vía documentada es entrar al panel, aceptar términos y pulsar "Generate an API key".
- `https://developer.spotify.com/terms`, "Improper use": "using any robot, spider, site search/retrieval application, or other tool to retrieve, duplicate, or index any portion of the Spotify Service".
- Proyectos de terceros revisados (ioBroker spotify-connect, omarchy-spotify, kodi-soloist, spotify-soloist-tools) implementan exactamente lo mismo: el usuario pega la clave. Ninguno la automatiza.
- Código actual: la clave se pide en el asistente (`internal/ui/setup.go:750-768`), se valida solo como no vacía (`:764`) y no se persiste; `localSetup.start` la pasa como `--api-key` (`internal/app/setup_service.go:275`).

L4 (consecuencia de diseño): como la clave no se guardaba, cada arranque con Soloist detenido vuelve a pedirla y un daemon nuevo sin sesión emparejada puede anunciarse como un dispositivo más en el selector de Spotify. Persistir la clave con consentimiento ataca la fricción real; cambiar la creación de la clave no es posible.

L5 (corrección del dueño, literal): "no estan guardando la key en las credenciales de windows no veo la key de pulso". S4 pasa de un archivo DPAPI propio a una credencial genérica del Administrador de credenciales de Windows, que es donde el usuario la espera ver.

L6 (verificación reclamada en L5, evidencia documental): el índice completo de la documentación de Soloist (`/documentation/soloist`) lista overview, authentication, basic-integration, downloads-and-updates, features y reference (CLI, WebSocket API, `soloist ctl`). No existe ninguna página, endpoint ni scope para emitir o administrar la clave por API; los 40 issues abiertos de `spotify/soloist` no incluyen ningún pedido resuelto de emisión programática. Conclusión: la clave se crea a mano en `/dashboard/soloist` y nada más.
