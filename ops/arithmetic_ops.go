package ops

import "tinygo.org/x/go-llvm"

// ArithmeticOp performs arithmetic operations
type ArithmeticOp struct {
	op string // "+" or "-"
}

func (ai *ArithmeticOp) Codegen(ctx *CodegenContext) error {
	b := ctx.Stack.Pop()
	a := ctx.Stack.Pop()

	var op llvm.Value
	switch ai.op {
	case "+":
		op = ctx.Builder.CreateAdd(a, b, "addtmp")
	case "-":
		op = ctx.Builder.CreateSub(a, b, "subtmp")
	default:
		panic("unknown arithmetic operation: " + ai.op)
	}
	ctx.Stack.Push(op)
	return nil
}
