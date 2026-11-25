package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Transform struct {
	Name    string `json:"name"`
	Args    []any  `json:"args"`
	Returns []any  `json:"returns"`
}

type Files map[string]string

type Schema struct {
	Inputs     Files          `json:"inputs"`
	Outputs    Files          `json:"outputs"`
	Vars       map[string]any `json:"vars"`
	Transforms []Transform    `json:"transforms"`
}

func (s Schema) String() string {
	bytes, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(bytes)
}

func (s *Schema) Evaluate() {
	for _, t := range s.Transforms {
		switch t.Name {
		case "printf":
			s.printf(t)

		default:
			fmt.Fprintf(os.Stderr, "Unknown transformation %s\n", t.Name)
			os.Exit(1)
		}
	}
}

func (*Schema) printf(t Transform) {
	argsLen := len(t.Args)
	if argsLen == 0 {
		fmt.Fprintln(os.Stderr, "printf must have at last one argument")
		os.Exit(1)
	}
	formatString, ok := t.Args[0].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "First argument of printf must be string, we got %T\n", t.Args[0])
	}
	fmt.Printf(formatString, t.Args[1:]...)
}

func main() {
	f, err := os.Open("query.json")
	if err != nil {
		panic(err)
	}

	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()

	s := new(Schema)
	err = dec.Decode(s)
	if err != nil {
		panic(err)
	}

	s.Evaluate()

}
