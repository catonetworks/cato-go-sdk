package gqlops

import (
	"bytes"
	"fmt"
	goast "go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
	gqlparser "github.com/vektah/gqlparser/v2/parser"
)

// FilterClient keeps generated v1 response types and signatures while making
// original methods send the same selections as their Filtered counterparts.
// Run after gqlgenc, which needs the full documents to retain the Go API.
func FilterClient() error {
	content, err := os.ReadFile("client.go")
	if err != nil {
		return err
	}
	filtered, err := filterClient(content)
	if err != nil {
		return err
	}
	// #nosec G703 -- The output filename is fixed, never derived from source contents.
	return os.WriteFile("client.go", filtered, 0o600)
}

func filterClient(content []byte) ([]byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "client.go", content, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	documents := stringConstants(file)
	variables := make(map[string]map[string]bool)
	for name, literal := range documents {
		if !strings.HasSuffix(name, "FilteredDocument") {
			continue
		}
		method := strings.TrimSuffix(name, "FilteredDocument")
		original, ok := documents[method+"Document"]
		if !ok {
			return nil, fmt.Errorf("filtered operation %s has no original document", name)
		}
		document, err := strconv.Unquote(literal.Value)
		if err != nil {
			return nil, err
		}
		query, err := gqlparser.ParseQuery(&ast.Source{Name: name, Input: document})
		if err != nil {
			return nil, err
		}
		if len(query.Operations) != 1 || !strings.HasSuffix(query.Operations[0].Name, "Filtered") {
			return nil, fmt.Errorf("expected one Filtered operation in %s", name)
		}
		op := query.Operations[0]
		document = strings.Replace(document, op.Name, strings.TrimSuffix(op.Name, "Filtered"), 1)
		original.Value = "`" + document + "`"
		variables[method] = make(map[string]bool)
		for _, variable := range op.VariableDefinitions {
			variables[method][variable.Variable] = true
		}
	}
	trimRequestVariables(file, variables)

	var output bytes.Buffer
	if err := format.Node(&output, fset, file); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func trimRequestVariables(file *goast.File, variables map[string]map[string]bool) {
	for _, declaration := range file.Decls {
		function, ok := declaration.(*goast.FuncDecl)
		if !ok || function.Recv == nil || variables[function.Name.Name] == nil {
			continue
		}
		// Keep released arguments (notably HardwareManagement's distribution
		// input), but never send variables absent from the safe document.
		goast.Inspect(function.Body, func(node goast.Node) bool {
			assignment, ok := node.(*goast.AssignStmt)
			if !ok || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
				return true
			}
			identifier, ok := assignment.Lhs[0].(*goast.Ident)
			if !ok || identifier.Name != "vars" {
				return true
			}
			values, ok := assignment.Rhs[0].(*goast.CompositeLit)
			if !ok {
				return true
			}
			kept := make([]goast.Expr, 0, len(values.Elts))
			for _, element := range values.Elts {
				pair, ok := element.(*goast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := pair.Key.(*goast.BasicLit)
				if !ok {
					continue
				}
				name, _ := strconv.Unquote(key.Value)
				if variables[function.Name.Name][name] {
					kept = append(kept, element)
				}
			}
			values.Elts = kept
			return false
		})
	}
}

func stringConstants(file *goast.File) map[string]*goast.BasicLit {
	documents := make(map[string]*goast.BasicLit)
	goast.Inspect(file, func(node goast.Node) bool {
		spec, ok := node.(*goast.ValueSpec)
		if !ok || len(spec.Names) != 1 || len(spec.Values) != 1 {
			return true
		}
		if literal, ok := spec.Values[0].(*goast.BasicLit); ok && literal.Kind == token.STRING {
			documents[spec.Names[0].Name] = literal
		}
		return true
	})
	return documents
}
