package stack

import "errors"

// ErrUnknownOp pour une instruction qui existe pas
var ErrUnknownOp = errors.New("instruction inconnue")

// Ops liste les 11 instructions
var Ops = []string{"sa", "sb", "ss", "pa", "pb", "ra", "rb", "rr", "rra", "rrb", "rrr"}

// Apply joue une instruction
func (s *Stacks) Apply(op string) error {
	switch op {
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "pa":
		s.B, s.A = push(s.B, s.A)
	case "pb":
		s.A, s.B = push(s.A, s.B)
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return ErrUnknownOp
	}
	return nil
}

// swap echange les deux premiers
func swap(p []int) {
	if len(p) < 2 {
		return
	}
	p[0], p[1] = p[1], p[0]
}

// push passe le haut de from sur to
func push(from, to []int) ([]int, []int) {
	if len(from) == 0 {
		return from, to
	}
	to = append([]int{from[0]}, to...)
	return from[1:], to
}

// rotate envoie le premier en bas
func rotate(p []int) {
	if len(p) < 2 {
		return
	}
	first := p[0]
	copy(p, p[1:])
	p[len(p)-1] = first
}

// reverseRotate remonte le dernier en haut
func reverseRotate(p []int) {
	if len(p) < 2 {
		return
	}
	last := p[len(p)-1]
	copy(p[1:], p[:len(p)-1])
	p[0] = last
}
