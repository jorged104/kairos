# Plan 026 — Acceso a los objetivos y rediseño de sus pantallas

1. Migración 00022: tabla `objective_observers` (objetivo, persona). Aditiva.
2. Permiso `objectives:read:all` para `admin`, `director` y `lead`. `Principal.SeesObjective`
   es la regla única: ese permiso, ser responsable, gestionar el objetivo o ser observador.
   El listado aplica la misma regla en SQL. La lista de observadores se lee en cada petición,
   sin pasar por la caché del principal (RF-12).
3. `POST /api/objectives/{id}/observers` y `DELETE /api/objectives/{id}/observers/{user}`,
   que devuelven la ficha como los demás vínculos. La ficha añade `observers`.
4. El listado añade `q`, `counts` por estado, `scope_team`, `scope_project`, `key_results_total`
   y `key_results_done`. `GET /api/me` añade `sees_objectives` para la navegación (RF-5).
5. Frontend: piezas en `src/features/objectives/`. El ritmo se calcula en el navegador.

## Compatibilidad y reversión
Primero la migración y la API. Todos los campos son nuevos. Al volver a la API anterior los
objetivos vuelven a ser visibles para todos; la tabla de observadores se conserva.
