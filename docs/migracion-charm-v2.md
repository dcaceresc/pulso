# Migración de Bubble Tea y Lip Gloss a v2

Pulso usa Bubble Tea v2.2.0 y Lip Gloss v2.1.1. Ambos módulos requieren Go 1.26.0. El requisito se aplica a la compilación. El binario instalado se ejecuta sin Go.

## Cambios en Pulso

- Los módulos pasan a `charm.land/bubbletea/v2` y `charm.land/lipgloss/v2`. El asistente y el reproductor devuelven `tea.View` y declaran la pantalla alternativa en la vista.
- Los atajos usan `tea.KeyPressMsg`. Espacio se identifica como `space`, Ctrl+C y Ctrl+U se distinguen por sus modificadores y `tea.PasteMsg` entrega texto a los campos de clave y Client ID. La búsqueda mantiene la entrada por teclado. El pegado queda fuera de los atajos de instalación, transporte y confirmación. Los eventos de liberación de tecla no ejecutan acciones.
- Las paletas usan `image/color.Color`. El asistente pide al terminal su color de fondo y conserva la selección al abrir el reproductor. Si el terminal no responde, se usa la variante de fondo oscuro para los colores adaptativos. Lip Gloss emite los valores RGB de las paletas y Bubble Tea los adapta al perfil del terminal.
- El renderizador por celdas conserva las secuencias APC. Cada cuadro con portada lleva una APC interna con su anclaje y datos. El escritor de Pulso la reemplaza por un bloque Sixel después del texto que compone el cuadro. La caché sigue guardando la codificación y el respaldo de medios bloques cubre terminales sin soporte o sin medidas válidas.
- Los comandos asíncronos y el intercambio de mensajes con Soloist y Spotify conservan su estructura. Las pruebas de contenido quitan las secuencias ANSI antes de comparar texto. Las pruebas de color y de salida Sixel comprueban por separado los bytes que les corresponden.

Guías oficiales para las versiones instaladas. [Bubble Tea](https://github.com/charmbracelet/bubbletea/blob/v2.2.0/UPGRADE_GUIDE_V2.md) · [Lip Gloss](https://github.com/charmbracelet/lipgloss/blob/v2.1.1/UPGRADE_GUIDE_V2.md)

## Validación manual confirmada

El usuario verificó la instalación de Spotify Soloist, la visualización de la portada, la pausa y reanudación, los controles y la entrada y salida de Pulso.

## Riesgos y pruebas manuales pendientes

- En un terminal Sixel de Linux y, donde esté disponible, de Windows, verificar cambio rápido de pistas, redimensionamiento y zoom de fuente, ayuda y retorno a la terminal. La prueba automatizada verifica el orden de los bytes y el repintado, mientras que el aspecto final depende del emulador.
- Con `PULSO_COVER=blocks` y detección automática, comprobar los medios bloques. Revisar la anchura de iconos, acentos y caracteres anchos, que depende del modo Unicode del emulador.
- Probar F2 y F3, espacio, flechas, Ctrl+U, Ctrl+C, texto Unicode y pegado. Recorrer los temas con fondos claro y oscuro, en español e inglés, y comprobar la restauración de la pantalla tras salir o volver de un proceso de diagnóstico.
- Comprobar la reconexión de Soloist mientras se actualizan la portada y el progreso, y el comportamiento durante una interrupción de Spotify Web API.
