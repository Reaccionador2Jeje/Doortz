# Doortz Language

Doortz is a behavior-oriented language. Its first runtime combines behavior declarations and event-driven instances with a small expression language.

## Run

```sh
go run ./cmd/doortz run examples/door.dor
go run ./cmd/doortz run examples/expressions.dor
```

## Values and variables

```dor
let width = 7
let height = 6
let area = width * height
let label = "Area: " + area
print label
print (width + height) * 2
```

Variables are declared once with `let`. Current runtime values are integers, strings, and booleans. Expressions support parentheses, unary minus, integer arithmetic (`+`, `-`, `*`, `/`, `%`), string concatenation with `+`, and equality/inequality (`==`, `!=`). Division is integer division and division by zero is an error.

## Behaviors and instances

```dor
behavior Door {
    state closed
    on open {
        set state open
        emit door.opened
    }
}
create Door as frontDoor
send frontDoor open
print frontDoor.state
```

A behavior declares one initial state and event handlers. An instance starts in that state. `send` dispatches an event to its handler; `set state` changes the instance state and `emit` writes an event notification to standard output. Instance state can be read with `instanceName.state`.

## Digital entities

A behavior is a reusable definition. Each `create` statement constructs a separate entity instance with its own identity and current state:

```dor
create Door as frontDoor
create Door as backDoor
send frontDoor open
print frontDoor.state
print backDoor.state
```

Both entities use the same behavior definition, but changing `frontDoor` does not change `backDoor`. The current runtime models one named state per entity; richer named properties and entity-to-entity references are future language work.

## Current language boundaries

This is an intentionally small v0.2 runtime. It does not yet include user-defined functions, conditionals, loops, collections, imports, static type declarations, or a bytecode compiler. Unknown variables, invalid operators, duplicate declarations, missing handlers, and division by zero produce runtime errors.
