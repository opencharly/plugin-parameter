package parameter

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAParameterIsDeclaredAndGivenItsValue(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#ParameterType.need": {
			`{}`: true,
			`{"description":"The size.","one_of":["small","large"]}`: true,
			`{"default":"small"}`: false,
			`{"value":"small"}`:   false,
			`{"exclusive":true}`:  false,
		},
		"#ParameterType.use": {
			`{}`: true,
			`{"one_of":["small","large"],"default":"small"}`: true,
			`{"default":3}`:     false,
			`{"value":"small"}`: false,
		},
		"#ParameterType.provide": {
			`{"value":"small"}`:                   true,
			`{}`:                                  false,
			`{"value":3}`:                         false,
			`{"value":"small","default":"large"}`: false,
		},
		"#ParameterType.key": {`"size"`: true, `"SIZE"`: false, `"disk_size"`: false},
	})
}
