package h3inspect

type cursor []byte

func (r *cursor) take(n uint64) ([]byte, bool) {
	if n > uint64(len(*r)) {
		return nil, false
	}
	b := (*r)[:n]
	*r = (*r)[n:]
	return b, true
}

func (r *cursor) varint() (uint64, bool) {
	if len(*r) == 0 {
		return 0, false
	}
	n := 1 << ((*r)[0] >> 6)
	b, ok := r.take(uint64(n))
	if !ok {
		return 0, false
	}
	v := uint64(b[0] & 63)
	for _, c := range b[1:] {
		v = v<<8 | uint64(c)
	}
	return v, true
}
