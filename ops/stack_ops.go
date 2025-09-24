package ops

// DuplicateOp duplicates the top value on the stack
type DuplicateOp struct{}

func (d *DuplicateOp) Codegen(ctx *CodegenContext) error {
	val := ctx.Stack.Peek()
	ctx.Stack.Push(val)
	return nil
}

// DiscardOp removes the top value from the stack
type DiscardOp struct{}

func (d *DiscardOp) Codegen(ctx *CodegenContext) error {
	ctx.Stack.Pop()
	return nil
}
