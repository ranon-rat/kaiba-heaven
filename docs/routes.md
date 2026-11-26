# Rutas de la API

Referencia del código en `src/router` y `src/controllers`. El servidor escucha en `http://localhost:8080` salvo que se configure `PORT`.

## Autenticación y formatos

Envía `Authorization: Bearer <token>` en las rutas con sesión. También se admite el token sin el prefijo `Bearer`. El login emite un JWT que vence a los 30 días. Una cuenta desactivada, una sesión cerrada o un token anterior al cambio de contraseña no permiten acceder.

Roles: `1` = superadmin, `2` = admin, `3` = normal. El superadmin supera las comprobaciones del middleware de roles, pero sigue sujeto a restricciones explícitas, como no aprobar su propia solicitud de contraseña.

Los cuerpos usan JSON con `Content-Type: application/json`. Las rutas con imágenes también admiten `multipart/form-data`. Los parámetros de búsqueda y los identificadores indicados como `?id` se envían en la URL. Las búsquedas devuelven hasta 18 elementos por página; `page=1` es la primera página. El orden predeterminado es descendente.

Las operaciones correctas responden con `200`. Las altas devuelven `{"id":123}`; las demás escrituras suelen devolver `{"message":"done"}`. Las lecturas devuelven un objeto o una lista, salvo las excepciones indicadas abajo. Los errores de los controladores usan `{"message":"...","details":"..."}`. Los errores de autenticación pueden incluir solo `message`.

El código actual devuelve `400` ante errores de lectura o validación, `401` ante fallos de sesión y algunas denegaciones, `403` ante otras denegaciones y `500` ante errores de base de datos. Un registro inexistente también puede producir `500`; no existe una conversión general a `404`.

## Sesión y recuperación

| Método | Ruta | Acceso | Entrada | Resultado |
| --- | --- | --- | --- | --- |
| POST | `/public/login` | Sin sesión válida | JSON: `username`, `password` | `{"token":"..."}`. Rechaza cuentas desactivadas. |
| POST | `/public/password-reset` | Sin sesión válida | JSON: `username`, `new_password` | Crea o reemplaza una solicitud que vence en una hora. No cambia aún la contraseña. |
| DELETE | `/public/unlog` | Con sesión | Sin cuerpo | Revoca la sesión actual y la guarda en SQLite. |
| GET | `/public/me` | Con sesión | Sin parámetros | Datos básicos del usuario autenticado. |
| GET | `/password-resets/` | Superadmin | Query opcional: `search` | Lista solicitudes vigentes por nombre de usuario. |
| GET | `/password-resets/validate` | Superadmin | Query: `id` de solicitud | Aplica la contraseña y elimina la solicitud. No permite aprobar la propia. **Modifica datos aunque use GET.** |
| DELETE | `/password-resets/delete` | Superadmin | Query: `id` de solicitud | Elimina la solicitud. |

## Usuarios

Todas las rutas de este grupo requieren sesión.

| Método | Ruta | Entrada | Resultado o permiso |
| --- | --- | --- | --- |
| GET | `/users/me` | Sin parámetros | Información completa del usuario actual, sin hash de contraseña. |
| GET | `/users/individual` | Query: `id` | Información de un usuario. |
| GET | `/users/search` | Query: ver filtros abajo | `{"hasMore":true,"users":[...]}`. `hasMore` indica que se recibieron 18 filas; no garantiza otra página. |
| POST | `/users/new-user` | `username`, `name`, `role_id`, `password`; imágenes opcionales | Superadmin crea cualquier rol. Admin crea usuarios normales. Devuelve `id`. |
| PUT | `/users/individual` | `id`, `username`, `name`, `role_id`; imágenes opcionales | Normal edita su cuenta; admin edita cuentas normales; superadmin edita cualquier cuenta. No se permite cambiar el propio rol. Un admin no puede cambiar roles. |
| PUT | `/users/password-change` | JSON: `user_id`, `new_password` | Normal y admin cambian su propia contraseña. Superadmin puede cambiar cualquiera. Invalida los tokens anteriores del usuario afectado. |
| POST | `/users/disable` | JSON: `id`, `disable`, `disabled_description` opcional | Admin desactiva o reactiva normales; superadmin puede hacerlo con otros usuarios. No se permite desactivar la propia cuenta. |

`username` y `name` requieren entre 8 y 255 caracteres en altas y actualizaciones. La contraseña de alta es obligatoria. Los archivos multipart se llaman `profile_picture` y `banner_picture`, con un máximo de uno por campo. Omitir archivos al actualizar conserva las imágenes actuales.

Filtros de `/users/search`: `search`, `role`, `disable`, `page`, `order-by` (`0`: creación, `1`: actualización, `2`: username). El parámetro existente `desc=true` activa orden **ascendente**, según el campo `Asc` del código; se conserva este nombre por compatibilidad.

## Música

Todas las rutas requieren sesión. Para editar música, un normal debe ser su autor. Un admin puede editar la propia y la de usuarios normales; también registros sin autor. El superadmin puede editar cualquiera.

| Método | Ruta | Entrada | Resultado |
| --- | --- | --- | --- |
| POST | `/music/new` | JSON: `original_url` obligatorio; `title`, `subtitle`, `description`, `categories`, `keywords` | Descarga audio y miniatura con yt-dlp; devuelve `id`. Si falta el título usa el del origen. |
| PUT | `/music/update` | JSON: `id`, `title`, `subtitle`, `description`, `categories`, `keywords` | Actualiza los metadatos y reemplaza las categorías y palabras clave. |
| GET | `/music/individual` | Query: `id` de música | Objeto de música con metadatos, autoría y etiquetas. |
| DELETE | `/music/individual` | Query: `id` de música | Elimina la canción y sus archivos locales de audio y miniatura. Aplica los mismos permisos que la edición. |
| GET | `/music/search` | Query: filtros de contenido descritos abajo | Lista de música. |
| GET | `/music/playlist` | Query: `id` de playlist | Lista de música que pertenece a esa playlist. |
| POST | `/music/comments/new` | JSON: `music_id`, `content` | Crea un comentario a nombre del usuario autenticado. |
| GET | `/music/comments/get` | Query: `id` de música | Lista de comentarios. |
| DELETE | `/music/comments/delete` | Query: `id` de comentario | Elimina el comentario según los permisos descritos abajo. |

`title` y `subtitle` admiten hasta 510 caracteres, `description` hasta 86016, `categories` hasta 10 elementos y `keywords` hasta 20. Los comentarios admiten hasta 10752 caracteres. La eliminación también borra comentarios, etiquetas asociadas y relaciones con playlists mediante las claves foráneas.

## Publicaciones

Todas las rutas requieren sesión. Para editar o borrar una publicación, un normal debe ser su autor. Un admin puede gestionar las propias, las de usuarios normales y las que ya no tienen autor. El superadmin puede gestionar cualquiera.

| Método | Ruta | Entrada | Resultado |
| --- | --- | --- | --- |
| POST | `/posts/new` | `title`, `content`, `categories`, `keywords`; archivo `thumbnail` opcional | Crea una publicación; devuelve `id`. |
| PUT | `/posts/update` | Los mismos campos más `id` | Actualiza y reemplaza las etiquetas. Si no se envía archivo conserva la miniatura. |
| DELETE | `/posts/individual` | Query: `id` de publicación | Elimina la publicación y su miniatura local. |
| GET | `/posts/individual` | Query: `id` de publicación | Objeto de publicación. |
| GET | `/posts/by-user` | Query: `id` de usuario | Lista de publicaciones del usuario. |
| GET | `/posts/search` | Query: filtros de contenido descritos abajo | Lista de publicaciones. |
| POST | `/posts/comments/new` | JSON: `post_id`, `content` | Crea un comentario a nombre del usuario autenticado. |
| GET | `/posts/comments/by-post` | Query: `id` de publicación | Lista de comentarios. |
| DELETE | `/posts/comments/delete` | Query: `id` de comentario | Elimina el comentario según los permisos descritos abajo. |

`title` admite hasta 510 caracteres, `content` hasta 86016, `categories` hasta 10 elementos y `keywords` hasta 20. Se admite una miniatura por solicitud. La respuesta mantiene el nombre existente `updated` para la fecha de actualización.

En comentarios de música y publicaciones, un normal puede borrar los propios. Un admin puede borrar los propios, los de usuarios normales y los que ya no tienen autor. El superadmin puede borrar cualquiera.

### Filtros de contenido

`/music/search` y `/posts/search` aceptan `search_title`, `author` (username), `categories`, `keywords`, `page`, `asc` y `order_by`. Los filtros se combinan con AND y buscan coincidencias mediante LIKE de SQLite. Para varios valores de un filtro usa parámetros repetidos, por ejemplo `categories=rock&categories=live`.

`order_by`: `0` = creación, `1` = actualización, `2` = username del autor, `3` = título. `asc=true` activa orden ascendente. El campo declarado `searched_by` no se aplica como filtro.

## Playlists

Todas las rutas requieren sesión.

| Método | Ruta | Entrada | Resultado o permiso |
| --- | --- | --- | --- |
| POST | `/playlist/new` | `name`, `description`, `categories`, `keywords`; archivos `thumbnail` y `background` opcionales | Crea una playlist del usuario actual y devuelve `id`. |
| GET | `/playlist/individual` | Query: `id` de playlist | Objeto de playlist. |
| GET | `/playlist/search` | Query: `search`, `categories`, `keywords`, `page`, `order-by`, `desc` | Busca por nombre. `order-by=0`: creación; `1`: actualización. Como en usuarios, `desc=true` activa orden ascendente. |
| GET | `/playlist/by-member` | Query: `id` de música | Playlists que contienen esa música. |
| PUT | `/playlist/put` | `id`, `name`, `description`, `categories`, `keywords`; archivos opcionales | Normal edita las propias; admin también las de normales o sin autor; superadmin cualquiera. Conserva imágenes omitidas. |
| POST | `/playlist/members/new` | JSON: `music_id`, `playlist_id` | Solo el propietario puede añadir una canción. |
| DELETE | `/playlist/members/del` | JSON: `music_id`, `playlist_id` | Solo el propietario puede retirar una canción. |

Cada campo de archivo admite un máximo de uno. No existe ruta HTTP para eliminar una playlist.

## Categorías y palabras clave

| Método | Ruta | Acceso | Entrada y resultado |
| --- | --- | --- | --- |
| GET | `/catkeys/` | Con sesión | Lista de `{id,is_keyword,content}`. |
| DELETE | `/catkeys/` | Superadmin | Query: `id`. Elimina la etiqueta y sus asociaciones mediante las claves foráneas. |

Las etiquetas se crean o reutilizan al guardar música y publicaciones; no hay una ruta independiente de creación.

## Archivos

`GET /uploads/<archivo>` sirve imágenes y archivos subidos. `GET /music/<archivo>` sirve audio y miniaturas descargados. Ambos requieren sesión, desactivan el listado de directorios y usan caché de 3600 segundos.

Los archivos subidos admitidos son JPEG, PNG, GIF, WebP y WebM, con un máximo de 20 MiB por archivo en el servicio de almacenamiento. El límite global del cuerpo HTTP de Fiber puede rechazar antes una solicitud grande. Las rutas de metadatos bajo `/music` comparten prefijo con los archivos.

## Ejemplos

```sh
curl -X POST http://localhost:8080/public/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"miusuario","password":"micontraseña"}'

curl 'http://localhost:8080/music/search?search_title=Song&page=1&asc=true' \
  -H "Authorization: Bearer $TOKEN"

curl -X POST http://localhost:8080/posts/new \
  -H "Authorization: Bearer $TOKEN" \
  -F 'title=Mi publicación' -F 'content=Contenido' \
  -F 'thumbnail=@portada.png'
```

## Alcance de la base de datos

El esquema de inicialización está en `db/init.sql` y las operaciones en `src/db`. Las claves foráneas se activan para cada conexión SQLite. Las correcciones del esquema se aplican al crear tablas nuevas: `CREATE TABLE IF NOT EXISTS` no migra tablas existentes. No se incluye una migración automática que reconstruya tablas con datos.
