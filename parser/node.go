package parser

import (
	"log"

	"github.com/noisersup/befunge93-llvm/ops"
	"github.com/noisersup/befunge93-llvm/types"
	"tinygo.org/x/go-llvm"
)

type opNode struct {
	op         ops.Op
	Neighbours [4]*opNode // 0=right, 1=down, 2=left, 3=up

	// ContainingBlock is the LLVM basic block that is an entry point to this instruction.
	// It is used to decide where to jump next based on the string mode and direction.
	ContainingBlock llvm.BasicBlock
	// OpBlock is the LLVM basic block that contains the actual operation codegen.
	OpBlock llvm.BasicBlock
	// StrBlock is the LLVM basic block that processes string mode for this instruction.
	StrBlock llvm.BasicBlock
}

func (n *opNode) SetNeighbours(right, down, left, up *opNode) {
	n.Neighbours[0] = right
	n.Neighbours[1] = down
	n.Neighbours[2] = left
	n.Neighbours[3] = up
}

func (n *opNode) Block() llvm.BasicBlock {
	return n.OpBlock
}

func (n *opNode) codegen(ctx *ops.CodegenContext) error {
	ctx.Builder.SetInsertPointAtEnd(n.OpBlock)

	if _, ok := n.op.(*ops.StringModeOp); ok {
		// special case: ignore string mode block
		err := n.op.Codegen(ctx)
		if err != nil {
			return err
		}

		generateSwitch(ctx, n.Neighbours)
		return nil
	}

	ctx.Builder.SetInsertPointAtEnd(n.StrBlock)
	generateSwitch(ctx, n.Neighbours)
	ctx.Builder.SetInsertPointAtEnd(n.Block())

	err := n.op.Codegen(ctx)
	if err != nil {
		return err
	}

	if _, ok := n.op.(*ops.InvalidOp); !ok {
		generateSwitch(ctx, n.Neighbours)
	}

	return nil
}

// generateSwitch creates a switch statement to branch to the next instruction based on direction
func generateSwitch(ctx *ops.CodegenContext, neighbours [4]*opNode) {
	dirVal := ctx.Builder.CreateLoad(ctx.Ctx.Int8Type(), ctx.Mod.NamedGlobal("dir"), "direction")

	if neighbours[types.DirRight] == nil || neighbours[types.DirDown] == nil || neighbours[types.DirLeft] == nil || neighbours[types.DirUp] == nil {
		log.Fatalf("Cannot generate switch: one or more neighbors are nil")
	}

	if neighbours[types.DirRight].ContainingBlock.IsNil() || neighbours[types.DirDown].ContainingBlock.IsNil() || neighbours[types.DirLeft].ContainingBlock.IsNil() || neighbours[types.DirUp].ContainingBlock.IsNil() {
		log.Fatalf("Cannot generate switch: one or more neighbor ParentBlocks are nil")
	}

	switchStmt := ctx.Builder.CreateSwitch(dirVal, neighbours[types.DirRight].ContainingBlock, 4)
	switchStmt.AddCase(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(types.DirRight), false), neighbours[types.DirRight].ContainingBlock)
	switchStmt.AddCase(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(types.DirDown), false), neighbours[types.DirDown].ContainingBlock)
	switchStmt.AddCase(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(types.DirLeft), false), neighbours[types.DirLeft].ContainingBlock)
	switchStmt.AddCase(llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(types.DirUp), false), neighbours[types.DirUp].ContainingBlock)
}
