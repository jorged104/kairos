# Tareas 025 — Objetivos por programa y proyecto

- [x] T01 Revisar las specs 004, 010, 023 y las pantallas ocultas.
- [x] T02 Definir cobertura, solapamientos y contrato aditivo (RF-2 a RF-6).
- [x] T03 Resolver programas, visibilidad y desvinculación en la API (RF-3 a RF-6).
- [x] T04 Añadir pruebas HTTP de jerarquía, permisos y vínculos directos.
- [x] T05 Activar menú y rutas con permisos y actualizar sus pruebas (RF-1).
- [x] T06 Compartir selector paginado, buscar, distinguir procedencia y editar (RF-2).
- [x] T07 Ejecutar las suites de API con PostgreSQL y de interfaz, go vet y build.
- [x] T08 Probar edición concurrente con dos usuarios, traslado de un proyecto,
  orígenes visibles y rendimiento con 500 proyectos y 49 910 tareas.
- [ ] T09 Tras el despliegue, comprobar el flujo en previsualización como
  responsable y como lector con acceso parcial.

## Evidencia local
- API completa con PostgreSQL. Tras incorporar los códigos de programa se
  repitieron las pruebas de objetivos, vínculos ocultos, auditoría y rendimiento.
- TestWorkPerformance, mediana de cinco lecturas del objetivo con 500 proyectos
  de un programa, 42 ms frente al límite de 300 ms en la última ejecución local.
- Frontend, 243 pruebas en 44 archivos y compilación de producción correctas.
