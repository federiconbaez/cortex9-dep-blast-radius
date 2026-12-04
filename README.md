# blast — qué se rompe si actualizás esta dependencia

El changelog dice "mejoras internas". `go get -u` y CI te van a decir *después* qué se rompió. `blast` te lo dice
**antes**, y en orden: compara las dos versiones de la dependencia función por función, sigue el grafo de
llamadas de tu módulo desde cada test hasta lo que cambió (incluido lo que cambió *adentro* de la dependencia) y
ordena paquetes y tests por riesgo, con el camino que los conecta.

```
$ cd examples/shop && blast verify -dep example.com/money -new ../money-v2 -churn none -top 3
example.com/shop → 4 funciones cambiadas en example.com/money (grafo vta)
  modificada example.com/money.Convert
  modificada example.com/money.Format
  refactor   example.com/money.Percent
  modificada example.com/money.Round

paquetes por riesgo:
  paquete                        riesgo en riesgo  churn
  pricing                          1.75     4/5     0.00
  fx                               1.50     3/4     0.00
  invoice                          1.50     3/4     0.00
  notify                           1.00     2/3     0.00
  report                           1.00     2/4     0.00
  catalog                          0.92     3/3     0.00
  tax                              0.79     2/3     0.00
  cart                             0.79     3/4     0.00
  auth                             0.00     0/3     0.00
  search                           0.00     0/3     0.00

tests por riesgo:
    0.50  fx.TestToUSD
          fx.TestToUSD → (fx.Rates).To → example.com/money.Convert
    ...

verificación con la versión nueva: 6 de 36 tests rotos
rotos con riesgo > 0: 6 de 6; tests con riesgo > 0: 22
Spearman por paquete: 0.750   por test: 0.564
```

## Instalación

```
go install github.com/federiconbaez/cortex9-dep-blast-radius/cmd/blast@latest
```

## Uso

```
blast rank   -dep MÓDULO -new DIR|VERSIÓN [-old DIR] [-dir .] [-algo vta|cha] [-churn git|none|ARCHIVO]
             [-since 180.days] [-churn-weight 0.5] [-refactor-weight 0.25] [-top 15] [-json] [-fail-above X] [PATRONES]
blast verify (mismas opciones) [-min-spearman 0.7]
```

- `-new` es un directorio con el código de la versión nueva o una versión (`v1.4.0`, se descarga al caché).
- `-old` por defecto es la versión que el módulo usa hoy (`go list -m`, respeta `replace`).
- `rank` no corre nada: solo analiza. `verify` además corre tus tests con la versión nueva usando un `go.mod`
  temporal (`-modfile`), **sin tocar el tuyo**, y mide qué tan bien acertó el ranking.
- `-json` devuelve funciones cambiadas, tests y paquetes con puntaje, y para cada test los cambios que alcanza
  con distancia y camino.

Códigos: `rank` 0, o **1** si algún test supera `-fail-above` (para usarlo como compuerta en el PR de
Renovate/Dependabot); `verify` 0 si Spearman por paquete ≥ `-min-spearman`, 1 si no; **2** error.

## Cómo funciona

1. **Qué cambió.** Para cada función y método de las dos versiones, dos huellas:
   - *hash* de la secuencia de tokens sin comentarios (un `gofmt` o un comentario no cuentan como cambio);
   - *comportamiento*: multiconjunto de firma, llamadas, literales, operadores y palabras de control. Si el hash
     cambió pero el comportamiento no (variables intermedias, renombres locales, reordenamientos), es un
     **refactor** y pesa 0,25 en vez de 1.
2. **Qué se usa de verdad.** Grafo de llamadas de todo el programa (tu módulo, sus tests y las dependencias)
   con SSA y **VTA**, que resuelve llamadas por interfaz y por valores de función según los tipos que realmente
   fluyen hasta ese punto, no todas las implementaciones posibles como CHA. Crear un closure cuenta como
   llamarlo (`t.Run`, `sort.Slice`, goroutines).
3. **Alcanzabilidad.** BFS desde cada `TestXxx` hasta las funciones cambiadas: distancia mínima y un camino.
   Como el grafo incluye la dependencia por dentro, un test que solo llama a `money.Parse` (que no cambió)
   igual queda en riesgo porque `Parse` llama a `Round`, que sí cambió.
4. **Puntaje.** `riesgo(test) = Σ peso(cambio) / distancia × (1 + β·churn(paquete))`, con el churn (líneas
   agregadas + borradas en `git log --numstat`) normalizado al paquete con más churn y β = 0,5. El riesgo de un
   paquete es la suma de sus tests.
5. **Verificación.** Corre los tests con la versión nueva y calcula Spearman (rangos promedio en empates) por
   paquete (riesgo contra cantidad de tests rotos) y por test (riesgo contra roto/no roto). Un paquete que no
   compila con la versión nueva cuenta todos sus tests como rotos.

## Resultados medidos (`make demo`, en cada CI)

Monorepo de ejemplo `examples/shop`: 10 paquetes, 36 tests, dependencia `money` v1 → v2 con tres cambios de
comportamiento (redondeo bancario en `Round`, formato local en `Format`, `Convert` que redondea en vez de
truncar), un refactor sin cambio de comportamiento (`Percent`) y funciones intactas. Con v2 se rompen 6 tests en
4 paquetes.

| configuración | rotos con riesgo > 0 | tests marcados | Spearman paquete | Spearman test |
|---|---|---|---|---|
| **VTA + refactor 0,25 (por defecto)** | 6 de 6 | 22 de 36 | **0,750** | **0,564** |
| CHA + refactor 0,25 | 6 de 6 | 36 de 36 | 0,817 | 0,518 |
| VTA sin distinguir refactors | 6 de 6 | 22 de 36 | 0,583 | 0,338 |

Cómo leerla, sin maquillaje:

- **Ningún test roto quedó con riesgo 0** en ninguna configuración.
- **VTA descarta 14 de los 36 tests** (auth, search, los de CSV de `report`, los que no tocan importes); CHA
  marca los 36 porque cualquier llamada por interfaz puede ir a cualquier implementación, y eso le da un Spearman
  por paquete más alto en este ejemplo solo porque la suma crece con la cantidad de tests del paquete. Por test,
  VTA es mejor.
- **La distinción de refactors se agregó después de medir**: sin ella, el refactor de `Percent` inflaba a
  `pricing` y `tax` y el Spearman por paquete era 0,583, por debajo del criterio. Está como opción
  (`-refactor-weight 1`) para que la comparación sea reproducible.
- Es **un** ejemplo escrito para este repo. El número es una medida de que el mecanismo funciona de punta a
  punta, no una garantía sobre tu código: por eso existe `verify`, para medirlo sobre el tuyo.
- El peso del churn no se evalúa en la aceptación (`-churn none`): el ejemplo no tiene historial propio.

## Límites

- Un test alcanzado no es un test roto: que llegue a `Round` no significa que use un valor que redondee distinto.
  El puntaje ordena *dónde mirar primero*; la respuesta exacta la da `verify`.
- Solo cambios en funciones y métodos. Cambios en variables y constantes de paquete, en tipos (campos nuevos de
  un struct) o en `init` no se ven.
- Llamadas por reflexión, `plugin` o cgo no aparecen en el grafo.
- Cargar SSA de todo el programa con sus dependencias cuesta: segundos en un módulo chico, minutos en uno grande.
- Los métodos genéricos se nombran con los parámetros de tipo del receptor (`(*pkg.List[T]).Push`): si la versión
  nueva los renombra, aparece como borrado + nuevo.

## Arquitectura

```
              ┌─────────────── internal/domain/blast (puro) ───────────────┐
              │ DiffAPI → Reach (BFS) → Score → Packages → Evaluate (Spearman) │
              └──▲─────────────▲──────────────▲───────────────▲──────────────┘
      ports.APISource   ports.CallGraph   ports.Churn     ports.ModGraph
      adapters/apisrc   adapters/ssagraph adapters/churn  adapters/gomod
      (go/parser,       (go/packages,     (git log        (go list -m, go mod download,
       tokens, huella)   SSA, VTA/CHA)     --numstat)      go test -json -modfile)
 internal/app: Rank, Verify            cmd/blast: CLI, -json, códigos 0/1/2
```

`scripts/check-hexagonal.sh` verifica en CI que el dominio no importe E/S ni capas externas.

## Desarrollo

```
make lint   # gofmt, go vet, capas, golangci-lint
make test   # go test -race -short ./...
make demo   # verify sobre examples/shop y la aceptación con las comparaciones
```
