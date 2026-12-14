# Diseño inicial de Doortz

**Estado: propuesta exploratoria.** Este documento registra una posible forma del lenguaje para debatirla. No constituye una especificación estable ni describe una implementación existente.

## Modelo conceptual

- **Entidad:** instancia con identidad y datos propios.
- **Estado:** una condición identificable en la que puede encontrarse una entidad.
- **Evento:** información enviada a una entidad para solicitar que procese algo.
- **Regla de reacción:** patrón de evento y condición opcional que determina qué hacer.
- **Transición:** cambio explícito desde el estado actual a otro estado.

## Boceto de sintaxis

```doortz
entity Semaforo {
  state Rojo
  state Verde
  initial Rojo

  on Cambiar when state == Rojo {
    transition to Verde
  }

  on Cambiar when state == Verde {
    transition to Rojo
  }
}
```

La sintaxis es ilustrativa y aún no está definida formalmente.

## Preguntas que deben resolverse

1. ¿Los eventos se procesan de forma secuencial por entidad, o se permiten manejadores concurrentes?
2. ¿Qué ocurre si no hay una regla para el evento recibido en el estado actual: error, evento ignorado o manejador por defecto?
3. ¿Las transiciones son atómicas? ¿Cómo se revierten si una acción falla?
4. ¿Cómo se declaran los tipos de datos, campos, parámetros de evento y valores de retorno?
5. ¿Cómo se comunican las entidades entre sí y cómo se controla su ciclo de vida?
6. ¿Qué garantías ofrece el sistema para efectos externos, persistencia y manejo de errores?

## Principios propuestos

- Mantener las transiciones visibles y fáciles de rastrear.
- Separar la definición del comportamiento de la creación de instancias.
- Evitar comportamientos implícitos ante eventos no manejados.
- Documentar con precisión los efectos secundarios y el orden de ejecución.

Estas son propuestas para orientar la discusión, no decisiones finales.
