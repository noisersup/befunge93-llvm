package ops

import (
	"tinygo.org/x/go-llvm"
)

type formatting string

const (
	FMT_INT  formatting = "fmt_int"  // fmt_int = "%d"
	FMT_CHAR formatting = "fmt_char" // fmt_char = "%c"
)

// PopPrintOp pops a value from the stack and prints it using the specified format
type PopPrintOp struct {
	fmt formatting
}

func (p *PopPrintOp) Codegen(ctx *CodegenContext) error {
	printfFn := ctx.Mod.NamedFunction("printf")
	val := ctx.Stack.Pop()

	formatStr := ctx.Mod.NamedGlobal(string(p.fmt))
	ctx.Builder.CreateCall(printfFn.GlobalValueType(), printfFn, []llvm.Value{formatStr, val}, "print")
	return nil
}

// InputIntOp reads an integer from input and pushes it onto the stack
type InputIntOp struct{}

func (i *InputIntOp) Codegen(ctx *CodegenContext) error {
	scanfFn := ctx.Mod.NamedFunction("scanf")
	formatStr := ctx.Mod.NamedGlobal(string(FMT_INT))

	inputPtr := ctx.Builder.CreateAlloca(ctx.Ctx.Int32Type(), "input")
	ctx.Builder.CreateCall(scanfFn.GlobalValueType(), scanfFn, []llvm.Value{formatStr, inputPtr}, "input_int")
	val := ctx.Builder.CreateLoad(ctx.Ctx.Int32Type(), inputPtr, "loaded_input")

	ctx.Stack.Push(val)
	return nil
}
