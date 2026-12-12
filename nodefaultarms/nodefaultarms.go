// Package nodefaultarms reports a default arm in a switch over one of the
// module's closed families.
//
// A closed family is an enum, a defined type with a basic underlying type
// whose package declares constants of it, or a sealed interface, one with an
// unexported method, so that only its own package can implement it. A
// switch on an enum, or a type switch on a sealed interface, names every
// case, so that adding a value or a variant makes exhaustive or
// gochecksumtype report each switch that must handle it. A default arm would
// take the new case silently, even where those linters, with
// default-signifies-exhaustive off, report the cases it hides today.
//
// A family is the module's own when its package's path is the module path,
// or starts with it and a slash. A package in no module with a path, as
// analysistest gives every package, has none to compare with, so there a
// family is the module's own when its package path has the same first
// element as the analyzed package's. Another module's families, the
// standard library's among them, are open to the code that switches on
// them, so a default arm there passes.
package nodefaultarms

import (
	"flag"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// NewAnalyzer returns the analyzer.
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "nodefaultarms",
		Doc:              "reports a default arm in a switch on one of the module's enums or a type switch on one of its sealed interfaces",
		Requires:         nil,
		URL:              "",
		Flags:            *flag.NewFlagSet("nodefaultarms", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				ast.Inspect(file, func(node ast.Node) bool {
					checkSwitch(pass, node)
					return true
				})
			}
			return nil, nil
		},
	}
}

// checkSwitch reports the default arm of node when it is a switch on one of
// the module's closed families.
func checkSwitch(pass *analysis.Pass, node ast.Node) {
	switch stmt := node.(type) {
	case *ast.SwitchStmt:
		if stmt.Tag == nil {
			return
		}
		if named, ok := ownNamed(pass, pass.TypesInfo.TypeOf(stmt.Tag)); ok && isEnum(named) {
			reportDefault(pass, stmt.Body, named, "value")
		}
	case *ast.TypeSwitchStmt:
		if named, ok := ownNamed(pass, pass.TypesInfo.TypeOf(typeSwitchSubject(stmt))); ok && isSealed(named) {
			reportDefault(pass, stmt.Body, named, "variant")
		}
	}
}

func reportDefault(pass *analysis.Pass, body *ast.BlockStmt, named *types.Named, what string) {
	for _, stmt := range body.List {
		if clause, ok := stmt.(*ast.CaseClause); ok && clause.List == nil {
			pass.Reportf(clause.Pos(), "the switch on %s has a default arm; name each %s instead, listing those that share a branch in one case",
				named.Obj().Name(), what)
		}
	}
}

// typeSwitchSubject returns x in `switch x.(type)` or `switch v := x.(type)`.
func typeSwitchSubject(stmt *ast.TypeSwitchStmt) ast.Expr {
	var expr ast.Expr
	switch assign := stmt.Assign.(type) {
	case *ast.AssignStmt:
		expr = assign.Rhs[0]
	case *ast.ExprStmt:
		expr = assign.X
	}
	if assertion, ok := expr.(*ast.TypeAssertExpr); ok {
		return assertion.X
	}
	return nil
}

// ownNamed returns t as a defined type the module declares, and false for
// any other type.
func ownNamed(pass *analysis.Pass, t types.Type) (*types.Named, bool) {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || !inModule(pass, named.Obj().Pkg().Path()) {
		return nil, false
	}
	return named, true
}

// inModule reports whether the package at path is in the analyzed package's
// module, or, when that has no path, shares its import path's first element.
func inModule(pass *analysis.Pass, path string) bool {
	if module := pass.Module; module != nil && module.Path != "" {
		return path == module.Path || strings.HasPrefix(path, module.Path+"/")
	}
	return firstElement(path) == firstElement(pass.Pkg.Path())
}

func firstElement(path string) string {
	first, _, _ := strings.Cut(path, "/")
	return first
}

// isEnum reports whether named has a basic underlying type and its package
// declares a constant of it.
func isEnum(named *types.Named) bool {
	if _, basic := named.Underlying().(*types.Basic); !basic {
		return false
	}
	scope := named.Obj().Pkg().Scope()
	for _, name := range scope.Names() {
		if constant, ok := scope.Lookup(name).(*types.Const); ok && types.Identical(constant.Type(), named) {
			return true
		}
	}
	return false
}

// isSealed reports whether named is an interface with an unexported method.
func isSealed(named *types.Named) bool {
	iface, ok := named.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for method := range iface.Methods() {
		if !method.Exported() {
			return true
		}
	}
	return false
}
