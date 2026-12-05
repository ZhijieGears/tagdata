package ops

import (
	"math/big"
	"strings"
	"testing"
)

func TestCharsetsHoldTheirCharacters(t *testing.T) {
	for _, c := range []struct {
		name  string
		set   charset
		chars string
	}{
		{"upperHexSet", upperHexSet, "0123456789ABCDEF"},
		{"lowerHexSet", lowerHexSet, "0123456789abcdef"},
		{"base64Set", base64Set, base64Alphabet},
		{"urn40Set", urn40Set, urn40Alphabet[1:]},
		{"ascii7Set", ascii7Set, gs3a3Plain + gs3a3Escaped + "#"},
		{"hostChars", hostChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-.:"},
		{"gs3a3PlainChars", gs3a3PlainChars, gs3a3Plain},
		{"uriEscapedChars", uriEscapedChars, gs3a3Escaped + "#"},
		{"cset82Chars", cset82Chars, gs3a3Plain + gs3a3Escaped},
		{"cageChars", cageChars, "0123456789ABCDEFGHJKLMNPQRSTUVWXYZ"},
		{"sixBitChars", sixBitChars, "#-/0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"},
		{"digitChars", digitChars, "0123456789"},
		{"cprefPlain", cprefPlain, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-"},
		{"adiEscapes", adiEscapes, "/"},
		{"cprefEsc", cprefEsc, "/#"},
		{"noChars", noChars, ""},
		{"cset39Set", cset39Set, cset39},
		{"cset64Set", cset64Set, cset64},
		{"rtdChars", rtdChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789()+,-.:=@;$_!*'%"},
		{"domainChars", domainChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-."},
		{"mimeTokenChars", mimeTokenChars, "!#$%&'*+-.0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ^_`abcdefghijklmnopqrstuvwxyz{|}~"},
		{"uriChars", uriChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?#[]@!$&'()*+,;=%"},
		{"schemeChars", schemeChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+-."},
		{"languageChars", languageChars, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-"},
		{"hibcMod43Chars", hibcMod43Chars, hibcMod43},
		{"hibcAlnumChars", hibcAlnumChars, hibcAlnum},
		{"hibcLotChars", hibcLotChars, hibcLotSet},
		{"ppnChars", ppnChars, ppnSet},
		{"isbtFINChars", isbtFINChars, isbtFIN},
		{"isbtAlnumChars", isbtAlnumChars, isbtAlnum},
		{"isbtFlagsChars", isbtFlagsChars, isbtFlags},
	} {
		for b := range 256 {
			if want := strings.IndexByte(c.chars, byte(b)) >= 0; c.set.has(byte(b)) != want {
				t.Errorf("%s: byte %#x in the set is %v, want %v", c.name, b, !want, want)
			}
		}
	}
}

func TestIntBits(t *testing.T) {
	p, limit := big.NewInt(1), new(big.Int)
	for l, b := 1, 0; l < len(intBits); l++ {
		p.Mul(p, big.NewInt(10))
		for limit.Lsh(big.NewInt(1), uint(b)).Cmp(p) < 0 {
			b++
		}
		if intBits[l] != b {
			t.Errorf("intBits[%d] = %d, want %d", l, intBits[l], b)
		}
	}
}

func TestCurrencyTable(t *testing.T) {
	if len(iso4217)%iso4217Row != 0 {
		t.Fatalf("table length %d is not rows of %d", len(iso4217), iso4217Row)
	}
	prev := ""
	for i := 0; i < len(iso4217); i += iso4217Row {
		row := iso4217[i : i+iso4217Row]
		if row[:3] <= prev || !allDigits(row[:3]) || row[3:6] != strings.ToUpper(row[3:6]) {
			t.Errorf("row %q out of order or malformed", row)
		}
		prev = row[:3]
		if got := currencyRow(row[:3]); got != row {
			t.Errorf("currencyRow(%q) = %q", row[:3], got)
		}
	}
	for code, want := range map[string]string{"978": "978EUR2", "392": "392JPY0", "999": "999XXX-", "975": "", "000": ""} {
		if got := currencyRow(code); got != want {
			t.Errorf("currencyRow(%q) = %q, want %q", code, got, want)
		}
	}
}
