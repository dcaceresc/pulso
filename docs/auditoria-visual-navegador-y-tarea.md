# Auditoría visual: Navegador y tarea

Referencia: `design/setup-flow-proposals/02-guided-split.html`. Estado auditado: `5e7cb1a`. Plan de implementación: [`odd/tasks/guided-split-fidelity.md`](../odd/tasks/guided-split-fidelity.md).

Tienes razón: **Pulso reprodujo la estructura general de «Navegador y tarea», pero no su presentación visual**. Las pruebas que pasaron verificaban el comportamiento, las dimensiones y la navegación; no demostraban que la interfaz se pareciera a la plantilla.

Comparé el artboard `02-guided-split.html` con el código y las vistas nativas a **108×23** y **64×22**. Estas son las diferencias que encontré:

### Cabecera, colores y distribución

1. **Falta la barra superior del asistente.** La plantilla tiene una franja cian con **Pulso a la izquierda** y **configuración a la derecha**. La aplicación empieza directamente por el navegador y la tarea, o por el resumen en modo estrecho.
2. **No se aplicó la paleta de la plantilla.** El fondo azul oscuro, el cian de las acciones, los bordes y los colores de estado de la maqueta no se reproducen como conjunto. Pulso usa sus temas existentes y hereda parte de los colores del terminal.
3. **La acción principal cambió de lugar y de aspecto.** En la plantilla, **Instalar Soloist** es una franja destacada dentro de la tarea, con `Enter` alineado a la derecha. Pulso la convirtió en un atajo más en el pie, junto con Esc, idioma y tema. Esto se repite en otras pantallas.
4. **El navegador conserva la estructura, pero pierde énfasis visual.** Están las 27 columnas y los grupos «Requerido» y «Opcional», pero el resumen estrecho no conserva los acentos por segmento. También difieren los tamaños a los que cambia la distribución y el marco exterior de la maqueta.

### Pantallas de configuración

5. **Instalar Soloist.** La plantilla separa el número de paso, «Listo para empezar» y la ficha **Origen / Destino / Permisos**. Pulso concentra la información en párrafos y muestra la ruta aparte si puede resolverla. Tampoco tiene el acceso `d` a detalles de esa escena.
6. **Instalando.** Faltan **la barra de progreso y el indicador de actividad**. Pulso solo muestra «Trabajando» y un texto estático. El **48 %** de la plantilla es ilustrativo: el instalador real no informa de un porcentaje, pero eso no impide reconocer que falta el indicador visual. La plantilla dice `Esc Cancelar`; Pulso dice `Esc: salir`.

   > Estado posterior: la fase de instalación ya dibuja un indicador indeterminado de celdas, sin porcentaje ni avance proporcional, en la tarea guiada y en la columna única. El 48 % de la plantilla no se copia y el atajo de salida conserva su etiqueta nativa.
7. **Error de instalación.** La plantilla destaca el título en rojo y pone `Enter Reintentar` en el cuerpo. Pulso muestra el motivo real y deja **R para reintentar** y **C para volver a comprobar** en el pie. Difieren tanto el diseño como los atajos.
8. **Clave de Soloist.** La plantilla muestra el paso, un campo enmarcado, una nota de privacidad y una acción **Continuar**. Pulso muestra instrucciones numeradas, un campo `Clave:` sin marco y `Enter: iniciar` al pie. La clave sí se enmascara al escribirla.
9. **Emparejamiento.** La plantilla destaca el nombre en una caja **DISPOSITIVO**, da una instrucción breve y muestra una acción visible para volver a comprobar. Pulso pone el nombre en texto plano, añade cinco instrucciones y consejos de red, y deja las acciones abajo.
10. **Diagnóstico.** Faltan el aviso destacado **«No es un paso»** y la ficha **Red local / Interfaz / Cambios**. Pulso usa secciones **Causa** y **Comandos** con datos reales. También difiere la navegación: en la plantilla Esc vuelve al emparejamiento; en Pulso, Enter vuelve y Esc sale.
11. **Catálogo opcional.** La plantilla destaca **«Opcional · puedes omitirlo»**, enmarca el Client ID y coloca **F4** junto a la acción principal. En Pulso, lo opcional es una frase dentro del texto, el campo no tiene marco y F4 queda al pie. También faltan la nota separada y el acceso a detalles de esa escena.

    > Estado posterior: el catálogo es ahora el paso 4 obligatorio: sin omisión ni grupo opcional, el navegador muestra `Requerido n/4` y la pantalla del catálogo ya no ofrece el salto `F4`.
12. **Autorización en el navegador.** La plantilla cambia el título a **«Aprobación en el navegador»**, muestra actividad y ofrece una acción destacada. Pulso mantiene **«Catálogo de Spotify»**, muestra el estado y el enlace real —o pide ampliar la terminal— y deja los atajos abajo. A diferencia de la maqueta, Enter no vuelve a iniciar la autorización mientras está pendiente.
13. **Finalización.** La plantilla muestra **«Todo listo»**, un resumen de resultados y «Abriendo el reproductor…». Pulso entra directamente al reproductor. El logo de arranque automático existe, pero no equivale a esa pantalla final.

### Reproductor

14. **Cabecera, carátula y controles.** La plantilla muestra el contexto del reproductor a la derecha de la cabecera y una leyenda de comandos al pie. Pulso muestra el estado de reproducción en la cabecera y no tiene esa leyenda fija. **Ambas versiones tienen espacio para carátula**, pero la plantilla usa una de **8×3** y Pulso una ranura de **7×4** en estos tamaños. También cambian la posición del volumen, los tiempos y la longitud de la barra.
15. **Con catálogo, en ancho amplio.** Ambas tienen biblioteca, pistas y cola. La plantilla usa separadores y columnas **22/55/25**; Pulso usa cajas de **22/59/25** a 108 columnas. También cambian el contenido de cabecera, las categorías de biblioteca y lo que muestra cada fila de la cola.

   > Estado posterior: el reparto guiado conserva **22/55/25** con separadores ` │ `, la biblioteca muestra solo listas reales —sin categorías— y la franja de reproducción de cuatro filas, sin marco exterior, sustituye al recuadro alto. La franja conserva la carátula 7×4, el estado con aleatorio, repetición y dispositivo reales, los metadatos y el progreso; su regla la separa del cuerpo y la imagen se ancla a su primera fila y columna reales.
16. **Selección y modo estrecho con catálogo.** La plantilla distingue en la tabla la pista **sonando** de la pista **en foco** con texto, iconos y fondo inverso. Pulso marca la selección, pero no identifica aparte la pista que suena en esa fila. En estrecho sí reorganiza las secciones, aunque el contexto de biblioteca y el resumen de cola son distintos.

   > Estado posterior: la fila que suena usa `▶` y el texto «sonando», la fila enfocada conserva `›` y «en foco», y ambas marcas conviven cuando la misma fila está enfocada y suena. En estrecho el orden es Biblioteca → Buscar → regla → Pistas → franja → resumen real de la cola, con el cursor de la búsqueda conservado en la ventana mínima y la cola debajo de la franja.
17. **Sin catálogo.** La plantilla abre con **«Reproduciendo · sin catálogo»**, sin búsqueda ni biblioteca, y separa la cola local. Pulso todavía muestra búsqueda, una fila de biblioteca con opción de conectar y la cola como tabla **antes** de la caja de reproducción. En estrecho también la resume debajo.

   > Estado posterior: la escena local es ahora una composición propia. Sobre el cuerpo van una línea de contexto veraz —«Reproducción local · catálogo opcional»— y una regla; desde 96 columnas se repite el panel del artboard y por debajo desaparece el marco exterior. El orden es título, carátula y metadatos, estado en su propia fila, progreso, cola local numerada, nota y conexión, sin el hueco grande anterior a la nota ni el segmento de dispositivo, aleatorio o repetir. La cola conserva el marcador de la fila elegida y la marca de la pista que suena por separado, y los temas claro y oscuro comparten la paleta guiada con la configuración, en lugar de la paleta de terminal.

    > Estado posterior: la decisión del 6 de diciembre retira la escena local. El reproductor conserva una única composición de catálogo: sin fuente de catálogo se dibuja esa misma escena con la llamada de conexión de la biblioteca y la reproducción sigue funcionando.

**En resumen:** lo que más cambia la apariencia es que **faltan la cabecera y el tema visual, las acciones destacadas se convirtieron en texto al pie y los bloques de información volvieron a párrafos seguidos**. Justo lo que querías evitar con la plantilla.

No modifiqué el código ni el canvas. Los selectores de escena y ancho del navegador no se cuentan como faltantes: son controles de la maqueta, no de Pulso.
