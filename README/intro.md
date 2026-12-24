This module is deliberately kept focused on representing and validating a
specification. Transformations that not everyone needs — merging, flattening, deduplicating,
enriching, generating code — live in [separate modules](#the-openapi-family) so that
users who only want to parse, validate, and prettify a spec don't pay for them.

References to other files are not supported, and a document read from YAML is written as JSON.
