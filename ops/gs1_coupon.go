package ops

// North American coupon codes of AI (8110) and positive offer files of AI (8112), as the GS1 Barcode Syntax Engine
// 1.4.1 checks them (lint_couponcode.c, lint_couponposoffer.c, after the GS1 US "North American Coupon Application
// Guideline Using GS1 DataBar Expanded Symbols"): each field is a length indicator (VLI) and digits.

type couponReader struct {
	s   string
	pos int
}

func (r *couponReader) done() bool { return r.pos >= len(r.s) }

func (r *couponReader) rest() int { return len(r.s) - r.pos }

func (r *couponReader) truncated(want int) *lintErr {
	if r.done() {
		return fail(ProblemCoupon, 0, len(r.s))
	}
	return fail(ProblemCoupon, r.pos, r.rest())
}

func (r *couponReader) vli(lo, hi byte, add int, nine bool) (int, *lintErr) {
	if r.done() {
		return 0, fail(ProblemCoupon, 0, len(r.s))
	}
	c := r.s[r.pos]
	if nine && c == '9' {
		r.pos++
		return 0, nil
	}
	if c < lo || c > hi {
		return 0, fail(ProblemCoupon, r.pos, 1)
	}
	r.pos++
	return int(c-'0') + add, nil
}

func (r *couponReader) field(n int) *lintErr {
	if r.rest() < n {
		return r.truncated(n)
	}
	r.pos += n
	return nil
}

func (r *couponReader) gcp(n int) *lintErr {
	if r.rest() < n {
		return r.truncated(n)
	}
	if e := lintGcpPos1(nil, r.s[r.pos:r.pos+n]); e != nil {
		return fail(e.problem, r.pos, n)
	}
	r.pos += n
	return nil
}

func (r *couponReader) code(ok func(byte) bool) *lintErr {
	if r.done() {
		return fail(ProblemCoupon, 0, len(r.s))
	}
	if !ok(r.s[r.pos]) {
		return fail(ProblemCoupon, r.pos, 1)
	}
	r.pos++
	return nil
}

func requirementCode(c byte) bool { return c <= '4' || c == '9' }

func (r *couponReader) purchase(gcp bool) *lintErr {
	n, e := r.vli('1', '5', 0, false)
	if e != nil {
		return e
	}
	if e := r.field(n); e != nil {
		return e
	}
	if e := r.code(requirementCode); e != nil {
		return e
	}
	if e := r.field(3); e != nil {
		return e
	}
	if !gcp {
		return nil
	}
	if r.done() {
		return fail(ProblemCoupon, 0, len(r.s))
	}
	n, e = r.vli('0', '6', 6, true)
	if e != nil {
		return e
	}
	if n > 0 {
		return r.gcp(n)
	}
	return nil
}

func (r *couponReader) date() (string, *lintErr) {
	if r.rest() < 6 {
		return "", r.truncated(6)
	}
	d := r.s[r.pos : r.pos+6]
	if lintYYMMDD(nil, d) != nil {
		return "", fail(ProblemCoupon, r.pos, 6)
	}
	r.pos += 6
	return d, nil
}

func lintCouponCode(_ *GS1Dictionary, s string) *lintErr {
	if e := lintNumeric(s); e != nil {
		return e
	}
	r := &couponReader{s: s}
	n, e := r.vli('0', '6', 6, false)
	if e != nil {
		return e
	}
	if e := r.gcp(n); e != nil {
		return e
	}
	if e := r.field(6); e != nil {
		return e
	}
	if n, e = r.vli('1', '5', 0, false); e != nil {
		return e
	}
	if e := r.field(n); e != nil {
		return e
	}
	if e := r.purchase(false); e != nil {
		return e
	}
	if !r.done() && s[r.pos] == '1' {
		r.pos++
		if e := r.code(func(c byte) bool { return c <= '3' }); e != nil {
			return e
		}
		if e := r.purchase(true); e != nil {
			return e
		}
	}
	if !r.done() && s[r.pos] == '2' {
		r.pos++
		if e := r.purchase(true); e != nil {
			return e
		}
	}
	expiry := ""
	if !r.done() && s[r.pos] == '3' {
		r.pos++
		if expiry, e = r.date(); e != nil {
			return e
		}
	}
	if !r.done() && s[r.pos] == '4' {
		r.pos++
		start, e := r.date()
		if e != nil {
			return e
		}
		if expiry != "" && start > expiry {
			return fail(ProblemCoupon, r.pos-14, 14)
		}
	}
	if !r.done() && s[r.pos] == '5' {
		r.pos++
		if n, e = r.vli('0', '9', 6, false); e != nil {
			return e
		}
		if e := r.field(n); e != nil {
			return e
		}
	}
	if !r.done() && s[r.pos] == '6' {
		r.pos++
		if n, e = r.vli('1', '7', 6, false); e != nil {
			return e
		}
		if e := r.gcp(n); e != nil {
			return e
		}
	}
	if !r.done() && s[r.pos] == '9' {
		r.pos++
		for _, ok := range []func(byte) bool{
			func(c byte) bool { return c == '0' || c == '1' || c == '2' || c == '5' || c == '6' },
			func(c byte) bool { return c <= '2' },
			func(byte) bool { return true },
			func(c byte) bool { return c == '0' || c == '1' },
		} {
			if e := r.code(ok); e != nil {
				return e
			}
		}
	}
	if !r.done() {
		return fail(ProblemCoupon, r.pos, r.rest())
	}
	return nil
}

func lintCouponPosOffer(_ *GS1Dictionary, s string) *lintErr {
	if e := lintNumeric(s); e != nil {
		return e
	}
	r := &couponReader{s: s}
	if e := r.code(func(c byte) bool { return c == '0' || c == '1' }); e != nil {
		return e
	}
	n, e := r.vli('0', '6', 6, false)
	if e != nil {
		return e
	}
	if e := r.field(n); e != nil {
		return e
	}
	if e := r.field(6); e != nil {
		return e
	}
	if n, e = r.vli('0', '9', 6, false); e != nil {
		return e
	}
	if e := r.field(n); e != nil {
		return e
	}
	if !r.done() {
		return fail(ProblemCoupon, r.pos, r.rest())
	}
	return nil
}
