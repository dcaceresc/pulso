# Instrucciones de Pulso

Español (predeterminado) · [English](INSTRUCTIONS.en.md)

Esta guía explica cómo instalar, configurar y usar Pulso. La aplicación está pensada para mi flujo personal: escuchar Spotify desde la terminal en Windows y Linux usando el reproductor oficial de Spotify, sin depender de `librespot`.

## Contenido

- [Instalación recomendada](#instalación-recomendada)
- [Primer arranque](#primer-arranque)
- [Emparejar Soloist](#emparejar-soloist)
- [Conectar Spotify para buscar, ver listas y agregar o quitar canciones](#conectar-spotify-para-buscar-ver-listas-y-agregar-o-quitar-canciones)
- [Uso diario](#uso-diario)
- [Atajos](#atajos)
- [Idioma y temas](#idioma-y-temas)
- [Dónde se guardan los datos](#dónde-se-guardan-los-datos)
- [Desinstalar](#desinstalar)
- [Diagnóstico y solución de problemas](#diagnóstico-y-solución-de-problemas)
- [Pruebas](#pruebas)
- [Límites conocidos](#límites-conocidos)
- [Estructura del repositorio](#estructura-del-repositorio)

## Instalación recomendada

Necesitas **Go 1.26.0 o posterior** para instalar Pulso y una cuenta de **Spotify Premium** para usarlo. Ejecuta estos comandos desde cualquier carpeta.

```sh
go install github.com/dcaceresc/pulso/cmd/pulso@latest
pulso
```

Si la terminal no encuentra `pulso`, ejecuta `go env GOBIN`. Si devuelve una ruta, agrega esa carpeta a `PATH`. Si devuelve una línea vacía, ejecuta `go env GOPATH` y agrega la subcarpeta `bin` de la primera ruta. Abre una terminal nueva después del cambio. En Windows, el archivo se llama `pulso.exe`.

Usa `pulso version` para comprobar qué versión estás ejecutando. El binario instalado puede ejecutarse sin Go. Para actualizarlo con `pulso update`, necesitas Go en `PATH` y acceso al servicio de módulos de Go. El comando reemplaza el ejecutable que invocaste y conserva tus preferencias y sesión de Spotify. En Windows guarda el ejecutable anterior con el sufijo `.pulso-old` hasta la siguiente actualización. Si tu versión todavía no tiene `pulso update`, repite el comando de instalación.

## Primer arranque

Abre Pulso con `pulso`. El asistente te muestra la tarea en curso y te pide intervenir cuando hace falta.

1. **Instalar.** Si falta Spotify Soloist, elige **Instalar Soloist** con `Enter` o `Y`. Pulso descarga la compilación oficial en tu carpeta de usuario sin permisos de administrador. Si falla, `r` reintenta la descarga y `c` vuelve a comprobar el estado.
2. **Clave.** Si Pulso necesita arrancar Soloist, reutiliza la clave guardada. Si te pide una, [créala en Spotify y pégala en el asistente](#emparejar-soloist).
3. **Vincular.** Si falta el emparejamiento, [elige el dispositivo desde Spotify](#emparejar-soloist).
4. **Catálogo.** Pulso intenta recuperar la sesión de Spotify. Si necesita una nueva aprobación, sigue los pasos para [conectar el catálogo](#conectar-spotify-para-buscar-ver-listas-y-agregar-o-quitar-canciones). El reproductor se abre automáticamente cuando termina la configuración.

Pulsa `Esc` o `Ctrl+C` para salir del asistente. Si el enlace de descarga manual queda oculto, amplía la terminal.

## Emparejar Soloist

1. Si el asistente pide una clave, créala en el [panel de Spotify para desarrolladores](https://developer.spotify.com/dashboard/soloist), pégala en Pulso y pulsa `Enter`. La clave empieza por `spak_` y es personal.
2. Conecta el teléfono y el equipo a la misma red local. Desde la app de Spotify en el teléfono, reproduce algo, abre el selector de dispositivos y elige el nombre que muestra Pulso.
3. Tras conectarse, Pulso pasa al catálogo. Si quieres comprobar el estado de inmediato, pulsa `Enter` en el paso de emparejamiento.

Cuando Pulso inicia Soloist, el dispositivo suele llamarse `pulso-<equipo>` o **Pulso**. Si Soloist ya estaba abierto, conserva su nombre. Si el asistente muestra «Nombre del dispositivo: desconocido», busca la entrada de Soloist en el selector de Spotify.

Pulso guarda la clave después de arrancar Soloist con ella. Si el guardado falla, el asistente te avisa y tendrás que ingresarla de nuevo cuando Pulso necesite arrancar Soloist. Si escribiste mal la clave y el emparejamiento no avanza, pulsa `b`, corrígela y vuelve a enviarla.

### Diagnóstico del emparejamiento

Si Spotify no muestra el dispositivo, revisa que el teléfono y el equipo estén en la misma red y que la red de invitados, el aislamiento de clientes o una VPN no bloqueen el descubrimiento.

El asistente revisa la dirección local, las interfaces que pueden competir con ella y el cortafuegos. `● OK` indica que no encontró nada que revisar, `● Revisar` señala un posible problema y `● Bloqueado` indica un bloqueo identificado. Soloist anuncia una dirección al arrancar. Si elige la de un puente de contenedores o una VPN, desconecta esa interfaz, reinicia Soloist y empareja antes de volver a conectarla.

Cuando aparezca `d`, pulsa esa tecla para ver los hallazgos y los comandos propuestos. Si aparece `a`, pulsa una vez para revisar la confirmación y otra para aplicar las reglas. Amplía la terminal si el detalle no cabe completo. `Enter` vuelve al emparejamiento y `Esc` sale de Pulso.

El puerto TCP de Soloist cambia entre arranques. Si necesitas una regla manual, limita el acceso a tu red local. En Windows, «No verificado» indica que el diagnóstico no pudo confirmar el estado del acceso entrante.

### Reglas manuales de cortafuegos

Sustituye `192.168.1.0/24` por el prefijo de tu red local. Para firewalld y nftables, donde el asistente no propone comandos, se indican equivalentes manuales.

**ufw (Debian, Ubuntu):** la regla de descubrimiento ya viene en `before.rules` por defecto (`5353/udp` hacia `224.0.0.251`), así que lo que suele faltar es el tráfico desde la red local:

```sh
sudo ufw allow from 192.168.1.0/24
```

**firewalld (Fedora, RHEL):**

```sh
sudo firewall-cmd --permanent --add-service=mdns
sudo firewall-cmd --permanent --add-rich-rule='rule family="ipv4" source address="192.168.1.0/24" accept'
sudo firewall-cmd --reload
```

Si tu versión de firewalld no trae el servicio `mdns`, sustituye la primera línea por `sudo firewall-cmd --permanent --add-port=5353/udp`.

**nftables:**

```sh
sudo nft add rule inet filter input udp dport 5353 accept
sudo nft add rule inet filter input ip saddr 192.168.1.0/24 accept
```

Estas dos reglas se pierden al reiniciar: escríbelas en `/etc/nftables.conf` y recarga con `sudo nft -f /etc/nftables.conf`. El nombre de la tabla y de la cadena depende de tu configuración; usa los de tu cadena de entrada.

**Firewall de Windows Defender:** el asistente no ofrece cambios de reglas. Una excepción no corrige una política que ignora los permisos entrantes. Si hay un bloqueo confirmado y el dispositivo no aparece en Spotify, revisa la política del perfil LAN con quien administre el equipo. Si el emparejamiento funciona, no cambies el firewall por un estado «No verificado».

## Conectar Spotify para buscar, ver listas y agregar o quitar canciones

El catálogo usa la **Spotify Web API** para la búsqueda, la biblioteca y las listas. El asistente necesita una sesión autorizada para completar la configuración.

1. Crea una app en el [panel de Spotify para desarrolladores](https://developer.spotify.com/dashboard) y copia su **Client ID** de 32 caracteres hexadecimales.
2. En la configuración de la app, agrega exactamente `http://127.0.0.1:8888/callback` como URI de redirección.
3. Escribe el Client ID en Pulso y pulsa `Enter`. Si ya aparece un ID, pulsa `Enter` para usarlo o `e` para editarlo. También puedes proporcionarlo con `PULSO_SPOTIFY_CLIENT_ID` antes de abrir Pulso.
4. Aprueba el acceso en el navegador. Si no se abre, usa el enlace que muestra Pulso. Amplía la terminal si el enlace no cabe completo. Si el puerto 8888 está ocupado, libera el puerto antes de reintentar.

Mientras la aprobación está pendiente, puedes pulsar `e` para cambiar el Client ID o `Esc` para salir. Si el intento falla, pulsa `Enter` para reintentarlo desde el mismo paso.

Pulso guarda y renueva la sesión. Puede volver a pedir aprobación si pierde el acceso o si faltan permisos en una sesión anterior. Una vez en el reproductor, los controles y el audio usan Soloist y pueden seguir funcionando si falla el catálogo.

## Uso diario

- **[1] Búsqueda.** Escribe el nombre de una canción y pulsa `Enter`. Usa `↑` y `↓` para recorrer los resultados. Pulso carga más cuando intentas avanzar más allá del último resultado.
- **[2] Biblioteca.** Abre Álbumes, Artistas que sigo, Canciones que me gustan, Descubrir, Pódcasts o Reproducidos recientemente. Las secciones se ordenan según el idioma activo.
- **[3] Listas de reproducción.** Elige una lista y pulsa `Enter` para abrirla. Si Spotify restringe el acceso a sus canciones, puedes reproducir la lista completa.
- **[4] Contenido.** Muestra la sección, la lista, los resultados de búsqueda o la cola activa. Pulsa `c` para volver a la cola.
- **Reproducción.** Muestra el estado, los modos y el volumen. Toma el foco al usar un control de reproducción. Los avisos breves aparecen arriba a la derecha.

Las listas y sus canciones se muestran en cuanto llega la primera página. Pulso carga las siguientes en segundo plano, hasta 50 elementos por petición.

| Tamaño | Qué se ve | Reproductor | Carátula |
| --- | --- | --- | --- |
| ancho ≥ 60 y alto ≥ 22 | cinco cajas con foco visible | 4 filas interiores | sí (7×4) |
| ancho ≥ 80 y alto ≥ 20 y alto ≤ 21 | una fila con la biblioteca encima de la tabla (respaldo clásico) | 5 filas interiores | sí (7×4) |
| ancho ≥ 40 y alto ≥ 12 fuera de las filas anteriores | la fila de la biblioteca y el reproductor, y la tabla cuando el alto deja filas para su encabezado | 6 filas interiores a 40×12 | no |
| ancho < 40 o alto < 12 | un mensaje con el tamaño mínimo, sin marco | — | — |

En la vista guiada, la carátula ocupa siete columnas por cuatro filas. En la vista clásica, la banda resuelta decide el tamaño disponible. Las bandas amplia y media usan doce columnas por seis filas y la compacta usa siete columnas por cuatro filas. La banda mínima no gasta ninguna columna en la carátula. Consulta las capturas en el [plan de interfaz](docs/UI-PLAN.md).

Pulso muestra las iniciales mientras carga la carátula. Prefiere el protocolo gráfico Kitty, usa Sixel si el terminal lo anuncia y Kitty no responde, y recurre a bloques de color si no hay un modo gráfico disponible. Puedes elegir el modo al arrancar con `PULSO_COVER=kitty`, `PULSO_COVER=sixel` o `PULSO_COVER=blocks`.

Al cerrar Pulso, la reproducción se pausa. Soloist sigue en segundo plano y conserva el emparejamiento.

## Atajos

Pulsa `?` para consultar los atajos en el reproductor. Pulsa `?` o `Esc` para cerrar la ayuda y volver a la zona anterior.

| Ámbito | Tecla | Acción |
| --- | --- | --- |
| Global | `q` / `Ctrl+C` | Salir |
| Global | `Space` | Reproducir o pausar |
| Global | `n` / `b` | Pista siguiente o anterior |
| Global | `+` / `-` | Volumen |
| Global | `←` / `→` | Retroceder o avanzar 10 segundos |
| Global | `r` | Repetir: apagado, lista, pista |
| Global | `d` | Descubrir canciones parecidas a la que suena |
| Global | `,` | Abrir Configuración |
| Global | `?` | Abrir la ayuda |
| Global | `Esc` | Volver a la tabla o cancelar lo enfocado |
| Caja | `1` / `/` | Búsqueda |
| Caja | `2` | Biblioteca |
| Caja | `3` | Listas de reproducción |
| Caja | `4` | Contenido |
| Contenido | `c` | Volver a la cola |
| Biblioteca y listas | `j` / `k`, `Enter` | Mover el cursor, abrir la selección |
| Listas de reproducción | `s` | Reproducir en aleatorio la lista seleccionada |
| Tabla | `j` / `k`, `Enter` | Mover el cursor, activar la fila |
| Tabla | `a` / `x` | Guardar la canción que suena o quitar la seleccionada |

Las flechas `↑` y `↓` mueven el cursor igual que `j` y `k`. En **Contenido**, `Enter` reproduce el resultado de búsqueda seleccionado. Dentro de una lista abierta, `Enter` en una canción inicia la lista completa y conserva su contexto para avanzar o retroceder entre canciones.

Con el campo de búsqueda activo, las letras, los números y los signos se escriben como texto. `Esc` vuelve a **Contenido** y `Ctrl+C` cierra Pulso.

Con una lista seleccionada en **Listas de reproducción**, `s` inicia esa lista y activa el aleatorio cuando Soloist confirma el contexto. La primera canción puede empezar antes de que se active. En el resto del reproductor, `s` alterna el aleatorio de lo que ya está sonando. Si Autoplay está habilitado, Spotify decide qué sigue al terminar una lista.

`d` inicia una canción parecida a la que suena. Si tu app de Spotify carece de acceso a recomendaciones o no hay una canción en reproducción, Pulso muestra un aviso.

### Agregar y quitar canciones

- **Agregar con `a`.** Mientras suena una canción, elige una lista con `↑`, `↓`, `j` o `k` y guarda con `Enter`. Pulso confirma el guardado cuando Spotify lo acepta.
- **Quitar con `x`.** Abre una lista editable, marca una canción y confirma con `Enter`. Pulso quita una sola aparición y actualiza la lista. Si Spotify indica que la lista cambió, Pulso la recarga y pide confirmar otra vez. Fuera de una lista editable con una canción marcada, `x` muestra un aviso.
- `Esc` cancela el selector o la confirmación. En la vista guiada, amplía la terminal si no cabe la confirmación completa y vuelve a pulsar `x`. Si cambias el tamaño de la terminal mientras confirmas, vuelve a abrir la confirmación.

Si falta el permiso de escritura, Pulso ofrece autorizar de nuevo en el navegador. Si lo apruebas, reintenta la operación una vez.

## Idioma y temas

Pulso se inicia en español cuando todavía no hay un idioma guardado. Desde el asistente o el reproductor, pulsa `,` para abrir **Configuración**. En el campo de búsqueda, la coma se escribe como texto.

Usa `↑` y `↓` en el menú para elegir **Idioma** o **Tema**. Entra con `Enter` o `→`, y usa `↑` y `↓` para seleccionar una opción. Pulsa `Enter` o `Espacio` para aplicarla y guardarla. `Esc` o `←` vuelven al menú. Pulsa `Esc` en el menú para cerrar Configuración. Puedes elegir entre español e inglés y entre los temas estándar, oscuro y claro.

## Dónde se guardan los datos

Pulso guarda su configuración en `%APPDATA%\pulso` en Windows y en `$XDG_CONFIG_HOME/pulso` en Linux, con `~/.config/pulso` como ruta predeterminada.

| Archivo | Contenido |
| --- | --- |
| `spotify-session.json` | Sesión autorizada de Spotify y su caducidad |
| `preferences.json` | Idioma y tema |
| `bin/soloist.exe` o `bin/soloist` | Copia de Soloist descargada por Pulso |
| `client-id` | Archivo anterior del Client ID, que Pulso elimina tras migrarlo al almacén de credenciales |

En Windows, la clave de Soloist y el Client ID se guardan en el **Administrador de credenciales** como `pulso:soloist-key` y `pulso:spotify-client-id`. En Linux se guardan como archivos `soloist-key` y `spotify-client-id` en la carpeta de configuración, con permisos `0600`.

Soloist guarda el emparejamiento en `%LOCALAPPDATA%\soloist\data` en Windows. En Linux usa `$STATE_DIRECTORY` si está definido, o `$XDG_DATA_HOME/soloist`, con `~/.local/share/soloist` como ruta predeterminada.

## Desinstalar

Ejecuta `pulso uninstall` para quitar el ejecutable de Pulso que invocaste, el Soloist instalado por Pulso, las credenciales, las preferencias, la sesión de Spotify y los datos y la caché de Soloist. Cualquier otra copia del ejecutable de Pulso sigue disponible.

1. Revisa las rutas y credenciales que muestra el comando. Para continuar, escribe `uninstall` y pulsa `Enter`.
2. Si Soloist está en ejecución, responde `y` a `Close it and continue? [y/N]` para permitir que el comando lo cierre. Si Soloist sigue activo, la desinstalación se detiene antes del borrado.
3. Revisa el resultado de cada objetivo. `Removed` indica que se eliminó, `Absent` que ya no estaba y `Failed` que hubo un error. Si falla la limpieza, Pulso conserva su ejecutable para que puedas reintentar.

Para volver a usar Pulso, sigue la [instalación recomendada](#instalación-recomendada) y repite el emparejamiento y la autorización de Spotify.

## Diagnóstico y solución de problemas

`pulso doctor` informa el estado del demonio de Soloist, su WebSocket y el inicio de sesión, sin instalar ni arrancar nada. Usa `pulso doctor --data-dir RUTA` si tu instancia guarda los datos en otro sitio.

| Síntoma | Qué revisar |
| --- | --- |
| El dispositivo no aparece en Spotify | Consulta el [diagnóstico del emparejamiento](#diagnóstico-del-emparejamiento) |
| No hay sonido | Revisa la salida de audio del sistema, incluido PipeWire o PulseAudio en Linux |
| Pulso vuelve a pedir el Client ID, Spotify rechaza la URI o el puerto 8888 está ocupado | Revisa cómo [conectar el catálogo](#conectar-spotify-para-buscar-ver-listas-y-agregar-o-quitar-canciones) |
| Pulso no puede recuperar la autorización | Intenta aprobar el acceso otra vez. La [sección de datos](#dónde-se-guardan-los-datos) indica dónde está el archivo de sesión si necesitas borrarlo para empezar de nuevo |
| Soloist sale con código 10 | La compilación caducó. Sigue la indicación del asistente para actualizar Soloist |
| Una lista aparece sin canciones | Revisa los [límites de acceso a listas](#límites-conocidos) |

## Pruebas

```sh
go test ./...
go vet ./...
```

Las pruebas usan servidores y transportes locales simulados: no hacen peticiones reales a Spotify ni necesitan credenciales.

## Límites conocidos

- Puedes editar listas existentes donde tu cuenta tenga permiso de escritura. La creación, el cambio de nombre y el borrado de listas se hacen en Spotify.
- En modo de desarrollo, Spotify entrega las canciones de listas propias o colaborativas. Pulso puede reproducir una lista completa aunque Spotify no le entregue sus canciones.
- La búsqueda carga hasta diez resultados por página.
- Pulso estima el progreso entre informes de Soloist. El tiempo mostrado puede desviarse menos de un segundo.

Consulta los [requisitos de instalación](#instalación-recomendada) y las [plataformas](README.md#plataformas).

## Estructura del repositorio

```text
cmd/pulso   punto de entrada
internal    aplicación, configuración, integraciones, interfaz y pruebas
docs        plan, hoja de ruta y plan de interfaz
odd         documentos de funcionalidad y su registro
```

Las reglas para colaboradores están en [AGENTS.md](AGENTS.md).
