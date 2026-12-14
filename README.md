# Doortz

**Doortz** es una propuesta de lenguaje de programación orientado a entidades y eventos. Permite definir entidades, sus estados, los eventos que reciben y las reacciones que ejecutan.

> **Estado del proyecto:** etapa de diseño. La sintaxis de este repositorio es una propuesta inicial; todavía no hay compilador, intérprete ni runtime implementados.

## Idea central

Un programa Doortz describe entidades con un estado explícito y transiciones provocadas por eventos. Las reglas de transición indican qué evento se acepta, en qué estado, qué acciones ocurren y cuál será el siguiente estado.

## Ejemplo de diseño

```doortz
entity Puerta {
  state Cerrada
  state Abierta
  initial Cerrada

  on Abrir when state == Cerrada {
    emit Sonido("clic")
    transition to Abierta
  }

  on Cerrar when state == Abierta {
    transition to Cerrada
  }
}

create puerta as Puerta
send Abrir to puerta
```

El ejemplo ilustra la dirección de diseño; no se puede ejecutar todavía.

## Objetivos iniciales

- Hacer explícitos los estados válidos de cada entidad.
- Modelar el comportamiento como reacciones a eventos.
- Facilitar la lectura de las transiciones y sus condiciones.
- Definir reglas claras para eventos inválidos, concurrencia y efectos secundarios antes de implementar el runtime.

## Documentación

- [Diseño inicial del lenguaje](docs/language-design.md)
- [Hoja de ruta](ROADMAP.md)

## Participar

Las propuestas y discusiones son bienvenidas mediante Issues y Pull Requests. Por ahora, las decisiones descritas en `docs/language-design.md` son provisionales y pueden cambiar.

## Licencia

Aún no se ha elegido una licencia. Hasta que se agregue una, no se concede una licencia explícita para reutilizar, distribuir o modificar este material.
