# Roadmap

Work not yet done. An entry is deleted once it is.

## More strict checks

`Document.ValidateStrict` reports what the specifications allow but a document
rarely means: an unknown format, and a key outside the components that would
not do as a component's. Other advice it could check, each with a real case
first:

- an empty `enum`, which JSON Schema 2020-12 says "SHOULD have at least one
  element" and which allows no value at all; Notion's undocumented
  specification had it twice, and downstream it was taken for a plain string;
- an `example` its schema would reject for more than its kind, which
  `Validate` already checks;
- a parameter without a `description`; `Validate` already requires a
  response's.

## Legal documents that are rejected

`Validate` is for what the specifications forbid, but also rejects some
documents they allow. For each, decide whether it stays, moves to
`ValidateStrict` or goes:

- `required` naming a property that a schema of type `object` does not
  declare, as one beside an `allOf` that declares it does;
- a single response that is not a successful one, which OpenAPI only says it
  SHOULD be;
- a status code Go has no name for, such as 499;
- `explode` where it has no effect;
- a response whose `description` is empty;
- a `default` spelled differently from its `enum` value, as `1.0` and `1`;
- a path item with a `$ref`;
- a component that is a reference to another reference, which fails to load
  where something refers to it.

## What Validate misses

- An unknown field in a server, a server variable or external documentation
  passes, where every other object reports it.
- An `operationId` is checked to be unique among the paths, but not among the
  webhooks and callbacks.

## What 3.0 and 3.2 have of their own

A document of version 3.0 or 3.2 is accepted, but not what only that version
has: `nullable` and a boolean `exclusiveMinimum` of 3.0, or the `query`
operation of 3.2.

## Paths with a percent sign

`Path.Parse` returns a format string but does not escape a `%` in the path,
so `/a%20b/{id}` formats wrongly.

## Writing YAML

A document read from YAML can only be written as JSON. Writing it back in the
format it came in was a goal from the start.
