package parser

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/noisersup/befunge93-llvm/ops"
)

const (
	GridWidth  = 80
	GridHeight = 25
)

type grid struct {
	program [GridWidth][GridHeight]*opNode
	parser  *Parser
}

func newGrid(p *Parser) *grid {
	return &grid{
		program: [GridWidth][GridHeight]*opNode{},
		parser:  p,
	}
}

// LoadProgram reads a Befunge-93 program from the provided reader and populates the grid
func (g *grid) LoadProgram(r *bufio.Reader) error {
	x, y := 0, 0

	for {
		b, err := r.ReadByte()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}

		if b == '\n' || b == '\r' {
			x = 0
			y++
			continue
		}

		if x >= GridWidth || y >= GridHeight {
			return fmt.Errorf("program too large for grid (%dx%d)", GridWidth, GridHeight)
		}

		g.program[x][y] = g.parser.NewNode(b, fmt.Sprintf("cell_%d_%d", x, y))

		x++
	}

	g.fillBlanks()
	g.loadNeighbors()
	g.loadBridges()

	return nil
}

// Get returns the op node at the specified (x, y) coordinates in the grid
func (g *grid) Get(x, y int) *opNode {
	return g.program[x][y]
}

// fillBlanks fills empty cells in the grid with no-op ops to ensure completeness
func (g *grid) fillBlanks() {
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			if g.program[x][y] == nil {
				g.program[x][y] = g.parser.NewNode(' ', fmt.Sprintf("cell_%d_%d", x, y))
			}
		}
	}
}

// loadNeighbors sets the neighboring op nodes for each op in the grid
func (g *grid) loadNeighbors() {
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			var right, down, left, up *opNode

			right = g.program[(x+1)%GridWidth][y]
			down = g.program[x][(y+1)%GridHeight]
			left = g.program[(x-1+GridWidth)%GridWidth][y]
			up = g.program[x][(y-1+GridHeight)%GridHeight]

			if right == nil || down == nil || left == nil || up == nil {
				log.Fatalf("Missing neighbor for op at (%d, %d)", x, y)
			}

			if right.op == nil || down.op == nil || left.op == nil || up.op == nil {
				log.Fatalf("Nil op in neighbor for op at (%d, %d)", x, y)
			}

			g.program[x][y].SetNeighbours(right, down, left, up)
		}
	}
}

// loadBridges updates the neighbors for bridge ops to skip the next cell in each direction
func (g *grid) loadBridges() {
	for x := 0; x < GridWidth; x++ {
		for y := 0; y < GridHeight; y++ {
			_, ok := g.program[x][y].op.(*ops.BridgeOp)
			if !ok {
				continue
			}

			g.program[x][y].Neighbours[0] = g.program[(x+2)%GridWidth][y]
			g.program[x][y].Neighbours[1] = g.program[x][(y+2)%GridHeight]
			g.program[x][y].Neighbours[2] = g.program[(x-2+GridWidth)%GridWidth][y]
			g.program[x][y].Neighbours[3] = g.program[x][(y-2+GridHeight)%GridHeight]
		}
	}
}
