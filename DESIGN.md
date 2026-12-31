# DESIGN.md — plugin-parameter: the type `parameter`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `parameter`, which this repository serves. Its rules have ids of their own,
`D-PARAMETER-<n>`.

**D-PARAMETER-1 The capability type `parameter` is a value that a node takes from whoever uses it, named by
its author.** Under `need:` or `use:` a node declares the parameter with `description`; under `provide:`
the node that references the declaring one gives the value in `value`.

**D-PARAMETER-2 Under `need:`, whoever starts from the node has to give the value; under `use:`, the value is
optional and `default:` is what the node takes without one.**

**D-PARAMETER-3 A box's `parameter` is a bounded choice: its entry of `need:` or `use:` carries `one_of`,
and its value selects content and is never substituted into text.** A pipeline's `parameter` is any text, so
it may leave `one_of` out, and the one who runs the pipeline gives the value.

**D-PARAMETER-4 A parameter name is in lower case with hyphens, such as `disk-size`.**

## Shapes

`schema/parameter.cue` holds `#ParameterType`, `#ParameterProvide` and the parameter rows of the contract's
capability table.
