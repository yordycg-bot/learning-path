# Arrays & Slices

## Arrays

- Formas de declarar un array:
    - Indicando el tamano: `numbers := [5]int{1,2,3,4,5}`.
    - Solo indicando los elementos: `numbers := [...]int{1,2,3,4,5}`.
- Para "mostrar" un array debemos usar el placeholder `%v`.
- Para iterar sobre un array lo recomendado es usar `range`, porque facilita
  y simplifica el codigo, muy similar a `range` de Python.
- Su tamano esta codificado en su tipo (por debajo), si intentamos pasar un
  `[4]int` a una funcion que esperaba recibir `5[int]`, no se compilara, por que
  son tipo (tamanos) diferentes.

## Slices

- En palabras simples son arrays dinamicos, permiten cualquier tamano.
- Resuelven el problema de "codificar" el tamano del array junto a su tipo.
- Sintaxis:
    - `numbers := []int{1,2,3}`.

## Tests

- Siempre debemos cuestionarnos el valor que apotan los tests.
- El **objetivo** siempre debe ser en tener la mayor confienza posible en nuestro
  codigo. Tener muchos tests puede convertirse en un problema de mantenimiento.
  **Cada test tiene un coste!**.
