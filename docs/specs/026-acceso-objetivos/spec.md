# Spec 026 — Acceso a los objetivos y rediseño de sus pantallas

**Estado:** Aprobada para implementar (2026-12-29). El texto queda pendiente de la revisión del usuario junto con el código.

**Decisiones tomadas con el usuario (2026-12-29):**
- Los objetivos los ven los administradores, los líderes y los observadores designados.
- Un líder consulta todos los objetivos, no solo los de su ámbito.
- Los observadores se designan en cada objetivo.
- Dirección conserva la consulta de todos los objetivos, y el responsable de un objetivo lo ve y lo gestiona aunque sea miembro.

## Contexto y objetivo
Desde la spec 025 cualquier usuario activo ve todos los objetivos, también los que no le conciernen. Además, el listado abre con un formulario y la ficha mezcla la lectura con media docena de formularios, así que cuesta saber cómo va un objetivo. Esta spec limita quién ve cada objetivo y rediseña las dos pantallas para que primero se lea y después se edite.

Sustituye el acceso de la spec 025 (actores y RF-1) y, solo en lo que se refiere a objetivos, la fila «Ver…» de la matriz de la spec 004 y su historia H8. No cambia quién crea o edita objetivos.

## Usuarios / actores
- **Administrador:** ve y gestiona todos los objetivos.
- **Dirección:** ve todos; gestiona aquellos de los que es responsable.
- **Líder:** ve todos; gestiona los de su ámbito y aquellos de los que es responsable.
- **Responsable del objetivo:** ve y gestiona el suyo, sea cual sea su rol. Con solo el rol `viewer` lo ve sin gestionarlo (spec 004, RF-126).
- **Observador designado:** ve los objetivos en los que se le ha designado, sin editarlos. No es el rol global `viewer` ni el papel de observador de un proyecto (spec 008): ninguno de los dos da acceso a objetivos.

## Historias de usuario
- H1: Como administrador quiero que los objetivos solo los vea quien corresponde para poder tratar en ellos metas que no son públicas.
- H2: Como responsable de un objetivo quiero designar observadores para compartirlo con personas concretas.
- H3: Como líder quiero ver de un vistazo qué objetivos van por detrás de su periodo.

## Requisitos funcionales (criterios de aceptación en EARS)

### Quién ve cada objetivo
- RF-1: EL SISTEMA mostrará todos los objetivos a los roles `admin`, `director` y `lead`.
- RF-2: EL SISTEMA mostrará a cualquier otra persona solo los objetivos de los que es responsable o en los que es observadora designada.
- RF-3: SI una persona pide o intenta cambiar un objetivo que no ve, ENTONCES EL SISTEMA responderá como si no existiera.
- RF-4: EL SISTEMA incluirá en el listado, en su total y en sus recuentos solo los objetivos que la persona ve.
- RF-5: MIENTRAS una persona no vea ningún objetivo ni tenga un rol que los vea todos, EL SISTEMA no le ofrecerá «Objetivos» en la navegación.
- RF-6: EL SISTEMA mantendrá la visibilidad de los proyectos de la spec 023: ver un objetivo no permite ver sus proyectos.

### Observadores designados
- RF-7: EL SISTEMA permitirá designar y quitar observadores de un objetivo a quien lo gestiona, en cualquier estado del objetivo.
- RF-8: EL SISTEMA permitirá designar a cualquier persona activa, sea cual sea su rol.
- RF-9: SI se intenta designar a una persona inexistente o inactiva, ENTONCES EL SISTEMA rechazará el cambio.
- RF-10: CUANDO se designe a quien ya es observador, EL SISTEMA dejará la lista sin cambios.
- RF-11: EL SISTEMA no concederá a un observador ningún permiso de edición por serlo.
- RF-12: CUANDO se quite a un observador, EL SISTEMA dejará de mostrarle el objetivo en su siguiente petición, salvo que lo vea por otro motivo.
- RF-13: EL SISTEMA auditará cada designación y cada retirada con la persona afectada.
- RF-14: EL SISTEMA mostrará los observadores de un objetivo a quien lo ve.

### Listado
- RF-15: EL SISTEMA mostrará de cada objetivo su título, estado, alcance con el nombre del equipo o proyecto, periodo, responsable, avance y número de resultados clave cumplidos sobre el total.
- RF-16: EL SISTEMA ordenará los objetivos por estado (activo, borrador, cerrado, cancelado) y, dentro de cada uno, por inicio del periodo, el más reciente primero.
- RF-17: EL SISTEMA permitirá filtrar por estado, por alcance, por periodo, por texto del título y por «Soy responsable».
- RF-18: EL SISTEMA mostrará junto a cada estado cuántos objetivos cumplen los demás filtros.
- RF-19: EL SISTEMA mostrará el formulario de alta solo cuando se pida.
- RF-20: SI no hay objetivos, ENTONCES EL SISTEMA distinguirá si se debe a los filtros elegidos o a que no hay ninguno.

### Ritmo
- RF-21: MIENTRAS un objetivo esté activo, EL SISTEMA mostrará junto a su avance el porcentaje transcurrido de su periodo, contando los días completos anteriores a hoy.
- RF-22: MIENTRAS un objetivo esté activo, EL SISTEMA indicará «Al ritmo» si su avance es igual o mayor que el periodo transcurrido y, si es menor, cuántos puntos va por detrás.
- RF-23: EL SISTEMA no usará el ritmo para cambiar el estado, el avance ni los puntos.

### Ficha
- RF-24: EL SISTEMA mostrará en la ficha los resultados clave, la cobertura y los hitos, y aparte el avance, los datos y los observadores.
- RF-25: EL SISTEMA mostrará los formularios de edición solo cuando quien gestiona el objetivo los pida.
- RF-26: EL SISTEMA permitirá a quien gestiona el objetivo editar título, descripción, responsable y periodo, y de cada resultado clave su título, unidad, valor inicial, meta y cálculo.
- RF-27: CUANDO se pida quitar un resultado clave, EL SISTEMA pedirá confirmación.

## Requisitos no funcionales
- Sin dependencias nuevas. El cambio de datos es aditivo: la versión anterior de la API sigue funcionando.
- El listado y la ficha mantienen los límites de la spec 004 (menos de 300 ms con el tamaño de diseño).
- Las dos pantallas se pueden usar a 375 px de ancho sin desplazamiento horizontal, y en modo claro y oscuro.
- Textos en español por i18n.

## Casos límite
- **Cambio de responsable:** el anterior deja de ver el objetivo si no lo ve por otro motivo.
- **Observador que pasa a inactivo:** sigue en la lista y se puede quitar; no puede entrar.
- **Administrador, Dirección o líder designado observador:** se admite; conserva el acceso si pierde el rol.
- **Periodo sin empezar o terminado:** el transcurrido es 0 % o 100 %.
- **Proyecto de alcance que la persona no ve:** no se muestra su nombre.

## Fuera de alcance
- Designar equipos enteros o roles como observadores.
- Avisar a la persona designada.
- Objetivos en el MCP, en las búsquedas o en los informes.
- Cambiar el cálculo del avance o la XP.

## Criterios de finalización
- RF-1 a RF-14 y RF-16 a RF-18 con pruebas HTTP, incluida la fila de la matriz de permisos.
- RF-5, RF-19 a RF-22 y RF-25 a RF-27 con pruebas de interfaz.
- Recorrido en previsualización como administrador, líder, responsable miembro, observador designado y persona sin acceso.

## Dudas abiertas
Ninguna.
