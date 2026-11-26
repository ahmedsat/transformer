package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type Transform struct {
	Name    string   `json:"name"`
	Args    []any    `json:"args"`
	Returns []string `json:"returns"`
}

type IO struct {
	Name string
	Path string
	file *excelize.File
}

type Schema struct {
	Inputs     []IO           `json:"inputs"`
	Outputs    []IO           `json:"outputs"`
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

	for i := range s.Inputs {
		var err error
		s.Inputs[i].file, err = excelize.OpenFile(s.Inputs[i].Path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "can not open input file %s: %v\n", s.Inputs[i].Name, err)
			os.Exit(1)
		}
	}

	if s.Vars == nil {
		s.Vars = make(map[string]any)
	}

	for _, t := range s.Transforms {
		switch t.Name {
		case "printf":
			s.printf(t)
		case "read-cell":
			s.readCell(t)
		case "filter":
			s.filter(t)
		default:
			fmt.Fprintf(os.Stderr, "Unknown transformation %s\n", t.Name)
			os.Exit(1)
		}
	}
}

func (s *Schema) filter(t Transform) {
	if len(t.Args) != 6 {
		fmt.Fprintf(os.Stderr, "read-cell needs 6 arguments but we got %d\n", len(t.Args))
		os.Exit(1)
	}
	inputFileName, ok := t.Args[0].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: input file name must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}
	sheetName, ok := t.Args[1].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: sheet name must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}
	searchColumn, ok := t.Args[2].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: search column must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}
	searchColumnIndex := ExcelColumnToIndex(searchColumn)

	comparator, ok := t.Args[3].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: comparator must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}

	searchValue, ok := t.Args[4].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: search value must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}

	targetColumn, ok := t.Args[5].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: target column must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}
	targetColumnIndex := ExcelColumnToIndex(targetColumn)

	inputFile := s.getInput(inputFileName)
	rows, err := inputFile.GetRows(sheetName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "can not get data from sheet %s in input file %s: %v\n", sheetName, inputFileName, err)
		os.Exit(1)
	}

	if len(t.Returns) != 1 {
		fmt.Fprintf(os.Stderr, "filter needs 1 return but we got %d", len(t.Args))
		os.Exit(1)
	}

	s.Vars[t.Returns[0]] = []string{}

	for i, row := range rows {
		if len(row) < max(targetColumnIndex, searchColumnIndex) {
			fmt.Fprintf(os.Stderr, "row %d is to short, so we ignored it.\n", i+1)
			continue
		}
		if compare(row[searchColumnIndex-1], comparator, searchValue) {
			s.Vars[t.Returns[0]] = append(s.Vars[t.Returns[0]].([]string), row[targetColumnIndex-1])
			fmt.Println(inputFile.GetCellValue(sheetName, fmt.Sprintf("%s%d", targetColumn, i+1)))
		}
	}
}

func compare(v1, comparator, v2 string) bool {
	switch comparator {
	case "eq", "=", "==", "EQ", "Eq":
		return v1 == v2
	default:
		fmt.Fprintf(os.Stderr, "Unknown comparator %s\n", comparator)
		os.Exit(0)
		return false
	}
}

func (s *Schema) readCell(t Transform) {
	if len(t.Args) != 3 {
		fmt.Fprintf(os.Stderr, "read-cell needs 3 arguments but we got %d", len(t.Args))
		os.Exit(1)
	}
	inputFileName, ok := t.Args[0].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: input file name must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}
	sheetName, ok := t.Args[1].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: sheet name must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}

	cellIndex, ok := t.Args[2].(string)
	if !ok {
		fmt.Fprintf(os.Stderr, "read-cell: cell index must be string, we got %T\n", t.Args[0])
		os.Exit(1)
	}

	inputFile := s.getInput(inputFileName)
	value, err := inputFile.GetCellValue(sheetName, cellIndex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "can not get cell %s value from sheet %s in input file %s: %v\n", cellIndex, sheetName, inputFileName, err)
		os.Exit(1)
	}

	if len(t.Returns) != 1 {
		fmt.Fprintf(os.Stderr, "read-cell needs 1 return but we got %d", len(t.Args))
		os.Exit(1)
	}
	s.Vars[t.Returns[0]] = value
}

func (s *Schema) getInput(inputFileName string) *excelize.File {
	for _, input := range s.Inputs {
		if input.Name == inputFileName {
			return input.file
		}
	}
	fmt.Fprintf(os.Stderr, "can not fount input file %s\n", inputFileName)
	os.Exit(0)
	return nil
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
		os.Exit(0)
	}
	fmt.Printf(formatString, t.Args[1:]...)
}

func ExcelColumnToIndex(col string) int {
	col = strings.ToUpper(col)

	index := 0
	for _, c := range col {
		index = index*26 + int(c-'A'+1)
	}

	return index
}

func FormatExcelDate(date string) (string, error) {
	t, err := time.Parse("01-02-06", date)
	if err != nil {
		return "", err
	}

	return t.Format("02/01/2006"), nil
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

	for k, v := range s.Vars {
		fmt.Println(k, " => ", v)
	}

	dates := s.Vars["dates"].([]string)
	fmt.Println(FormatExcelDate(dates[len(dates)-1]))

}
