# CONTRATO — cortex9-dep-blast-radius (`blast`)

## Dolor
Actualizar una dependencia es una apuesta: el changelog dice "mejoras internas" y no se sabe qué paquetes y qué
tests de *tu* código van a romperse. Correr todo no alcanza para decidir antes, ni para saber qué mirar primero.

## Mecanismo
1. **Qué cambió (dominio):** se comparan las dos versiones de la dependencia función por función (huella de la
   firma y del cuerpo normalizado). Cambiadas = modificadas o borradas.
2. **Qué se usa de verdad (adaptador):** grafo de llamadas del módulo con sus tests, construido con SSA y
   **VTA** (Variable Type Analysis), que resuelve llamadas por interfaz y por valores de función según los tipos
   que realmente fluyen, no todas las implementaciones posibles (CHA queda como opción para comparar). Una
   función que crea un closure tiene arista hacia él.
3. **Alcanzabilidad (dominio):** desde cada test (`TestXxx`), BFS hasta las funciones cambiadas de la
   dependencia; distancia y camino de ejemplo.
4. **Puntaje (dominio):** `riesgo(test) = Σ_f 1/d(test, f) × (1 + β·churn(pkg))`, con `churn` normalizado a [0, 1]
   (líneas agregadas + borradas por paquete en el historial de git) y `β = 0,5`. Riesgo de un paquete = suma de
   sus tests. Ranking descendente.
5. **Verificación (opcional):** corre los tests reales con la versión nueva (`-modfile` temporal con `replace`) y
   calcula la correlación de Spearman (rangos promedio en empates) entre riesgo y tests rotos.

## Puertos
- `ModGraph`: dónde está cada versión de la dependencia y cómo correr los tests con la nueva.
- `CallGraph`: grafo de llamadas y lista de tests del módulo.
- `APISource`: huellas por función de una versión de la dependencia.
- `Churn`: líneas cambiadas por archivo (git en vivo o un `numstat` guardado).
- `Scorer`: el dominio (puntaje, ranking y Spearman).

## CLI
```
blast rank   -dep MOD -new DIR [-old DIR] [-algo vta|cha] [-churn git|none|FILE] [-top N] [-json] [-fail-above X] [PATRONES]
blast verify -dep MOD -new DIR [mismas opciones] [-min-spearman 0.7]
```
Códigos: `rank` 0, o 1 si algún test supera `-fail-above`; `verify` 0 si Spearman ≥ umbral, 1 si no; 2 error.

## Aceptación
Monorepo de ejemplo (10 paquetes, dependencia `money` v1 → v2 con cambios que rompen, uno que no rompe y una
función intacta): el ranking por paquete correlaciona con los tests rotos reales con **Spearman ≥ 0,7**, medido
corriendo los tests de verdad con la versión nueva. Tests de dominio: BFS, diff de API, puntaje y Spearman.
