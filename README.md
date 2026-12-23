# plugin-parameter

The capability type `parameter`: a value that a node takes from whoever uses it.

## What it provides

- `type:parameter` — an entry of `need:` or `use:` that declares a parameter, and an entry of `provide:` that gives
  it a value.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  parameter: '@github.com/opencharly/plugin-parameter:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-parameter/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A box then offers a choice, and the box that starts from it chooses:

```yaml
runtime:
  description: A language runtime in three sizes.
  from: fedora-image                # a node of your repository: the image it starts from
  need:
    parameter:
      size: {description: How much of the runtime to install., one_of: [small, medium, large]}

web-tools:
  description: The tools of the web team.
  from: runtime
  provide:
    parameter:
      size: {value: medium}
```

- Under `need:`, whoever starts from the node has to give the value.
- Under `use:`, the value is optional, and `default:` is what the node takes without one.
- A box lists the values it accepts in `one_of`. A pipeline may leave `one_of` out and take any text; the one who
  runs the pipeline gives the value.
- A name is in lower case with hyphens, such as `disk-size`.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-parameter/plugin-parameter/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
