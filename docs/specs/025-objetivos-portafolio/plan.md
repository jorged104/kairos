# Plan 025 — Objetivos por programa y proyecto

1. Mantener objective_projects como fuente de vínculos directos. Tras cargar
   esos IDs, usar PortfolioProjects de sqlc para recorrer en memoria la jerarquía
   completa, incluidos los nodos archivados intermedios. Indexar por ID y
   recorrer ancestros hasta la profundidad de proyectos de la spec 004.
   Filtrar por SeesProject al emitir cada fila, después de resolver la unión.
2. Añadir is_program al listado paginado de proyectos. Reutilizar la autorización
   del servicio de proyectos también al quitar un vínculo. Mantener la transacción
   y auditoría de change. El listado de objetivos no expande proyectos.
3. Activar el módulo y exigir work:read en ambas rutas. Compartir entre alta
   y ficha un catálogo paginado con TanStack Query. Diferenciar vínculos
   directos y heredados, ofrecer búsqueda y editar los datos con PATCH.
4. Validar con make test-api y make test-web. En una sesión de gestión vincular
   un programa, añadir un hijo, vincularlo directamente y quitar el programa.
   Repetir la lectura como miembro con acceso parcial y revisar el contador.
   Medir la ficha con 500 proyectos y 50 000 tareas (objetivo de la 004, <300 ms).

## Compatibilidad y reversión
Publicar primero la API. El cliente anterior ignora campos adicionales. Para
revertir, desactivar el módulo y volver a la API anterior. Los vínculos directos
siguen en la misma tabla y los heredados nunca se persisten.
