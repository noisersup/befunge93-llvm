package types

import "tinygo.org/x/go-llvm"

const (
	StackSize = 500
)

type Stack struct {
	builder llvm.Builder
	ctx     llvm.Context

	stack llvm.Value
	sp    llvm.Value
}

func NewStack(ctx llvm.Context, b llvm.Builder) *Stack {
	stack := b.CreateAlloca(llvm.ArrayType(ctx.Int32Type(), StackSize), "stack")
	sp := b.CreateAlloca(ctx.Int32Type(), "sp")
	b.CreateStore(llvm.ConstInt(ctx.Int32Type(), 0, false), sp)

	return &Stack{
		ctx:     ctx,
		builder: b,
		stack:   stack,
		sp:      sp,
	}
}

func (s *Stack) incPtr() {
	sp := s.builder.CreateLoad(s.ctx.Int32Type(), s.sp, "sp")
	new := s.builder.CreateAdd(sp, llvm.ConstInt(s.ctx.Int32Type(), 1, false), "incPtr")
	s.builder.CreateStore(new, s.sp)
}

func (s *Stack) decPtr() {
	sp := s.builder.CreateLoad(s.ctx.Int32Type(), s.sp, "sp")
	new := s.builder.CreateSub(sp, llvm.ConstInt(s.ctx.Int32Type(), 1, false), "decPtr")
	s.builder.CreateStore(new, s.sp)
}

func (s *Stack) Pop() llvm.Value {
	val := s.Peek()
	s.decPtr()
	return val
}

func (s *Stack) Push(val llvm.Value) {
	s.incPtr()
	sp := s.builder.CreateLoad(s.ctx.Int32Type(), s.sp, "sp")
	zero := llvm.ConstInt(s.ctx.Int32Type(), 0, false)

	s.builder.CreateStore(val, s.builder.CreateGEP(s.stack.AllocatedType(), s.stack, []llvm.Value{zero, sp}, "stack_ptr_push"))
}

func (s *Stack) Peek() llvm.Value {
	sp := s.builder.CreateLoad(s.ctx.Int32Type(), s.sp, "sp")
	stackPtr := s.builder.CreateGEP(s.stack.AllocatedType(), s.stack, []llvm.Value{llvm.ConstInt(s.ctx.Int32Type(), 0, false), sp}, "stack_ptr_peek")

	return s.builder.CreateLoad(s.ctx.Int32Type(), stackPtr, "peek")
}
