# Generador estático

Desde la raíz del repositorio:

```sh
make build-web
```

`build-web` primero descomprime todos los ZIP de `static/vendor/` en esa misma carpeta y después genera las páginas. Conserva los ZIP y sobrescribe los archivos extraídos. Requiere Go, `unzip` y TypeScript (`tsc`) instalados. También compila `frontend/` en `static/js/` antes de generar HTML. `make generate-static` es un alias del mismo comando.

El comando convierte cada archivo `.html` de `templates/` en un archivo dentro de `static/`, con la misma ruta relativa:

| Plantilla | Archivo generado |
| --- | --- |
| `templates/index.html` | `static/index.html` |
| `templates/examples/components.html` | `static/examples/components.html` |

Los archivos de `templates/components/` se cargan como componentes compartidos y no generan páginas. Usa nombres únicos en sus declaraciones `define`.

## Páginas y componentes

Una página puede usar el layout compartido y reemplazar los bloques `title`, `head`, `content` y `scripts`:

```html
{{define "title"}}Mi página{{end}}
{{define "content"}}
<h1>Mi página</h1>
{{template "card" (dict "Title" "Hola" "Text" "Contenido de la tarjeta.")}}
{{end}}
{{template "layout" .}}
```

`dict` pasa propiedades como pares de nombre y valor al componente. También puedes usar las acciones de Go `if`, `range` y `with`. El generador usa `html/template` para escapar los valores según su contexto HTML.

Cada página se procesa por separado, por lo que sus bloques no afectan a otras páginas. `.Route` contiene la ruta relativa al sitio, por ejemplo `/examples/components.html`; el encabezado la usa para marcar el enlace activo.

Para añadir una ruta, crea otro archivo HTML fuera de `components/` y ejecuta el comando. Las subcarpetas se conservan. Los enlaces de los ejemplos parten de la raíz del sitio.

## Salida y conexión futura

Puedes elegir otras carpetas:

```sh
go run ./cmd/static-generator -templates templates -out /tmp/kaiba-static
```

Ejecutar el generador Go directamente solo genera HTML; la extracción de vendors forma parte de `make build-web`.

El generador valida y renderiza todas las plantillas antes de escribir. Sobrescribe los HTML generados, conserva los demás archivos de salida y no elimina páginas antiguas si borras su plantilla. Tampoco copia CSS, JavaScript u otros recursos; los estilos compartidos están en `static/css/`.

El resultado es HTML estático. El servidor de la API no interpreta estas plantillas ni registra rutas a partir de ellas. Este cambio no configura cómo servir `static/`. Más adelante, el JavaScript de las páginas podrá consultar la API desde el navegador; se puede incluir desde el bloque `scripts`.

El comando también descubre las imágenes de la carpeta de salida `images/` y genera `images/backgrounds.json`, que usa el frontend para elegir fondos por sección.
