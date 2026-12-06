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
- [Diagnóstico y solución de problemas](#diagnóstico-y-solución-de-problemas)
- [Pruebas](#pruebas)
- [Límites conocidos](#límites-conocidos)
- [Estructura del repositorio](#estructura-del-repositorio)

## Instalación recomendada

Instala Pulso una vez desde la raíz del repositorio y ejecútalo después desde cualquier carpeta:

```sh
go install ./cmd/pulso
pulso
```

Go 1.22 o posterior solo es necesario para compilar. El binario instalado no necesita Go. La reproducción la hace **Spotify Soloist**, que pulso descarga e instala en tu carpeta de usuario si falta; no requiere permisos de administrador ni modifica `PATH`.

La versión instalada con `go install` no se actualiza sola: repite el comando cuando el repositorio cambie.

## Primer arranque

Al ejecutar `pulso` sin argumentos aparece un inicio breve a pantalla completa. Comprueba en este orden:

1. Si Soloist está instalado y responde en su WebSocket local.
2. Si falta, explica para qué lo necesita, que la compilación es oficial de Spotify y en qué ruta de tu usuario la instalará. Nada se descarga sin que lo pidas: elige **Instalar Soloist** con `Enter` o `Y`. Si la instalación falla, la pantalla mantiene el motivo: `r` reintenta la instalación y `c` vuelve a comprobar. `Enter` y `Y` no repiten la descarga tras un fallo. Las instrucciones manuales y el enlace oficial de descargas aparecen cuando caben, sin recortes.
3. Si Soloist está instalado pero detenido, pide la clave de Soloist para arrancarlo. Cuando la clave arranca Soloist, se guarda automáticamente en el almacén del sistema y se reutiliza en los siguientes arranques; si el guardado falla, la pantalla de emparejamiento lo avisa y la próxima vez tendrás que escribirla de nuevo.
4. Si la sesión de Spotify está guardada y vigente, entra directo al reproductor.
5. Si no hay una sesión guardada, ofrece conectar el catálogo de Spotify para buscar, ver listas y agregar o quitar canciones. Es opcional: la reproducción ya funciona, y `F4: continuar sin el catálogo` sale del paso desde su primera pantalla, también cuando ya hay un Client ID guardado. Enter con el campo vacío reutiliza el Client ID guardado, como hasta ahora.

Durante las comprobaciones automáticas solo se muestran PULSO en grande y un icono de pulso, centrados y adaptados al tamaño de la terminal. No hay menú, botones ni progreso por etapas: en cuanto todo está listo, se abre el reproductor automáticamente, sin una espera añadida. El asistente solo muestra las etapas cuando hace falta tu intervención (instalar Soloist, escribir la clave, emparejar o autorizar Spotify).

En las vistas guiadas, la barra superior coloca **Pulso** a la izquierda y **configuración** a la derecha. El tema Estándar usa fondo carbón y acentos cian; Claro y Oscuro conservan sus contrastes. En 108×23, el navegador de 27 columnas agrupa Instalar, Clave y Vincular como requeridos, y el catálogo como opcional. Muestra el estado real con símbolos y palabras (`✓` hecho, `▸` ahora, `○` pendiente y `–` omitido). En 64×22 lo sustituye una sola línea con el recuento y el paso actual.

La acción principal aparece como franja dentro de la tarea, con su tecla a la derecha; las alternativas van debajo. `Esc` sale y `F2` y `F3` cambian el idioma y el tema desde el pie. La clave se enmascara en el campo y el aviso de clave inválida aparece justo encima. Los terminales muy pequeños conservan la vista compacta: primero los campos, los avisos y las teclas útiles; después la guía, si cabe.

En un terminal mínimo la marca de opcional, el campo del Client ID y las salidas (`F4` y `Esc`) se conservan antes que los detalles del Client ID guardado.

## Emparejar Soloist

El emparejamiento lo autoriza Spotify desde su aplicación; no ocurre dentro de Pulso:

1. Crea tu clave de Soloist en el [panel de Spotify para desarrolladores](https://developer.spotify.com/dashboard/soloist). Necesitas Spotify Premium y la clave es personal: no se comparte ni se publica.
2. Deja el asistente abierto y conecta el teléfono y el equipo a la misma red local.
3. En la aplicación de Spotify del teléfono, reproduce algo, abre el selector de dispositivos y elige el dispositivo que muestra el asistente. El asistente enseña el nombre que Soloist anuncia antes de los pasos; Soloist ya lo normaliza y Pulso no lo recorta ni lo inventa. Cuando Soloist lo inicia Pulso, el nombre es `pulso-<equipo>` (por ejemplo, `pulso-portatil`), o **Pulso** si no puede obtener el nombre del equipo; si Soloist ya estaba en ejecución, conserva el nombre con el que se inició. Mientras el asistente todavía no conoce el nombre, muestra «Nombre del dispositivo: desconocido.» y te pide elegir la entrada de Soloist que aparezca en Spotify o el nombre que le diste al iniciarlo.
4. En cuanto Spotify confirma la conexión, Pulso abre el reproductor solo. No hace falta pulsar Enter, aunque puedes usarlo para comprobar de inmediato.

Si el dispositivo no aparece, revisa que no haya una red de invitados, aislamiento de clientes o una VPN bloqueando el descubrimiento local.

Si el emparejamiento no avanza porque la clave quedó mal escrita, pulsa `b`: vuelves al paso de la clave con el campo vacío. Al enviar la nueva, Pulso detiene el Soloist que había arrancado con la clave anterior y lo inicia otra vez; `Enter` solo vuelve a comprobar el estado.

Cuando una clave recién escrita arranca Soloist, Pulso la guarda automáticamente en el almacén del sistema. Si el guardado falla, la pantalla de emparejamiento muestra el aviso «No se pudo guardar la clave de Soloist…» sin bloquear el flujo. Una clave que no empieza por `spak_` se avisa en pantalla y no arranca el daemon ni se guarda.

### Diagnóstico del emparejamiento

En el paso de emparejamiento el asistente diagnostica por qué el teléfono puede no ver el equipo y resume el resultado con un indicador al principio de la línea: `● OK` en verde cuando no hay nada que revisar, `● Revisar` en ámbar cuando hay un riesgo pero el emparejamiento puede funcionar (por ejemplo, un puente de contenedores compitiendo por el anuncio), y `● Bloqueado` en rojo cuando el diagnóstico identifica una política o una regla que impide el acceso. La palabra acompaña siempre al color, así que se entiende también en una terminal sin color.

El atajo `d: diagnóstico` aparece solo cuando hay algo que revisar: abre el detalle con los hallazgos y, si hay algo que aplicar, los comandos exactos. El detalle separa dos grupos: `CAUSA` explica el problema con la red, las interfaces que compiten y los hallazgos, y `COMANDOS` muestra lo que se ejecutaría, incluido lo que falló al aplicarse. El diagnóstico no es un paso adicional: en la vista guiada resume la red local, la interfaz y los cambios propuestos cuando caben. La confirmación de dos pulsaciones queda separada de los comandos y solo se ofrece si se ven completos la causa, los comandos y el aviso de confirmación. `Enter` vuelve al paso de emparejamiento. Si el detalle no puede proponer ningún comando, lo dice y no ofrece `a`.

El diagnóstico revisa tres cosas:

- La dirección que usa tu equipo para llegar a la red local.
- Las interfaces que compiten por la única dirección que Soloist anuncia: puentes de contenedores (los de Docker, por ejemplo), VPN y túneles.
- El estado del cortafuegos y los bloqueos que el diagnóstico puede identificar.

Un puente o una VPN rompen el emparejamiento porque Soloist anuncia una sola dirección al arrancar y no ofrece ninguna opción para fijar la interfaz: puede anunciar la dirección del puente en lugar de la de tu red local, y el teléfono busca en la red equivocada. La recuperación concreta es arrancar Pulso con ese puente ausente, emparejar y volver a levantar el puente después. El anuncio sigue siendo válido hasta que Soloist se reinicie.

El puerto de control de Soloist se elige al arrancar y cambia, así que una regla para un puerto concreto queda obsoleta en el siguiente arranque. Lo que se recomienda es un permiso acotado a la red local (por ejemplo `sudo ufw allow from 192.168.1.0/24`), que sigue sirviendo después de que cambie el puerto; es un permiso deliberadamente más amplio que un solo puerto. En Windows el asistente consulta la política efectiva del perfil de la interfaz LAN. Marca el descubrimiento (UDP 5353) como bloqueado solo si confirma que ese perfil bloquea en general las conexiones entrantes no solicitadas. Si no puede concluirlo, muestra «No verificado»; eso no es una prueba de conectividad. El puerto TCP de Spotify Connect no se obtiene del WebSocket local de Soloist y se muestra como desconocido.

El asistente nunca cambia el cortafuegos por sí solo: solo añade reglas después de una confirmación en dos pasos, con `a: aplicar reglas` y una segunda `a`. La tecla `a` solo aparece cuando la causa, todos los comandos propuestos y la confirmación con su consecuencia caben enteros en el área de tarea, con su ancho y alto reales aunque el navegador o el pie ocupen el resto de la terminal; si no caben, el detalle pide ampliar la ventana y no permite aplicarlos, ni siquiera con las dos pulsaciones. Un cambio de tamaño que oculta parte del aviso cancela la confirmación pendiente. Cualquier otra tecla cancela la aplicación, y `Esc` sigue cerrando Pulso. Tampoco elimina ni reemplaza reglas existentes, y no necesita permisos de administrador solo para inspeccionar: si no puede leer las reglas, lo dice en pantalla en lugar de suponer que están bien.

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

Buscar, listar playlists y agregar o quitar una canción de una lista usan la **Spotify Web API**, una autorización distinta del emparejamiento de Soloist:

1. Crea una app gratuita en el [panel de Spotify para desarrolladores](https://developer.spotify.com/dashboard) y copia su **Client ID**. Tiene 32 caracteres hexadecimales; no es la clave de Soloist.
2. En la configuración de esa app, añade exactamente `http://127.0.0.1:8888/callback` como URI de redirección. Spotify exige el puerto explícito en las direcciones locales.
3. El asistente te pide el Client ID una vez y lo guarda automáticamente en el almacén del sistema. También puedes definirlo antes de arrancar con `PULSO_SPOTIFY_CLIENT_ID`.
4. Aprueba el acceso en el navegador que Pulso abre. El puerto 8888 debe estar libre; si está ocupado, ciérralo y reintenta.

Este paso es opcional y se puede omitir desde su primera pantalla: `F4` continúa sin catálogo, sin abrir el navegador ni iniciar la autorización, y `s` sigue funcionando fuera del campo (dentro del campo, `s` es texto). Mientras la autorización está pendiente, `F4` o `s` cancelan el intento y abren el reproductor; `e` cambia el Client ID. `Enter` solo reintenta cuando el intento ya terminó, nunca mientras sigue pendiente, para no abrir una segunda autorización ni liberar el puerto en uso. La pantalla explica que Pulso está pidiendo al sistema que abra el navegador y muestra el enlace real como respaldo en cuanto lo tiene; no afirma que el navegador se haya abierto. Si la autorización falla, el asistente se queda en este paso con `Enter: reintentar`, `e: cambiar Client ID` y la opción de omitir, sin volver a la instalación, a la clave ni al emparejamiento. Si el enlace completo no cabe en el área de tarea, la pantalla lo dice y te pide ampliar la ventana en lugar de mostrar un enlace partido o incompleto; al ampliarla aparece el enlace exacto, cuyas filas forman un solo enlace.

La vista guiada cambia a **Aprobación en el navegador** mientras espera. `F4` sigue disponible en la tarea y no se muestra una acción de volver a comprobar que abra otra autorización. Al completar la autorización u omitir el catálogo se entra al reproductor directamente, sin una pantalla final ni otra tecla.

Después de la primera aprobación, la sesión queda guardada y se renueva sola. Solo tendrás que aprobar de nuevo si revocas la app en Spotify o borras el archivo de sesión. Guardar o quitar una canción necesita además permisos de escritura: una aprobación anterior que solo permitía leer no los tiene, y Pulso te ofrece aprobar otra vez en el momento de guardar o quitar. Si Spotify rechaza el cambio sin un motivo reconocible, Pulso te ofrece esa misma aprobación única en lugar de afirmar que no puedes cambiar la lista; solo cuando Spotify dice claramente que la cuenta no puede cambiar esa lista concreta el aviso lo repite. La reproducción nunca depende de esta autorización: si falla o la omites con `F4` (o `s` fuera del campo), los controles y el audio siguen funcionando.

## Uso diario

La pantalla es un único espacio de trabajo con tres zonas y el reproductor al pie:

- **Barra superior:** la búsqueda y tu usuario de Spotify.
- **Biblioteca:** tus listas de reproducción, con el cursor y la letra `l` que lleva el foco ahí. La lista de la que proviene la canción en reproducción se marca con `♪ ` y el color de acento, y puede convivir con el cursor `"> "` en la misma fila.
- **Tabla:** las canciones de la lista elegida, los resultados de la búsqueda o la cola, con número, título, artista y duración.
- **Cola:** en las ventanas anchas una tercera caja muestra lo que sigue y el contexto de la reproducción; `c` devuelve la cola a la tabla y le da el foco.
- **Reproductor:** con catálogo, sobre el piso guiado, una franja de cuatro filas sin marco exterior, una por cada fila de la carátula compacta: estado, aleatorio, repetición y dispositivo junto a la carátula real, y después título y artista, álbum y la fila de tiempo, barra y volumen. La escena sin catálogo tiene su propia composición: la franja de acento compartida con Pulso a la izquierda y «reproductor» a la derecha, una línea de contexto veraz —«Reproducción local · catálogo opcional»— y una regla, el panel de 96 columnas centrado desde 96 columnas o la misma escena sin marco exterior solo por debajo de 96, y en orden el título, la carátula y sus metadatos, el estado en su propia fila, el progreso, una cola local numerada, la nota de funciones no disponibles y la conexión. El panel local mide 18 filas a 108×23 y 17 en el piso de 22 filas; el blanco opcional bajo la regla se difiere antes que quitar una pista, un aviso o un control. Por debajo del piso, la caja clásica al pie: su borde superior lleva el estado —reproduciendo, en pausa, sin conexión—, el aleatorio, la repetición y el volumen; dentro van la carátula de la pista en reproducción —o un bloque con sus iniciales cuando no hay imagen—, el título, el artista, el álbum, el tiempo con la forma `transcurrido / total (restante)` y la barra juntos en la última fila interior, hasta el borde de la caja sin el margen de la imagen. El dispositivo remoto aparece en el borde superior si cabe, sin quitar los controles esenciales. La lista solo se nombra en el contexto de la cola.

Los marcos superiores, incluidos sus títulos y tramos horizontales, usan el acento del tema solo con foco; sin foco usan el gris atenuado. El reproductor no toma foco: en el respaldo clásico su marco completo sigue gris, sin apariencia de foco, con esquinas `┌┐` y `└┘`, y sus cajas se apilan directamente, sin regla ni fila vacía intermedia; ese espacio vuelve a las listas. La franja guiada del catálogo no dibuja marco: una regla la separa del cuerpo y la cola resumida queda debajo.

El foco se mueve solo con la letra de cada zona: `l` lleva a la biblioteca, `/` a la búsqueda y `c` a la cola. Dentro del espacio de trabajo `Esc` nunca cierra Pulso: vuelve a la tabla o cancela lo enfocado; el asistente, en cambio, sí sale con `Esc`. Tampoco hay ciclo de foco ni línea de pistas al pie: cada zona tiene su tecla y `?` abre la ayuda, la única referencia de teclas, que las enumera por ámbitos —global, zonas, biblioteca, tabla y búsqueda— y muestra el estado real de la sesión (estado, dispositivo, aleatorio, repetición y volumen), también en la escena local que no lo escribe en el reproductor.

El tamaño de la ventana decide la forma de la pantalla: desde 60 columnas y 22 filas manda la escena guiada, y por debajo queda el respaldo clásico. Con catálogo, dentro de la escena guiada solo el ancho elige entre el reparto apilado por debajo de 108 columnas y el panorámico desde 108. En el respaldo clásico las condiciones de ancho son pisos y el alto decide: si el alto no alcanza para una banda, Pulso usa la forma siguiente más rica que sí quepa, nunca la más pobre.

| Tamaño | Qué se ve | Reproductor | Carátula |
| --- | --- | --- | --- |
| ancho ≥ 108 y alto ≥ 22 | biblioteca, tabla y cola con su contexto en columnas | 4 filas | sí (7×4) |
| ancho ≥ 60 y ancho ≤ 107 y alto ≥ 22 | catálogo por debajo de 108: la biblioteca, la búsqueda, su regla, la lista de pistas y el resumen de la cola bajo la franja; la escena local centra su panel desde 96 y no dibuja marco exterior solo por debajo de 96 | 4 filas (la escena local crece con su cola) | sí (7×4) |
| ancho ≥ 80 y alto ≥ 20 y alto ≤ 21 | una fila con la biblioteca encima de la tabla (respaldo clásico) | 5 filas interiores | sí (7×4) |
| ancho ≥ 40 y alto ≥ 12 fuera de las filas anteriores | la fila de la biblioteca y el reproductor, y la tabla cuando el alto deja filas para su encabezado | 6 filas interiores a 40×12 | no |
| ancho < 40 o alto < 12 | un mensaje con el tamaño mínimo, sin marco | — | — |

El reparto guiado no añade una banda ni un atajo: desde 60 columnas y 22 filas manda la escena guiada. Desde 108 columnas, con catálogo, la biblioteca (22 columnas), la tabla y la cola (25 columnas) recuperan sus columnas; sin catálogo la escena local centra su panel de 96 columnas cuando la ventana las alcanza y, por debajo, usa todo el ancho sin marco exterior. Con catálogo, entre 60 y 107 columnas (por debajo de 108) la escena apila el selector de la biblioteca, la búsqueda, su regla, la lista de pistas, la franja del reproductor con carátula compacta 7×4 y un resumen real de la cola debajo; el aviso de sesión va después del resumen. La escena local usa el panel centrado desde 96 columnas y solo dibuja sin marco exterior por debajo de 96; el aviso va antes de la nota y la conexión, que quedan pegadas a la cola. Por debajo del piso queda el respaldo clásico con su escalera de bandas. Todas las escenas llenan la ventana, conservan el foco, el cursor, la cola y el reproductor, y usan las iniciales cuando la carátula aún no llegó. No se inventa ninguna pista, lista ni carátula.

Las capturas actuales de la documentación omiten solo los espacios finales de cada fila; una línea vacía representa una fila completa. Sus pruebas reconstruyen ese relleno hasta el ancho declarado, rechazan registros más anchos, comprueban independientemente las dimensiones exactas de la vista Go y comparan las filas completas byte a byte, sin normalizar texto, alineación interior ni número de filas.

Estado de reproducción, volumen y tiempos usan el primer plano normal del terminal en negrita; las reglas de la franja, los modos secundarios, los separadores y la barra permanecen atenuados. El reproductor nunca toma el foco. La tabla es la que cede filas y ninguna fila desborda el ancho. Las escenas guiadas usan siempre la ranura compacta de siete columnas por cuatro filas: la misma regla decide cuándo pedir y dibujar la imagen. La escena local ancla la imagen a la primera fila de su propia carátula, también cuando el contexto la desplaza o el marco exterior desaparece. El respaldo clásico conserva sus dos ranuras y la banda resuelta decide cuál: las bandas amplia y media gastan doce columnas por seis filas y la compacta siete columnas por cuatro filas. La banda mínima no gasta ninguna carátula. En el respaldo clásico la carátula empieza en la fila interior 0, con título, artista y álbum centrados verticalmente, y la banda mínima conserva tiempo y barra en filas separadas cuando caben. A 40×12 conserva seis filas interiores, con metadatos y progreso. Solo el reparto panorámico guiado promueve a todo el ancho una frase de estado que no cabe en su columna —un aviso de autorización largo, por ejemplo—, y la columna conserva la marca corta; en el apilado, la mínima y la escena local el aviso es una fila normal, se envuelve y cede filas antes que la conexión.

`a` abre el selector de lista para guardar la canción que suena: `↑` `↓` o `j` `k` eligen la lista, el título del panel nombra la lista apuntada, `Enter` guarda y `Esc` cancela. El aviso de éxito aparece solo cuando Spotify confirmó la lista, y un fallo se muestra como una línea que no interrumpe la reproducción.

`x` pide quitar de la lista abierta la canción marcada: la confirmación nombra la canción y la lista, `Enter` la quita y `Esc` cancela. En las escenas guiadas la confirmación se dibuja entera, envuelta por palabras, sobre la regla de la franja del reproductor; si no cabe completa no se abre y se usa el aviso de retirada fallida, sin tocar Spotify. Cambiar el tamaño de la ventana descarta una confirmación guiada pendiente, así Enter no ejecuta un texto dibujado para otro tamaño; el respaldo clásico conserva su comportamiento. Cuando Spotify acepta, el aviso nombra la canción y la lista, y la lista se vuelve a leer para que la fila desaparezca. La reproducción y la cola no se tocan.

Cuando el terminal habla el protocolo gráfico Sixel —foot y Windows Terminal lo hacen—, la carátula se dibuja con la imagen real, escalada al tamaño de la ranura en píxeles y no al número de celdas, que es lo que quita el pixelado; sin ese protocolo, o mientras la imagen no llega, la caja dibuja el medio bloque de siempre. Con una celda de 10×20 píxeles, la escena guiada pide 70×80 píxeles y el respaldo compacto usa el mismo raster. La detección se hace una sola vez al arrancar y es una heurística, así que `PULSO_COVER=sixel` la fuerza y `PULSO_COVER=blocks` la apaga —y de paso evita la consulta de arranque en un terminal que no contesta—. Cada vista incluye la imagen en su última línea, después de las filas que ocupa, sin bloques debajo cuando la codificación funciona. Solo los cambios de imagen, posición absoluta, visibilidad o filas completas de texto que cubre la imagen invalidan la pantalla mediante Bubble Tea para reponerla después del texto. Los cambios de tiempo o barra de la escena local, por debajo de su carátula, no limpian la pantalla ni repintan las filas de la imagen; en la franja del catálogo el progreso comparte la última fila de la carátula, así que ese cambio repinta sus cuatro filas de texto y la imagen. Se guardan los bytes codificados, no una supuesta entrega: descartar una vista no consume la imagen. El repintado completo cuando hay daño gráfico aumenta la salida al terminal; las carátulas decodificadas siguen en memoria sin límite hasta cerrar la aplicación. Las visualizaciones de fixtures Go y las pruebas de bytes de Bubble Tea no demuestran el resultado visual en un terminal real; este depende del soporte Sixel del terminal. Sin dimensiones válidas al arrancar, Pulso muestra bloques. Al cambiar el tamaño, Pulso vuelve a calcular la escala si Linux informa las dimensiones en píxeles de la cuadrícula actual; si la medición falla, conserva la última celda válida y Sixel sigue activo, sin degradar la carátula a medios bloques.

Con la búsqueda enfocada puedes escribir `q`, `s`, `r`, `+` y `-` sin que se disparen atajos; `Enter` busca y `Esc` sale del campo. `q` y `Ctrl+C` cierran Pulso: `q` sale cuando ningún campo de texto tiene el foco y `Ctrl+C` sale siempre.

Al cerrar Pulso, la reproducción se pausa. Soloist sigue en segundo plano con su emparejamiento para que el siguiente arranque sea inmediato; si quieres detener el proceso, termínalo desde el sistema.

## Atajos

Cada tecla hace una sola cosa. `?` abre la ayuda, la referencia completa por ámbitos: repite esta tabla y añade las teclas del campo de búsqueda y `s` como aleatorio global de la reproducción.

| Ámbito | Tecla | Acción |
| --- | --- | --- |
| Global | `q` / `Ctrl+C` | Salir |
| Global | `Space` | Reproducir o pausar |
| Global | `n` / `b` | Pista siguiente o anterior |
| Global | `+` / `-` | Volumen |
| Global | `←` / `→` | Retroceder o avanzar 10 segundos |
| Global | `r` | Repetir: apagado, lista, pista |
| Global | `d` | Descubrir canciones parecidas a la que suena |
| Global | `F2` / `F3` | Idioma o tema |
| Global | `?` | Ayuda: la única referencia de teclas |
| Global | `Esc` | Volver a la tabla o cancelar lo enfocado |
| Zona | `l` | Biblioteca |
| Zona | `/` | Búsqueda: `q`, `s`, `r`, `+` y `-` son texto |
| Zona | `c` | La tabla muestra la cola y toma el foco; la columna de la ventana ancha solo informa |
| Biblioteca | `j` / `k`, `Enter` | Mover el cursor, abrir la lista |
| Biblioteca | `s` | Reproducir la lista seleccionada en aleatorio |
| Tabla | `j` / `k`, `Enter` | Mover el cursor, reproducir la fila |
| Tabla | `a` / `x` | Guardar la pista sonando o quitar la fila resaltada |

Las flechas `↑` `↓` mueven el cursor igual que `j` `k`. `s` alterna el aleatorio de la reproducción cuando el foco no está en la biblioteca; ahí reproduce en aleatorio la lista seleccionada. La lista restringida, cuyas canciones Spotify no entrega, se reproduce con `Enter`.

`?` o `Esc` cierran la ayuda y vuelven a la zona donde estabas.

`s` en la biblioteca funciona con la URI de la lista aunque no se puedan consultar sus canciones. Pulso espera a que Soloist acepte la reproducción y confirme la lista antes de enviar una segunda orden para activar el aleatorio. No se garantiza que la primera canción sea aleatoria, y otro cliente de Spotify puede cambiar el contexto entre la confirmación y la segunda orden. Si la confirmación no llega a tiempo, Pulso no envía la segunda orden; la lista aún puede empezar a reproducirse.

Pulso no cambia Autoplay. Entrar en una lista la reproduce en orden y, cuando termina, la reproducción continúa con lo que Spotify agregue; `s` en la biblioteca mezcla la lista y, al agotarse, continúa igual. Si Autoplay está activado y Spotify continúa la reproducción al terminar una lista, Spotify elige las canciones.

`d` pide a Spotify canciones parecidas a la que suena y empieza a reproducir una de ellas, elegida al azar, para que Spotify siga desde ahí con lo que corresponda. Usa la misma autorización que la búsqueda y las listas: no pide un permiso nuevo. Si esta aplicación de Spotify no conserva acceso a las recomendaciones, Pulso lo explica en una línea —«Esta aplicación de Spotify no tiene acceso a las recomendaciones.»— y no toca la reproducción; tampoco inventa una lista ni reintenta. Sin una pista de Spotify sonando, la tecla solo dice por qué no puede.

`a` solo aparece con una canción en reproducción y un catálogo de Spotify que puede escribir. Después de `Enter`, Pulso espera la respuesta de Spotify: si la acepta, muestra «Guardada en …» con el nombre de la lista; si falla, muestra una línea como «No se pudo guardar en …» y la reproducción sigue igual. Cuando Spotify responde que falta el permiso de escritura (por ejemplo, una sesión aprobada antes de existir esta acción), Pulso ofrece aprobar otra vez, abre el navegador, muestra el enlace de aprobación y reintenta el guardado una sola vez. Si la lista es de otra cuenta y no se puede editar, o si la aprobación no se completa, no hay reintento. El texto de la respuesta de Spotify nunca se muestra.

`x` solo aparece con una lista abierta en la tabla, una fila con URI de pista y el snapshot de la lista que estabas viendo, que Pulso lee del objeto de la lista porque la página de elementos no lo trae; si Spotify no lo devuelve, la tecla no aparece. En resultados de búsqueda, en una lista restringida o sin un catálogo que pueda escribir la tecla no hace nada. Pulso quita exactamente una aparición: la que corresponde al snapshot de la lista que estabas viendo, así que una canción repetida conserva sus demás apariciones y se quita una por vez. Después de `Enter` muestra «Se quitó … de …» y vuelve a leer la lista; un fallo queda como una línea como «No se pudo quitar … de …». Si Spotify responde que la lista cambió desde que se leyó, Pulso la relee y pregunta otra vez con la lectura nueva en vez de adivinar cuál aparición borrar. Si falta el permiso de escritura, ofrece la misma aprobación que al guardar y reintenta una sola vez; una lista que esta cuenta no puede editar, o una aprobación que no se completa, no se reintenta. El texto de la respuesta de Spotify nunca se muestra, y la reproducción y la cola siguen igual.

## Idioma y temas

`F2` alterna inglés y español; `F3` recorre los temas estándar, oscuro y claro. La elección se guarda solo cuando pulsas una de esas teclas y se aplica al asistente y al reproductor.

## Dónde se guardan los datos

Los archivos viven en la carpeta de configuración de tu usuario (`%APPDATA%\pulso` en Windows, `~/.config/pulso` en Linux):

| Archivo | Contenido |
| --- | --- |
| `client-id` | Archivo anterior del Client ID de Spotify; se migra al almacén y se borra |
| `spotify-session.json` | Sesión de Spotify: token de acceso, token de refresco y caducidad |
| `preferences.json` | Idioma y tema |
| `bin/soloist.exe` o `bin/soloist` | Copia de Soloist descargada por Pulso |

Los archivos se crean con permisos privados. Pulso nunca escribe tokens en registros ni en la salida.

La clave de Soloist y el Client ID se guardan automáticamente al ingresarlos en el almacén seguro del sistema. En Windows quedan en el **Administrador de credenciales** como credenciales genéricas (`pulso:soloist-key` y `pulso:spotify-client-id`, usuario `pulso`), visibles en «Credenciales de Windows»; en Linux y demás Unix se guardan como archivos `soloist-key` y `spotify-client-id` en la misma carpeta de configuración, con permisos `0600`. El archivo `client-id` anterior se migra al almacén la primera vez y se borra. El audio y el emparejamiento los guarda Soloist en su propio directorio: `%LOCALAPPDATA%\soloist\data` en Windows, o `$XDG_DATA_HOME/soloist` (con `~/.local/share/soloist` por defecto) en Linux.

## Desinstalar

`pulso uninstall` borra lo que Pulso y Soloist guardan en tu usuario. Primero imprime la ruta absoluta de cada objetivo y después espera una confirmación escrita: hay que escribir exactamente `uninstall`. Un Enter vacío o cualquier otra palabra responde «Cancelled; nothing was deleted.» y sale con código 1 sin borrar nada.

Si Soloist está corriendo, el comando no borra nada por su cuenta: lo informa y pregunta `Close it and continue? [y/N]`. Solo con `y` o `Y` enumera todos los procesos cuya imagen es el binario de Soloist gestionado y les pide que terminen, y espera a que no quede ninguno; si alguno sigue vivo al agotarse la espera, aborta sin borrar nada. Nunca termina un proceso cuya imagen no sea Soloist, y nunca envía `SIGKILL`; en Windows usa la terminación del sistema.

Se borra el binario de Soloist que descargó Pulso (`bin/soloist` o `bin/soloist.exe`), la clave de Soloist y el Client ID del almacén de credenciales, el archivo `client-id` anterior, la sesión de Spotify, las preferencias y los directorios de datos y de caché de Soloist, donde viven el emparejamiento y su caché.

Cada objetivo se informa como `Removed`, `Absent` o `Failed` con el error. Un objetivo que ya no existe no es un problema: ejecutar el comando dos veces termina bien. Si un borrado falla, se informa y se sigue con los demás, pero el código de salida es 1; solo es 0 cuando todo se borró o ya no estaba.

Para cambiar la clave de Soloist o el Client ID hay que ejecutar `pulso uninstall` y volver a ingresarlos, porque la desinstalación los borra del almacén. El emparejamiento de Spotify y la autorización de la Web API tampoco se pueden recuperar: después de desinstalar hay que repetir los dos pasos. La desinstalación no borra el binario de Pulso: indica su ruta para que lo borres tú, porque `go install` es su dueño.

```sh
bin="$(go env GOBIN)"; [ -n "$bin" ] || bin="$(go env GOPATH)/bin"
rm "$bin/pulso"
```

En Windows el binario está en la misma carpeta como `pulso.exe`. Si una ruta no pertenece a Pulso o Soloist, es tu carpeta personal, la raíz del sistema o el directorio donde estás trabajando, el comando se niega a borrar y termina sin tocar nada.

## Diagnóstico y solución de problemas

`pulso doctor` informa el estado del demonio de Soloist, su WebSocket y el inicio de sesión, sin instalar ni arrancar nada. Usa `pulso doctor --data-dir RUTA` si tu instancia guarda los datos en otro sitio.

| Síntoma | Qué revisar |
| --- | --- |
| El dispositivo no aparece en Spotify | Misma red local, sin VPN ni aislamiento de invitados; en Windows, revisa el diagnóstico de emparejamiento |
| No hay sonido | Salida de audio del sistema; en Linux, PipeWire o PulseAudio |
| Se pide el Client ID otra vez | No hay un Client ID guardado; ingresa uno de 32 caracteres hexadecimales |
| Spotify rechaza la URI de redirección | Debe ser exactamente `http://127.0.0.1:8888/callback` |
| El puerto 8888 está ocupado | Cierra el proceso que lo usa y reintenta |
| Error de autorización | Revoca la app en Spotify, borra `spotify-session.json` y vuelve a aprobar |
| Soloist sale con código 10 | La compilación caducó a los 90 días: el asistente ofrece actualizarla |
| Playlist sin canciones | Spotify solo entrega el contenido de playlists propias o colaborativas; puedes reproducirla completa igualmente |

## Pruebas

```sh
go test ./...
go vet ./...
```

Las pruebas usan servidores y transportes locales simulados: no hacen peticiones reales a Spotify ni necesitan credenciales.

## Límites conocidos

- No crea, renombra ni borra listas: agrega la canción en reproducción a una lista existente y quita una aparición de una pista de la lista abierta, siempre donde tu cuenta pueda escribir.
- No guarda canciones sin el permiso de escritura de la Web API, y en el modo de desarrollo de Spotify solo puede editar listas propias o colaborativas.
- No funciona sin Spotify Premium.
- Solo reproduce en plataformas con binario oficial de Soloist.
- La búsqueda devuelve diez resultados por página y exige paginar.
- La barra de progreso se interpola entre los informes de Soloist; puede desviarse menos de un segundo.
- El emparejamiento inicial requiere la aplicación oficial de Spotify una vez.
- La carátula usa el protocolo Sixel o el medio bloque: los protocolos de Kitty y de iTerm2 no se usan, y un terminal que no declara Sixel al arrancar se queda en el medio bloque, salvo que `PULSO_COVER` diga otra cosa.

## Estructura del repositorio

```
cmd/pulso      punto de entrada
internal/app   código y pruebas
docs           plan, hoja de ruta y plan de interfaz
odd            documento de la funcionalidad y su registro
```

Las reglas para agentes y colaboradores están en [AGENTS.md](AGENTS.md).

## Desinstalar

`pulso uninstall` borra lo que Pulso y Soloist guardan en tu usuario. Primero imprime la ruta absoluta de cada objetivo y después espera una confirmación escrita: hay que escribir exactamente `uninstall`. Un Enter vacío o cualquier otra palabra responde «Cancelled; nothing was deleted.» y sale con código 1 sin borrar nada.

Si Soloist está corriendo, el comando no borra nada por su cuenta: lo informa y pregunta `Close it and continue? [y/N]`. Solo con `y` o `Y` enumera todos los procesos cuya imagen es el binario de Soloist gestionado y les pide que terminen, y espera a que no quede ninguno; si alguno sigue vivo al agotarse la espera, aborta sin borrar nada. Nunca termina un proceso cuya imagen no sea Soloist, y nunca envía `SIGKILL`; en Windows usa la terminación del sistema.

Se borra el binario de Soloist que descargó Pulso (`bin/soloist` o `bin/soloist.exe`), la clave de Soloist y el Client ID del almacén de credenciales, el archivo `client-id` anterior, la sesión de Spotify, las preferencias y los directorios de datos y de caché de Soloist, donde viven el emparejamiento y su caché.

Cada objetivo se informa como `Removed`, `Absent` o `Failed` con el error. Un objetivo que ya no existe no es un problema: ejecutar el comando dos veces termina bien. Si un borrado falla, se informa y se sigue con los demás, pero el código de salida es 1; solo es 0 cuando todo se borró o ya no estaba.

Para cambiar la clave de Soloist o el Client ID hay que ejecutar `pulso uninstall` y volver a ingresarlos, porque la desinstalación los borra del almacén. El emparejamiento de Spotify y la autorización de la Web API tampoco se pueden recuperar: después de desinstalar hay que repetir los dos pasos. La desinstalación no borra el binario de Pulso: indica su ruta para que lo borres tú, porque `go install` es su dueño.

```sh
bin="$(go env GOBIN)"; [ -n "$bin" ] || bin="$(go env GOPATH)/bin"
rm "$bin/pulso"
```

En Windows el binario está en la misma carpeta como `pulso.exe`. Si una ruta no pertenece a Pulso o Soloist, es tu carpeta personal, la raíz del sistema o el directorio donde estás trabajando, el comando se niega a borrar y termina sin tocar nada.

