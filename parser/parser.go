package parser

import (
	"bufio"
	"fmt"
	"io"

	"github.com/noisersup/befunge93-llvm/ops"
	"github.com/noisersup/befunge93-llvm/types"
	"tinygo.org/x/go-llvm"
)

type Parser struct {
	ctx     llvm.Context
	mod     llvm.Module
	builder llvm.Builder
	main    llvm.Value
	closed  bool

	program *grid
	stack   *types.Stack
}

// NewParser creates a new Befunge-93 parser with an initialized LLVM context
func NewParser(name string, target string) *Parser {
	ctx := llvm.NewContext()
	mod := ctx.NewModule(name)
	builder := ctx.NewBuilder()

	if target == "" {
		target = llvm.DefaultTargetTriple()
	}
	mod.SetTarget(target)

	llvm.AddFunction(mod, "printf", llvm.FunctionType(ctx.Int32Type(), []llvm.Type{llvm.PointerType(ctx.Int8Type(), 0)}, true))
	llvm.AddFunction(mod, "scanf", llvm.FunctionType(ctx.Int32Type(), []llvm.Type{llvm.PointerType(ctx.Int8Type(), 0), llvm.PointerType(ctx.Int32Type(), 0)}, true))

	main := llvm.AddFunction(mod, "main", llvm.FunctionType(ctx.Int32Type(), []llvm.Type{}, false))
	builder.SetInsertPointAtEnd(llvm.AddBasicBlock(main, "entry"))

	pcDir := llvm.AddGlobal(mod, ctx.Int8Type(), "dir")
	pcDir.SetInitializer(llvm.ConstInt(ctx.Int8Type(), uint64(types.DirRight), false))

	stringMode := llvm.AddGlobal(mod, ctx.Int1Type(), "stringMode")
	stringMode.SetInitializer(llvm.ConstInt(ctx.Int1Type(), 0, false))

	builder.CreateGlobalStringPtr("%d", string(ops.FMT_INT))
	builder.CreateGlobalStringPtr("%c", string(ops.FMT_CHAR))

	p := &Parser{
		ctx:     ctx,
		mod:     mod,
		builder: builder,
		main:    main,
		stack:   types.NewStack(ctx, builder),
	}
	p.program = newGrid(p)

	return p
}

func (p *Parser) LoadProgram(r *bufio.Reader) error {
	return p.program.LoadProgram(r)
}

// NewNode creates a new op node based on the given character
func (p *Parser) NewNode(b byte, name string) *opNode {
	name = fmt.Sprintf("%s_%s", name, ops.GetOpName(b))
	parentBlock := p.ctx.AddBasicBlock(p.main, name)
	instrBlock := p.ctx.AddBasicBlock(p.main, name+"_instr")

	p.builder.SetInsertPointAtEnd(instrBlock)

	var instr ops.Op
	if factory, ok := ops.OpRegistry[b]; ok {
		instr = factory(instrBlock)
	} else if b >= '0' && b <= '9' {
		instr = &ops.PushOp{
			Value: int32(b - '0'),
		}
	} else {
		instr = &ops.InvalidOp{}
	}

	// Special handling for string mode op, which doesn't have a string block
	if _, ok := instr.(*ops.StringModeOp); ok {
		p.builder.SetInsertPointAtEnd(parentBlock)
		p.builder.CreateBr(instrBlock)
		return &opNode{
			op:              instr,
			OpBlock:         instrBlock,
			ContainingBlock: parentBlock,
		}
	}

	strBlock := p.ctx.AddBasicBlock(p.main, name+"_string")

	p.builder.SetInsertPointAtEnd(strBlock)
	p.stack.Push(llvm.ConstInt(p.ctx.Int32Type(), uint64(b), false))

	p.builder.SetInsertPointAtEnd(parentBlock)
	strMode := p.builder.CreateLoad(p.ctx.Int1Type(), p.mod.NamedGlobal("stringMode"), "string_mode")
	p.builder.CreateCondBr(strMode, strBlock, instrBlock)

	return &opNode{
		op:              instr,
		OpBlock:         instrBlock,
		ContainingBlock: parentBlock,
		StrBlock:        strBlock,
	}
}

func (p *Parser) Close() {
	if p.closed {
		return
	}
	p.builder.Dispose()
	p.mod.Dispose()
	p.ctx.Dispose()
	p.closed = true
}

// Parse generates LLVM IR code for all ops in the loaded program
func (p *Parser) Parse(w io.Writer) error {
	p.builder.SetInsertPointAtEnd(p.main.EntryBasicBlock())
	p.builder.CreateBr(p.program.Get(0, 0).Block())

	for y := 0; y < GridHeight; y++ {
		for x := 0; x < GridWidth; x++ {
			err := p.program.Get(x, y).codegen(&ops.CodegenContext{
				Builder: p.builder,
				Mod:     p.mod,
				Ctx:     p.ctx,
				Stack:   p.stack,
			})
			if err != nil {
				return err
			}
		}
	}

	_, err := w.Write([]byte(p.mod.String()))
	return err
}
