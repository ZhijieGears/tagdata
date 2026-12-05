package ops

import (
	"strings"
	"time"

	"github.com/ZhijieGears/tagdata/gen"
)

// plusCoding is a binary coding scheme of TDS 2.3 table 14-1 introduced in TDS 2.x: header, +AIDC data toggle bit,
// 3-bit filter, for DSGTIN a prioritised date, the values of the EPC's AIs by Table F, for the "++" schemes a
// hostname, then +AIDC data (14.6, 15.3).
type plusCoding struct {
	name, scheme string
	header       byte
	ais          []string
	dated, host  bool
}

var plusCodings = []*plusCoding{
	{name: "cpi++", scheme: "cpi", header: 0xE6, ais: []string{"8010", "8011"}, host: true},
	{name: "gsrn++", scheme: "gsrn", header: 0xE7, ais: []string{"8018"}, host: true},
	{name: "gsrnp++", scheme: "gsrnp", header: 0xE8, ais: []string{"8017"}, host: true},
	{name: "sgln++", scheme: "sgln", header: 0xE9, ais: []string{"414", "254"}, host: true},
	{name: "gdti++", scheme: "gdti", header: 0xEA, ais: []string{"253"}, host: true},
	{name: "grai++", scheme: "grai", header: 0xEB, ais: []string{"8003"}, host: true},
	{name: "sgcn++", scheme: "sgcn", header: 0xEC, ais: []string{"255"}, host: true},
	{name: "itip++", scheme: "itip", header: 0xED, ais: []string{"8006", "21"}, host: true},
	{name: "giai++", scheme: "giai", header: 0xEE, ais: []string{"8004"}, host: true},
	{name: "sscc++", scheme: "sscc", header: 0xEF, ais: []string{"00"}, host: true},
	{name: "cpi+", scheme: "cpi", header: 0xF0, ais: []string{"8010", "8011"}},
	{name: "grai+", scheme: "grai", header: 0xF1, ais: []string{"8003"}},
	{name: "sgln+", scheme: "sgln", header: 0xF2, ais: []string{"414", "254"}},
	{name: "itip+", scheme: "itip", header: 0xF3, ais: []string{"8006", "21"}},
	{name: "gsrn+", scheme: "gsrn", header: 0xF4, ais: []string{"8018"}},
	{name: "gsrnp+", scheme: "gsrnp", header: 0xF5, ais: []string{"8017"}},
	{name: "gdti+", scheme: "gdti", header: 0xF6, ais: []string{"253"}},
	{name: "sgtin+", scheme: "sgtin", header: 0xF7, ais: []string{"01", "21"}},
	{name: "sgcn+", scheme: "sgcn", header: 0xF8, ais: []string{"255"}},
	{name: "sscc+", scheme: "sscc", header: 0xF9, ais: []string{"00"}},
	{name: "giai+", scheme: "giai", header: 0xFA, ais: []string{"8004"}},
	{name: "dsgtin+", scheme: "sgtin", header: 0xFB, ais: []string{"01", "21"}, dated: true},
	{name: "dsgtin++", scheme: "sgtin", header: 0xFC, ais: []string{"01", "21"}, dated: true, host: true},
	{name: "sgtin++", scheme: "sgtin", header: 0xFD, ais: []string{"01", "21"}, host: true},
}

// dateTypes are the AIs of the 4-bit date type indicator of the prioritised date (TDS 2.3 14.5.3).
var dateTypes = []string{"11", "13", "15", "16", "17", "7006", "7007"}

// maxEPCWords: the PC bits give the EPC's length in a 5-bit count of 16-bit words (TDS 2.3 14.6.1.3 note).
const maxEPCWords = 31

func optionalEPCAI(ai string) bool { return ai == "254" }

// serialRequired: GRAI, GDTI and SGCN EPCs need the serial component (TDS 2.3 6.3.4, 6.3.8, 6.3.10).
func serialRequired(scheme string, values map[string]string) bool {
	switch scheme {
	case "grai":
		return len(values["8003"]) <= 14
	case "gdti":
		return len(values["253"]) <= 13
	case "sgcn":
		return len(values["255"]) <= 13
	}
	return false
}

// encodePlus writes GS1 AI data as an EPC of c: the EPC's AIs, for DSGTIN the first date AI of the date type table
// with a 6-digit value, and every other AI as +AIDC data in the given order. It gives the AIs in the order the
// binary holds them.
func encodePlus(c *plusCoding, filter int, elems []aiValue, host string) ([]byte, []aiValue, gen.ValueProblem) {
	if filter > 7 {
		return nil, nil, ProblemFilter
	}
	values := make(map[string]string, len(elems))
	for _, e := range elems {
		values[e.ai] = e.value
	}
	for _, ai := range c.ais {
		if _, ok := values[ai]; !ok && !optionalEPCAI(ai) {
			return nil, nil, ProblemMissingAI
		}
	}
	if serialRequired(c.scheme, values) {
		return nil, nil, ProblemSerialRequired
	}
	date := -1
	if c.dated {
		for i, e := range elems {
			if len(e.value) == 6 && indexOf(dateTypes, e.ai) >= 0 {
				date = i
				break
			}
		}
		if date < 0 {
			return nil, nil, ProblemMissingAI
		}
	}
	var aidc []aiValue
	for i, e := range elems {
		if i != date && indexOf(c.ais, e.ai) < 0 {
			aidc = append(aidc, e)
		}
	}
	w := &bitWriter{}
	w.writeInt(int(c.header), 8)
	w.bit(len(aidc) > 0)
	w.writeInt(filter, 3)
	order := make([]aiValue, 0, len(elems))
	if c.dated {
		w.writeInt(indexOf(dateTypes, elems[date].ai), 4)
		if p := writeDate(w, elems[date].value); p != "" {
			return nil, nil, p
		}
	}
	for _, ai := range c.ais {
		v, ok := values[ai]
		if !ok {
			encodeAlnum(w, "", epc.get().aiEncodings[ai].first)
			continue
		}
		if p := encodeAI(w, ai, v); p != "" {
			return nil, nil, p
		}
		order = append(order, aiValue{ai, v})
	}
	if c.dated {
		order = append(order, elems[date])
	}
	if c.host {
		if p := encodeHost(w, host); p != "" {
			return nil, nil, p
		}
	}
	for _, e := range aidc {
		for i := 0; i < len(e.ai); i++ {
			w.writeInt(int(e.ai[i]-'0'), 4)
		}
		if p := encodeAI(w, e.ai, e.value); p != "" {
			return nil, nil, p
		}
		order = append(order, e)
	}
	b := w.words()
	if len(b) > 2*maxEPCWords {
		return nil, nil, ProblemNotEncodable
	}
	return b, order, ""
}

// decodePlus reads an EPC of c after its header, and the +AIDC data after it when the toggle bit is 1 (TDS 2.3
// 15.3: an 8-bit header of zero with fewer than 72 bits after it, or fewer than 8 bits left, ends the data).
func decodePlus(r *bitReader, c *plusCoding) (int, []aiValue, string, gen.ValueProblem) {
	if r.left() < 4 {
		return 0, nil, "", ProblemLength
	}
	toggle := r.readInt(1) == 1
	filter := r.readInt(3)
	var elems []aiValue
	var date aiValue
	if c.dated {
		if r.left() < 4 {
			return filter, nil, "", ProblemLength
		}
		t := r.readInt(4)
		if t >= len(dateTypes) {
			return filter, nil, "", ProblemCode
		}
		v, p := readDate(r)
		if p != "" {
			return filter, nil, "", p
		}
		date = aiValue{dateTypes[t], v}
	}
	values := map[string]string{}
	for _, ai := range c.ais {
		v, p := decodeAI(r, ai)
		if p != "" {
			return filter, nil, "", p
		}
		values[ai] = v
		if v != "" || !optionalEPCAI(ai) {
			elems = append(elems, aiValue{ai, v})
		}
	}
	if serialRequired(c.scheme, values) {
		return filter, nil, "", ProblemSerialRequired
	}
	if c.dated {
		elems = append(elems, date)
	}
	var host string
	if c.host {
		var p gen.ValueProblem
		if host, p = decodeHost(r); p != "" {
			return filter, nil, "", p
		}
	}
	if !toggle {
		return filter, elems, host, ""
	}
	n := len(elems)
	for r.left() >= 8 {
		h := r.readByte(8)
		if h == 0 && r.left() < 72 {
			break
		}
		if h>>4 > 9 || h&15 > 9 || tableK[int(h>>4)*10+int(h&15)] == 0 {
			return filter, nil, "", ProblemUnknownAI
		}
		ai := []byte{'0' + h>>4, '0' + h&15}
		for len(ai) < int(tableK[int(h>>4)*10+int(h&15)]) {
			if r.left() < 4 {
				return filter, nil, "", ProblemLength
			}
			d := r.readByte(4)
			if d > 9 {
				return filter, nil, "", ProblemUnknownAI
			}
			ai = append(ai, '0'+d)
		}
		v, p := decodeAI(r, string(ai))
		if p != "" {
			return filter, nil, "", p
		}
		elems = append(elems, aiValue{string(ai), v})
	}
	if len(elems) == n {
		return filter, nil, "", ProblemFormat
	}
	return filter, elems, host, ""
}

func indexOf(list []string, s string) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
}

// Optimisation Table A of TDS 2.3 14.5.16: the 7-bit values that stand for subdomains and top-level domains; the
// other 7-bit values are ASCII, except 0000000 to 0000011 (Tables B1 to B4) and the reserved 0000100 to 0011101,
// 0100100 and 1000000.
func hostSeq7Of() map[string]int {
	return map[string]int{
		"qr.": 0x1E, "www.": 0x1F, "id.": 0x20, ".com": 0x5B, ".org": 0x5C, ".net": 0x5D, ".int": 0x5E, ".edu": 0x60,
		".gov": 0x7B, ".mil": 0x7C, ".biz": 0x7D, ".eco": 0x7E, ".med": 0x7F,
	}
}

// Optimisation Tables B1 to B4 of TDS 2.3 14.5.16, indexed by the second 7 bits after 0000000 to 0000011. B3 prints
// the first bits of .org.cn and .net.cn as 0000000; their rows sit in B3's sequence, after .com.cn.
var hostSeq14 = [4][]string{
	{".ac", ".ad", ".ae", ".af", ".ag", ".ai", ".al", ".am", ".ao", ".aq", ".ar", ".as", ".at", ".au", ".aw", ".ax", ".az", ".ba", ".bb", ".bd", ".be", ".bf", ".bg", ".bh", ".bi", ".bj", ".bm", ".bn", ".bo", ".bq", ".br", ".bs", ".bt", ".bw", ".by", ".bz", ".ca", ".cc", ".cd", ".cf", ".cg", ".ch", ".ci", ".ck", ".cl", ".cm", ".cn", ".co", ".cr", ".cu", ".cv", ".cw", ".cx", ".cy", ".cz", ".de", ".dj", ".dk", ".dm", ".do", ".dz", ".ec", ".ee", ".eg", ".eh", ".er", ".es", ".et", ".eu", ".fi", ".fj", ".fk", ".fm", ".fo", ".fr", ".ga", ".gd", ".ge", ".gf", ".gg", ".gh", ".gi", ".gl", ".gm", ".gn", ".gp", ".gq", ".gr", ".gs", ".gt", ".gu", ".gw", ".gy", ".hk", ".hm", ".hn", ".hr", ".ht", ".hu", ".id", ".ie", ".il", ".im", ".in", ".io", ".iq", ".ir", ".is", ".it", ".je", ".jm", ".jo", ".jp", ".ke", ".kg", ".kh", ".ki", ".km", ".kn", ".kp", ".kr", ".kw", ".ky", ".kz", ".la", ".lb", ".lc", ".li"},
	{".lk", ".lr", ".ls", ".lt", ".lu", ".lv", ".ly", ".ma", ".mc", ".md", ".me", ".mg", ".mh", ".mk", ".ml", ".mm", ".mn", ".mo", ".mp", ".mq", ".mr", ".ms", ".mt", ".mu", ".mv", ".mw", ".mx", ".my", ".mz", ".na", ".nc", ".ne", ".nf", ".ng", ".ni", ".nl", ".no", ".np", ".nr", ".nu", ".nz", ".om", ".pa", ".pe", ".pf", ".pg", ".ph", ".pk", ".pl", ".pm", ".pn", ".pr", ".ps", ".pt", ".pw", ".py", ".qa", ".re", ".ro", ".rs", ".ru", ".rw", ".sa", ".sb", ".sc", ".sd", ".se", ".sg", ".sh", ".si", ".sk", ".sl", ".sm", ".sn", ".sr", ".ss", ".st", ".su", ".sv", ".sx", ".sy", ".sz", ".tc", ".td", ".tf", ".tg", ".th", ".tj", ".tk", ".tl", ".tm", ".tn", ".to", ".tr", ".tt", ".tv", ".tw", ".tz", ".ua", ".ug", ".us", ".uy", ".uz", ".va", ".vc", ".ve", ".vg", ".vi", ".vn", ".vu", ".wf", ".ws", ".ye", ".yt", ".za", ".zm", ".zw"},
	{".com.au", ".net.au", ".org.au", ".co.at", ".com.bd", ".co.bd", ".com.br", ".net.br", ".co.nz", ".com.ng", ".com.pk", ".co.in", ".com.in", ".co.il", ".co.jp", ".co.za", ".co.kr", ".com.es", ".com.lk", ".co.th", ".co.tt", ".com.tt", ".com.tr", ".biz.tr", ".com.ua", ".co.uk", ".co.zm", ".com.zm", ".com.cn", ".org.cn", ".net.cn", ".gov.cn"},
	{".tech"},
}

// The characters of a hostname: those of a host name and port (RFC 3986 3.2.2, 3.2.3) that are in GS1 character
// set 82 (TDS 2.3 14.5.16.1).
var hostChars = charset{0x7ff600000000000, 0x7fffffe07fffffe}

// hostTablesOf gives the text of each 7-bit value and the 14-bit value of each sequence of Tables B1 to B4 (TDS 2.3
// 14.5.16).
func hostTablesOf(seq7 map[string]int) (text7 [128]string, code14 map[string]int) {
	for c := 0x21; c < 0x80; c++ {
		if c != 0x24 && c != 0x40 {
			text7[c] = string(rune(c))
		}
	}
	for s, c := range seq7 {
		text7[c] = s
	}
	code14 = map[string]int{}
	for t, list := range hostSeq14 {
		for i, s := range list {
			code14[s] = t<<7 | i
		}
	}
	return text7, code14
}

func validHost(h string) bool { return h != "" && len(h) <= 63 && inSet(hostChars, h) }

// encodeHost writes a hostname by TDS 2.3 14.5.16.1 in the fewest bits: URN Code 40 when every character is one of
// its characters and it is not longer; otherwise 7-bit ASCII with the optimisation sequences, chosen so that the
// fewest 7-bit sequences are written (on a tie the longer match).
func encodeHost(w *bitWriter, h string) gen.ValueProblem {
	if !validHost(h) {
		return ProblemHostname
	}
	t := epc.get()
	n := len(h)
	units := make([]int, n+1)
	step := make([]int, n)
	for i := n - 1; i >= 0; i-- {
		units[i], step[i] = units[i+1]+1, 1
		for s := range t.hostSeq7 {
			if strings.HasPrefix(h[i:], s) && (units[i+len(s)]+1 < units[i] || (units[i+len(s)]+1 == units[i] && len(s) > step[i])) {
				units[i], step[i] = units[i+len(s)]+1, len(s)
			}
		}
		for s := range t.hostCode14 {
			if strings.HasPrefix(h[i:], s) && (units[i+len(s)]+2 < units[i] || (units[i+len(s)]+2 == units[i] && len(s) > step[i])) {
				units[i], step[i] = units[i+len(s)]+2, len(s)
			}
		}
	}
	if inSet(urn40Set, h) && 16*((n+2)/3) <= 7*units[0] {
		w.bit(false)
		w.writeInt(n, 6)
		writeURN40(w, h)
		return ""
	}
	if units[0] > 63 {
		return ProblemHostname
	}
	w.bit(true)
	w.writeInt(units[0], 6)
	for i := 0; i < n; i += step[i] {
		s := h[i : i+step[i]]
		if c, ok := t.hostCode14[s]; ok {
			w.writeInt(c, 14)
		} else if c, ok := t.hostSeq7[s]; ok {
			w.writeInt(c, 7)
		} else {
			w.writeInt(int(s[0]), 7)
		}
	}
	return ""
}

func decodeHost(r *bitReader) (string, gen.ValueProblem) {
	t := epc.get()
	if r.left() < 7 {
		return "", ProblemLength
	}
	ascii := r.readInt(1) == 1
	l := r.readInt(6)
	var h string
	if !ascii {
		var p gen.ValueProblem
		if h, p = readURN40(r, l); p == ProblemLength {
			return "", p
		}
	} else {
		var b strings.Builder
		for u := 0; u < l; u++ {
			if r.left() < 7 {
				return "", ProblemLength
			}
			c := r.readInt(7)
			if c < len(hostSeq14) {
				if u++; u >= l || r.left() < 7 {
					return "", ProblemHostname
				}
				i := r.readInt(7)
				if i >= len(hostSeq14[c]) {
					return "", ProblemHostname
				}
				b.WriteString(hostSeq14[c][i])
				continue
			}
			if t.hostText7[c] == "" {
				return "", ProblemHostname
			}
			b.WriteString(t.hostText7[c])
		}
		h = b.String()
	}
	if !validHost(h) {
		return "", ProblemHostname
	}
	return h, ""
}

// encodePlusValue writes GS1 AI data or a pure identity URI as an EPC of c. The hostname of a "++" scheme is that
// of a GS1 Digital Link URI value, otherwise that of stem; only https:// and no path before the AIs (TDS 2.3
// 14.5.16).
func encodePlusValue(d *GS1Dictionary, value string, c *plusCoding, filter int, stem string, today time.Time) (epcRead, gen.ValueProblem) {
	e := epcRead{plus: c, form: gen.EpcResultFormGs1}
	data := value
	switch {
	case value == "":
		return e, ProblemEmpty
	case strings.HasPrefix(value, "urn:epc:id:"), strings.HasPrefix(value, "urn:epc:class:"):
		u, p := readEPC(value)
		e.form = u.form
		if p != "" {
			return e, p
		}
		if u.id.scheme != c.scheme {
			return e, ProblemNotEncodable
		}
		e.id, e.hasID = u.id, true
		data = gs1Of(e.id)
	}
	g := ParseGS1(d, data, stem, today)
	if !g.Valid {
		return e, g.Problems[0]
	}
	var host string
	if c.host {
		var ok bool
		if host, ok = plusHost(value, stem, g.Elements[0].Ai); !ok {
			return e, ProblemHostname
		}
	}
	elems := make([]aiValue, len(g.Elements))
	for i, el := range g.Elements {
		elems[i] = aiValue{el.Ai, el.Value}
	}
	b, order, p := encodePlus(c, filter, elems, host)
	if p != "" {
		return e, p
	}
	e.filter, e.elems, e.host, e.bits, e.nbits = filter, order, host, b, len(b)*8
	return e, ""
}

func plusHost(value, stem, firstAI string) (string, bool) {
	uri := strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://")
	s := stem
	if uri {
		s = value
	}
	rest, ok := strings.CutPrefix(s, "https://")
	host, path, _ := strings.Cut(rest, "/")
	if uri {
		ok = ok && strings.HasPrefix(path, firstAI+"/")
	} else {
		ok = ok && path == ""
	}
	return host, ok && validHost(host)
}

// plusResult completes the result of an EPC of a coding scheme introduced in TDS 2.x: its AIs checked as parseGs1
// checks them, the Digital Link URI on its own hostname, and the pure identity URI when cp is given or the GTIN is
// a GTIN-8 (TDS 7.3.2).
func plusResult(d *GS1Dictionary, r gen.EpcResult, e epcRead, p gen.ValueProblem, cp int, stem string, today time.Time) gen.EpcResult {
	if e.host != "" {
		stem = "https://" + e.host
	}
	var gs1 gen.Gs1Result
	if p == "" {
		var b strings.Builder
		for _, el := range e.elems {
			b.WriteString("(" + el.ai + ")" + strings.ReplaceAll(el.value, "(", `\(`))
		}
		if gs1 = ParseGS1(d, b.String(), stem, today); !gs1.Valid {
			p = gs1.Problems[0]
		}
	}
	scheme := e.plus.scheme
	if p == "" && scheme == "sgtin" && sgtinExcluded(gs1.Elements[0].Value) {
		p = ProblemCompanyPrefix
	}
	if p == "" && !e.hasID && (cp > 0 || ((scheme == "sgtin" || scheme == "itip") && strings.HasPrefix(gs1.Elements[0].Value, "000000"))) {
		e.id, p = epcFromGS1(gs1.Elements, scheme, cp)
		e.hasID = p == ""
	}
	if p != "" {
		r.Problems = []gen.ValueProblem{p}
		return r
	}
	r.Valid = true
	r.Scheme = gen.NewOptString(scheme)
	r.Coding = gen.NewOptString(e.plus.name)
	r.Filter = gen.NewOptInt(e.filter)
	if e.hasID {
		r.PureIdentity = gen.NewOptString(e.id.uri())
	}
	if e.host != "" {
		r.Hostname = gen.NewOptString(e.host)
	}
	r.Bracketed, r.ElementString, r.DigitalLink = gs1.Bracketed, gs1.ElementString, gs1.DigitalLink
	return r
}
