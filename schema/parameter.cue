package schema

import "github.com/opencharly/spec/schema"

// #ParameterType — the row of the capability type `parameter` (D-CAP-2). An entry under `need:` or `use:`
// declares the parameter, and the node that uses the declaring one gives the value under `provide:`.
#ParameterType: {
	key:     schema.#Name
	need:    schema.#ParameterNeed
	use:     schema.#ParameterUse
	provide: #ParameterProvide
}

// #ParameterProvide — the value. Whether it is one of the declared choices is the solver's to check (D-SCH-9).
#ParameterProvide: {
	value!: schema.#Text
}
