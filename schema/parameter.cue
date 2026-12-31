package schema

import "github.com/opencharly/spec/schema"

// #ParameterType — the row of the capability type `parameter` (D-PARAMETER-1). An entry under `need:` or `use:`
// declares the parameter. The node that references the declaring one gives the value under `provide:`, and for a
// pipeline the one who runs it does.
#ParameterType: {
	key:     schema.#Name
	need:    schema.#ParameterNeed
	use:     schema.#ParameterUse
	provide: #ParameterProvide
}

// #ParameterProvide — the value. A box's is one of the choices its declaration lists (D-PARAMETER-3).
#ParameterProvide: {
	value!: schema.#Text
}
