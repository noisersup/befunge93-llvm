package ops

import (
	"fmt"

	"github.com/noisersup/befunge93-llvm/types"
	"tinygo.org/x/go-llvm"
)

// Op represents a single operation (opcode) in the Befunge-93 grid
type Op interface {
	// Codegen generates LLVM IR for this node and returns the resulting value
	Codegen(ctx *CodegenContext) error
}

// InvalidOp represents an invalid operation
type InvalidOp struct{}

func (i *InvalidOp) Codegen(ctx *CodegenContext) error {
	invalidOpFn := ctx.Mod.NamedFunction("invalidOp")
	if !invalidOpFn.IsNil() {
		ctx.Builder.CreateCall(invalidOpFn.GlobalValueType(), invalidOpFn, []llvm.Value{}, "")
		ctx.Builder.CreateRet(llvm.ConstInt(ctx.Ctx.Int32Type(), 1, false))
		return nil
	}

	invalidOpFn = llvm.AddFunction(ctx.Mod, "invalidOp", llvm.FunctionType(ctx.Ctx.VoidType(), []llvm.Type{}, false))
	ctx.Builder.CreateCall(invalidOpFn.GlobalValueType(), invalidOpFn, []llvm.Value{}, "")
	ctx.Builder.CreateRet(llvm.ConstInt(ctx.Ctx.Int32Type(), 1, false))

	entry := llvm.AddBasicBlock(invalidOpFn, "entry")
	ctx.Builder.SetInsertPointAtEnd(entry)

	fmtStr := "Invalid op encountered. Exiting.\n"
	printfFn := ctx.Mod.NamedFunction("printf")
	formatStr := ctx.Mod.NamedGlobal(string(FMT_CHAR))

	for _, c := range fmtStr {
		ctx.Builder.CreateCall(printfFn.GlobalValueType(), printfFn, []llvm.Value{formatStr, llvm.ConstInt(ctx.Ctx.Int8Type(), uint64(c), false)}, "print_char")
	}

	ctx.Builder.CreateRetVoid()

	return nil
}

// NoOp represents a no-operation instruction
type NoOp struct{}

func (n *NoOp) Codegen(ctx *CodegenContext) error { return nil }

type opFactory func(llvm.BasicBlock) Op

// OpRegistry maps Befunge-93 characters to their corresponding Op implementations
var OpRegistry = make(map[byte]opFactory)

// GetOpName returns a human-readable name for the given Befunge-93 operation character
func GetOpName(op byte) string {
	if op >= '0' && op <= '9' {
		return fmt.Sprintf("Push_%c", op)
	}

	if op >= 'A' && op <= 'Z' || op >= 'a' && op <= 'z' {
		return fmt.Sprintf("Push_%c", op)
	}

	switch op {
	case ' ':
		return "NoOp"
	case '@':
		return "End"
	case '>':
		return "DirRight"
	case 'v':
		return "DirDown"
	case '<':
		return "DirLeft"
	case '^':
		return "DirUp"
	case '.':
		return "PopPrintInt"
	case ',':
		return "PopPrintChar"
	case ':':
		return "Duplicate"
	case '_':
		return "CondHorz"
	case '+':
		return "Add"
	case '-':
		return "Sub"
	case '$':
		return "Discard"
	case '#':
		return "Bridge"
	case '&':
		return "InputInt"
	case '"':
		return "StringMode"
	default:
		return "Invalid"
	}
}

func registerOp(b byte, factory opFactory) {
	OpRegistry[b] = factory
}

func init() {
	registerOp(' ', func(block llvm.BasicBlock) Op { return &NoOp{} })
	registerOp('@', func(block llvm.BasicBlock) Op { return &EndOp{} })
	registerOp('>', func(block llvm.BasicBlock) Op { return &DirectionOp{dir: types.DirRight} })
	registerOp('v', func(block llvm.BasicBlock) Op { return &DirectionOp{dir: types.DirDown} })
	registerOp('<', func(block llvm.BasicBlock) Op { return &DirectionOp{dir: types.DirLeft} })
	registerOp('^', func(block llvm.BasicBlock) Op { return &DirectionOp{dir: types.DirUp} })
	registerOp('.', func(block llvm.BasicBlock) Op { return &PopPrintOp{fmt: FMT_INT} })
	registerOp(',', func(block llvm.BasicBlock) Op { return &PopPrintOp{fmt: FMT_CHAR} })
	registerOp(':', func(block llvm.BasicBlock) Op { return &DuplicateOp{} })
	registerOp('_', func(block llvm.BasicBlock) Op {
		return &CondOp{thenDir: types.DirRight, elseDir: types.DirLeft}
	})
	registerOp('+', func(block llvm.BasicBlock) Op { return &ArithmeticOp{op: "+"} })
	registerOp('-', func(block llvm.BasicBlock) Op { return &ArithmeticOp{op: "-"} })
	registerOp('$', func(block llvm.BasicBlock) Op { return &DiscardOp{} })
	registerOp('#', func(block llvm.BasicBlock) Op { return &BridgeOp{} })
	registerOp('&', func(block llvm.BasicBlock) Op { return &InputIntOp{} })
	registerOp('"', func(block llvm.BasicBlock) Op { return &StringModeOp{} })
}

var (
	_ Op = (*InvalidOp)(nil)
	_ Op = (*NoOp)(nil)
	_ Op = (*EndOp)(nil)
	_ Op = (*DirectionOp)(nil)
	_ Op = (*PopPrintOp)(nil)
	_ Op = (*DuplicateOp)(nil)
	_ Op = (*CondOp)(nil)
	_ Op = (*ArithmeticOp)(nil)
	_ Op = (*DiscardOp)(nil)
	_ Op = (*BridgeOp)(nil)
	_ Op = (*InputIntOp)(nil)
	_ Op = (*StringModeOp)(nil)
)
