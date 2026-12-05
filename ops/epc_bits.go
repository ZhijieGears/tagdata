package ops

type bitWriter struct {
	buf []byte
	n   int
}

func (w *bitWriter) bit(one bool) {
	if w.n%8 == 0 {
		w.buf = append(w.buf, 0)
	}
	if one {
		w.buf[w.n/8] |= 0x80 >> uint(w.n%8)
	}
	w.n++
}

func (w *bitWriter) write(v uint64, bits int) {
	for i := bits - 1; i >= 0; i-- {
		w.bit(v>>uint(i)&1 == 1)
	}
}

func (w *bitWriter) writeInt(v, bits int) {
	for i := bits - 1; i >= 0; i-- {
		w.bit(v>>uint(i)&1 == 1)
	}
}

// words gives the bits followed by zero bits to a whole number of 16-bit words, as the EPC memory bank holds them
// (TDS 2.3 15.1.1, bits 20h onward).
func (w *bitWriter) words() []byte {
	b := w.buf
	for len(b)%2 != 0 {
		b = append(b, 0)
	}
	return b
}

type bitReader struct {
	buf []byte
	n   int
	pos int
}

func (r *bitReader) left() int { return r.n - r.pos }

func (r *bitReader) read(bits int) uint64 {
	var v uint64
	for bits > 0 {
		avail := 8 - r.pos%8
		take := min(avail, bits)
		v = v<<take | uint64(r.buf[r.pos/8]>>(avail-take))&(1<<take-1)
		r.pos += take
		bits -= take
	}
	return v
}

func (r *bitReader) readByte(bits int) byte {
	var v byte
	for i := 0; i < bits; i++ {
		v = v<<1 | r.buf[r.pos/8]>>uint(7-r.pos%8)&1
		r.pos++
	}
	return v
}

func (r *bitReader) readInt(bits int) int {
	v := 0
	for i := 0; i < bits; i++ {
		v = v<<1 | int(r.buf[r.pos/8]>>uint(7-r.pos%8)&1)
		r.pos++
	}
	return v
}

func upperHex(b []byte) string {
	out := make([]byte, 2*len(b))
	for i, c := range b {
		out[2*i] = upperHexDigits[c>>4]
		out[2*i+1] = upperHexDigits[c&15]
	}
	return string(out)
}

const upperHexDigits = "0123456789ABCDEF"
