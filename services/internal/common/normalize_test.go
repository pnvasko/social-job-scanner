package common

import "testing"

func TestHybridNormalize(t *testing.T) {
	tests := map[string]string{
		" Senior—Go_Developer ": "senior go developer",
		"C++ Developer":         "cpp developer",
		"C# Developer":          "csharp developer",
		"F# Engineer":           "fsharp engineer",
		"ASP.NET Developer":     "asp dotnet developer",
		"d’Artagnan":            "d'artagnan",
		"Developers’":           "developers",
		"Vue.js / Go":           "vue js go",
		"Go\u200bDeveloper":     "go developer",
	}

	for input, expected := range tests {
		if actual := HybridNormalize(input); actual != expected {
			t.Errorf(
				"hybridNormalize(%q) = %q; want %q",
				input,
				actual,
				expected,
			)
		}
	}
}
