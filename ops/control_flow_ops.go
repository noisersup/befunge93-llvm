package ops

import (
	"github.com/noisersup/befunge93-llvm/types"
	"tinygo.org/x/go-llvm"
)

// CondOp conditionally changes the direction based on the top stack value
type CondOp struct {
	thenDir, elseDir types.Direction
}

// CodegenContext contains the LLVM context needed for code generation
type CodegenContext struct {
	Builder llvm.Builder
	Mod     llvm.Module
	Ctx     llvm.Context
	Stack   *types.Stack
}

func (h *CondOp) Codegen(ctx *CodegenContext) error {
	dirPtr := ctx.Mod.NamedGlobal("dir")

	// pop a value; set direction to right if value=0, set to left otherwise
	val := ctx.Stack.Pop()
	cond := ctx.Builder.CreateICmp(llvm.IntEQ, val, llvm.ConstInt(ctx.Ctx.Int32Type(), 0, false), "if_cond")

	thenBB := ctx.Ctx.AddBasicBlock(ctx.Mod.NamedFunction("main"), "if_then")
	elseBB := ctx.Ctx.AddBasicBlock(ctx.Mod.NamedFunction("main"), "if_else")
	mergeBB := ctx.Ctx.AddBasicBlock(ctx.Mod.NamedFunction("main"), "if_merge")

	ctx.Builder.CreateCondBr(cond, thenBB, elseBB)

	ctx.Builder.SetInsertPointAtEnd(thenBB)
	ctx.Builder.CreateStore(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(h.thenDir), false), dirPtr)
	ctx.Builder.CreateBr(mergeBB)

	ctx.Builder.SetInsertPointAtEnd(elseBB)
	ctx.Builder.CreateStore(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(h.elseDir), false), dirPtr)
	ctx.Builder.CreateBr(mergeBB)

	// merge
	ctx.Builder.SetInsertPointAtEnd(mergeBB)
	return nil
}

// BridgeOp skips the next cell in the current direction
type BridgeOp struct{}

func (b *BridgeOp) Codegen(_ *CodegenContext) error {
	// bridge is a no-op; the control flow is handled by the parser
	return nil
}

// EndOp represents the end of the program
type EndOp struct{}

func (e *EndOp) Codegen(ctx *CodegenContext) error {
	ctx.Builder.CreateRet(llvm.ConstInt(ctx.Ctx.Int32Type(), 0, false))
	return nil
}

// DirectionOp changes the current direction of execution
type DirectionOp struct {
	dir types.Direction
}

func (d *DirectionOp) Codegen(ctx *CodegenContext) error {
	dirPtr := ctx.Mod.NamedGlobal("dir")
	ctx.Builder.CreateStore(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(d.dir), false), dirPtr)
	return nil
}
