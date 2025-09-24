package ops

import (
	"tinygo.org/x/go-llvm"
)

// PushOp pushes a constant integer value onto the stack
type PushOp struct {
	Value int32
}

func (p *PushOp) Codegen(ctx *CodegenContext) error {
	ctx.Stack.Push(llvm.ConstInt(ctx.Ctx.Int32Type(), uint64(p.Value), false))
	return nil
}

// StringModeOp toggles the string mode flag in the program state
type StringModeOp struct{}

func (s *StringModeOp) Codegen(ctx *CodegenContext) error {
	stringModePtr := ctx.Mod.NamedGlobal("stringMode")

	current := ctx.Builder.CreateLoad(ctx.Ctx.Int1Type(), stringModePtr, "current_mode")
	ctx.Builder.CreateStore(ctx.Builder.CreateNot(current, "new_mode"), stringModePtr)
	return nil
}
