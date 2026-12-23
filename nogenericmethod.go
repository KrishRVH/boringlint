package boringlint

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NoGenericMethod rejects generic method declarations and uses.
var NoGenericMethod = &analysis.Analyzer{
	Name: "nogenericmethod",
	Doc: `reject generic methods

nogenericmethod reports methods that declare their own type parameters and every
use of one, including methods from dependencies. Use a package-level generic
function instead.`,
	URL:      "https://github.com/KrishRVH/boringlint#nogenericmethod",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      runNoGenericMethod,
}

func runNoGenericMethod(pass *analysis.Pass) (any, error) {
	nodes := []ast.Node{(*ast.FuncDecl)(nil), (*ast.SelectorExpr)(nil)}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(nodes, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if n.Recv != nil && n.Type.TypeParams != nil {
				pass.Reportf(n.Name.Pos(), "generic method %s declares method-local type parameters, which are forbidden by boringlint; use a package-level generic function", n.Name.Name)
			}
		case *ast.SelectorExpr:
			selection := pass.TypesInfo.Selections[n]
			if selection == nil {
				return
			}
			if method, ok := selection.Obj().(*types.Func); ok && method.Signature().TypeParams().Len() > 0 {
				pass.Reportf(n.Sel.Pos(), "use of generic method %s is forbidden by boringlint; use a package-level generic function", n.Sel.Name)
			}
		}
	})
	return nil, nil //nolint:nilnil // The analyzer has no result.
}
