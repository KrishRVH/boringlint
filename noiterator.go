package boringlint

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NoIterator rejects range-over-function, imports of iter, and iterator-shaped
// types in type, function, and method declarations.
var NoIterator = &analysis.Analyzer{
	Name: "noiterator",
	Doc: `reject range-over-function and iterator-shaped types in declarations

noiterator reports imports of iter, range over a function value, and
iterator-shaped types in type, function, and method declarations. A type
declaration also may not name a constraint that contains an iterator-shaped
term. Accept a dependency's iterator without naming its type, materialize it at
the call boundary, and iterate concrete data.`,
	URL:      "https://github.com/KrishRVH/boringlint#noiterator",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runNoIterator,
}

func runNoIterator(pass *analysis.Pass) (any, error) {
	nodes := []ast.Node{
		(*ast.ImportSpec)(nil),
		(*ast.TypeSpec)(nil),
		(*ast.FuncDecl)(nil),
		(*ast.RangeStmt)(nil),
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(nodes, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.ImportSpec:
			if pass.TypesInfo.PkgNameOf(n).Imported().Path() == "iter" {
				pass.Reportf(n.Path.Pos(), "import of iter is forbidden by boringlint; accept dependency iterators without naming their type and materialize them at the boundary")
			}
		case *ast.TypeSpec:
			d := declaration{pass: pass, isType: true}
			if n.TypeParams != nil {
				d.check(n.TypeParams)
			}
			d.check(n.Type)
		case *ast.FuncDecl:
			d := declaration{pass: pass}
			d.checkType(n.Name.Pos(), pass.TypesInfo.TypeOf(n.Name))
			d.check(n.Type)
		case *ast.RangeStmt:
			// Go ranges over no function but an iterator.
			if typ := pass.TypesInfo.TypeOf(n.X); isIterator(typ) {
				pass.Reportf(n.Range, "range over a function value (%s) is forbidden by boringlint; iterate concrete data or materialize at the dependency boundary", typeString(pass, typ))
			}
		}
	})
	return nil, nil //nolint:nilnil // The analyzer has no result.
}

// A declaration reports the iterator-shaped types that a type or function
// declaration refers to, each reference once.
type declaration struct {
	pass    *analysis.Pass
	isType  bool
	reports int
}

// check visits every type reference under root.
func (d *declaration) check(root ast.Node) {
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Field:
			d.checkField(n)
			return false
		case *ast.ArrayType:
			// The length is a value, not part of the declared type.
			d.check(n.Elt)
			return false
		case *ast.IndexExpr:
			// An instantiation stands for the generic type it names.
			d.checkExpr(n)
			d.check(n.Index)
			return false
		case *ast.IndexListExpr:
			d.checkExpr(n)
			for _, arg := range n.Indices {
				d.check(arg)
			}
			return false
		case *ast.SelectorExpr:
			d.checkExpr(n)
			return false
		case *ast.ParenExpr:
			return true
		case ast.Expr:
			d.checkExpr(n)
		}
		return true
	})
}

// checkField checks a field's type. A type parameter whose constraint shows no
// iterator of its own is reported at its name.
func (d *declaration) checkField(field *ast.Field) {
	before := d.reports
	d.check(field.Type)
	if d.reports > before {
		return
	}
	for _, name := range field.Names {
		if param, ok := d.pass.TypesInfo.Defs[name].(*types.TypeName); ok {
			d.checkType(name.Pos(), param.Type())
		}
	}
}

func (d *declaration) checkExpr(expr ast.Expr) {
	typ := d.pass.TypesInfo.TypeOf(expr)
	switch typ.(type) {
	case nil, *types.TypeParam:
		// A type parameter is reported where it is declared, not where it is used.
		return
	case *types.Alias, *types.Named:
		if d.isType && !isIterator(typ) && slices.ContainsFunc(typeTerms(typ), func(term *types.Term) bool {
			return isIterator(term.Type())
		}) {
			d.reports++
			d.pass.Reportf(expr.Pos(), "constraint %s contains an iterator-shaped term, which is forbidden by boringlint; materialize dependency iterators at the call boundary", typeString(d.pass, typ))
			return
		}
	}
	d.checkType(expr.Pos(), typ)
}

func (d *declaration) checkType(pos token.Pos, typ types.Type) {
	if isIterator(typ) {
		d.reports++
		d.pass.Reportf(pos, "iterator-shaped type %s is forbidden by boringlint; materialize dependency iterators at the call boundary", typeString(d.pass, typ))
	}
}

func typeString(pass *analysis.Pass, typ types.Type) string {
	return types.TypeString(typ, types.RelativeTo(pass.Pkg))
}

// isIterator reports whether typ is a function that takes only a yield function
// and returns nothing.
func isIterator(typ types.Type) bool {
	return isFunc(typ, func(sig *types.Signature) bool {
		return sig.Params().Len() == 1 && sig.Results().Len() == 0 && isYield(sig.Params().At(0).Type())
	})
}

func isYield(typ types.Type) bool {
	return isFunc(typ, func(sig *types.Signature) bool {
		return !sig.Variadic() && sig.Params().Len() <= 2 && sig.Results().Len() == 1 && isBool(sig.Results().At(0).Type())
	})
}

func isBool(typ types.Type) bool {
	return allTerms(typ, func(term *types.Term) bool {
		return !term.Tilde() && types.Identical(term.Type(), types.Typ[types.Bool])
	})
}

func isFunc(typ types.Type, accept func(*types.Signature) bool) bool {
	return allTerms(typ, func(term *types.Term) bool {
		sig, ok := term.Type().Underlying().(*types.Signature)
		return ok && accept(sig)
	})
}

// allTerms reports whether accept holds for typ or, for a type parameter, for
// every term of its type set. It is false for a type set that is empty or not
// limited to particular types.
func allTerms(typ types.Type, accept func(*types.Term) bool) bool {
	param, ok := types.Unalias(typ).(*types.TypeParam)
	if !ok {
		return accept(types.NewTerm(false, typ))
	}
	constraint := param.Underlying().(*types.Interface)
	methods := slices.Collect(constraint.Methods())
	embedded := []types.Type{types.Universe.Lookup("comparable").Type()}
	if types.Implements(types.NewInterfaceType(methods, embedded).Complete(), constraint) {
		// The constraint asks for nothing but methods and comparability.
		return false
	}

	found := false
	for _, term := range typeTerms(constraint) {
		typ := term.Type()
		if term.Tilde() {
			// ~T stands for the types that also declare the constraint's methods.
			union := types.NewUnion([]*types.Term{term})
			typ = types.NewInterfaceType(methods, []types.Type{union}).Complete()
		}
		// Another element of the constraint may exclude the term.
		if !types.Implements(typ, constraint) {
			continue
		}
		if !accept(term) {
			return false
		}
		found = true
	}
	return found
}

// typeTerms returns every type term written in constraint or in a constraint it
// embeds.
func typeTerms(constraint types.Type) []*types.Term {
	var terms []*types.Term
	switch u := constraint.Underlying().(type) {
	case *types.Interface:
		for i := range u.NumEmbeddeds() {
			terms = append(terms, typeTerms(u.EmbeddedType(i))...)
		}
	case *types.Union:
		for i := range u.Len() {
			if term := u.Term(i); types.IsInterface(term.Type()) {
				terms = append(terms, typeTerms(term.Type())...)
			} else {
				terms = append(terms, term)
			}
		}
	default:
		terms = append(terms, types.NewTerm(false, constraint))
	}
	return terms
}
