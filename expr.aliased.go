package xdb

import "github.com/vn-go/xdb/sqlparser"

// "github.com/vn-go/xdb/sqlparser"

func (compiler *exprReceiver) AliasedExpr(context *exprCompileContext, expr *sqlparser.AliasedExpr) (string, error) {
	return compiler.compile(context, expr.Expr)

}
