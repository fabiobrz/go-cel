package main

import (
	"encoding/json"
	"unsafe"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/checker/decls"
)

//export evalPolicy
func evalPolicy(policyPtr *byte, policyLen int, inputPtr *byte, inputLen int) int32 {
	policy := string(unsafe.Slice(policyPtr, policyLen))
	inputJSON := unsafe.Slice(inputPtr, inputLen)

	var input map[string]any
	if err := json.Unmarshal(inputJSON, &input); err != nil {
		return -1
	}

	env, err := cel.NewEnv(
		cel.Declarations(
			decls.NewVar("object", decls.NewMapType(
				decls.String,
				decls.Dyn,
			)),
		),
	)
	if err != nil {
		return -1
	}

	ast, iss := env.Compile(policy)
	if iss.Err() != nil {
		return -1
	}

	prg, err := env.Program(ast)
	if err != nil {
		return -1
	}

	out, _, err := prg.Eval(map[string]any{
		"object": input,
	})
	if err != nil {
		return -1
	}

	if b, ok := out.Value().(bool); ok && b {
		return 1
	}
	return 0
}

func main() {}
