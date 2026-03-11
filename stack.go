package avltree

const stackCap = 128

const (
	stackModeStatic = iota
	stackModeDynamic
)

type stack[T any] struct {
	mode int
	len int
	items [stackCap]T
	dItems []T
}

func (s *stack[T]) push(item T) {
	switch s.mode {
	case stackModeStatic:
		if s.len == stackCap {
			s.mode = stackModeDynamic
			s.dItems = s.dItems[:0]
			s.dItems = append(s.dItems, s.items[:]...)
			s.push(item)
			break
		}
		s.items[s.len] = item
		s.len++
	case stackModeDynamic:
		s.dItems = append(s.dItems, item)
	default: 
		panic("unreachable")
	}
}

func (s *stack[T]) pop() (T, bool) {
	var i T
	switch s.mode {
	case stackModeStatic:
		if s.len == 0 {
			return i, false
		}
		i = s.items[s.len-1]
		s.len--
		return i, true
	case stackModeDynamic:
		iLen := len(s.dItems)
		if iLen == 0 {
			return i, false
		}
		i = s.dItems[iLen-1]
		s.dItems = s.dItems[:iLen-1]
		return i, true
	default: 
		panic("unreachable")
	}
}

func (s *stack[T]) reset() {
	s.len = 0
	s.dItems = s.dItems[:0]
}
