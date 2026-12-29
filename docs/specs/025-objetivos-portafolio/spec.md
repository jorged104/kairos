# Spec 025 — Objetivos por programa y proyecto

**Estado:** Propuesta para revisión, 2026-12-29.

## Contexto y objetivo
La spec 004 ya aporta objetivos, resultados clave, estados, auditoría y vínculos
directos. El menú y las rutas están desactivados. La ficha solo muestra proyectos
directos y el selector se queda en los primeros 100. En la spec 010, Portafolio
es una vista y cada agrupación persistente es un programa. Se usará ese grupo
para mantener la cobertura de un objetivo al día aunque se reorganice el trabajo.

## Usuarios / actores
Quienes tienen work:read consultan objetivos. Los permisos de la spec 004
determinan quién crea, edita o cambia de estado. Rige la visibilidad de la 023.

## Historias de usuario
- H1. Como líder quiero combinar dos programas y un proyecto independiente.
- H2. Como responsable quiero conservar un proyecto aunque salga del programa.
- H3. Como lector quiero distinguir el trabajo cubierto del avance medido por resultados.

## Requisitos funcionales (criterios de aceptación en EARS)
- RF-1. Con work:read el sistema ofrecerá listado y ficha desde el menú y por URL.
- RF-2. Quien gestione el objetivo podrá editar título y periodo con la versión
  que abrió, y vincular o quitar proyectos y programas visibles. El selector
  distinguirá ambos tipos y permitirá buscar en todas las páginas.
- RF-3. Al consultar, cada vínculo directo a un programa no archivado incluirá
  a sus descendientes no archivados a cualquier profundidad. Un proyecto común
  solo se incluye a sí mismo. Se excluyen plantillas y bandejas personales.
- RF-4. Si hay solapamientos, cada proyecto aparecerá una vez. Un vínculo directo
  prevalece y se puede quitar. Uno heredado se puede vincular directamente para
  conservarlo. Al quitar el grupo se mantienen los demás vínculos y sus aportes.
- RF-5. Si un proyecto no es visible, solo sumará uno al contador de ocultos.
  La pertenencia no otorgará permisos. El avance seguirá dependiendo de los
  resultados clave, sin incorporar tareas automáticamente.
- RF-6. GET /api/projects añade is_program a cada elemento. La ficha y las
  mutaciones de objetivo añaden is_program e inherited a cada elemento de
  projects. El campo opcional program_keys indica los códigos de los programas
  vinculados que cubren esa fila y que el lector puede ver, del más próximo
  al más general. Se conservan las rutas POST y DELETE de la spec 004.

## Requisitos no funcionales
Sin dependencias ni migraciones. Lectura en bloque sin consultas por descendiente.
Se mantienen auditoría transaccional, permisos y textos en español por i18n.

## Casos límite
Un programa sin hijos figura por sí mismo. Los cambios de jerarquía o de marca
de programa se reflejan al volver a consultar, también para vínculos anteriores.
Un vínculo directo archivado se conserva sin expandirlo. Los vínculos automáticos
por alcance, hitos o tareas son directos como en la spec 004.

## Fuera de alcance
Crear otra jerarquía de portafolios, cambiar la fórmula de avance o alterar XP.

## Criterios de finalización
Verificar RF-1 a RF-6 con pruebas HTTP, navegación y selección. Comprobar con
dos sesiones que una edición obsoleta permite recargar sin sobrescribir cambios.

## Dudas abiertas
Confirmar en revisión que «portafolio» corresponde al programa de la spec 010.
