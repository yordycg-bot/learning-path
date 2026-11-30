# Iteration

## String

- `strings.Builder`: Evita copiar el acumulador en cada iteracion (O n^2).
- `Builder.WriteString()`: Concatenar strings.
- `Builder.String()`: Retorna el valor acumulado de tipo string.

## Benchmark

- Caracteristica muy similar a los test en Go.
- `b *testing.B` nos da acceso a la funcion `Loop()`.
- `b.Loop()`: Retorna true siempre que el punto de referencia continue ejecutandose,
  asi nosotros no debemos gestionar `b.N`.
- `go test -bench=.`: Ejecutar un benchmark.
    - `ns/op`: x nanosegundos por operacion. (Depende el equipo)
- `go test -bench=. -benchmem`: Bandera que retorna informacion sobre la asignacion de memoria.
    - `B/op`: Numero de bytes asignado por iteracion.
    - `allocs/op`: Numero de memoria asignada por iteracion
    - Resultado 30/11/2026:
        - BenchmarkRepeat-8 | 21454452 | 71.11 ns/op | 8 B/op | 1 allocs/op
