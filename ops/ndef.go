package ops

import (
	"encoding/binary"
	"encoding/hex"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ZhijieGears/tagdata/gen"
)

// The header flags and TNF values of an NDEF record (NFC Forum NDEF Technical Specification 1.0).
const (
	ndefMB = 0x80
	ndefME = 0x40
	ndefCF = 0x20
	ndefSR = 0x10
	ndefIL = 0x08

	tnfEmpty       = 0
	tnfWellKnown   = 1
	tnfMedia       = 2
	tnfAbsoluteURI = 3
	tnfExternal    = 4
	tnfUnknown     = 5
	tnfUnchanged   = 6
	tnfReserved    = 7
)

var ndefTNFs = [...]gen.NdefTnf{
	gen.NdefTnfEmpty, gen.NdefTnfWellKnown, gen.NdefTnfMedia, gen.NdefTnfAbsoluteURI, gen.NdefTnfExternal,
	gen.NdefTnfUnknown,
}

type ndefRecord struct {
	tnf     byte
	typ, id string
	payload []byte
	chunks  int
	text    *gen.NdefText
	uri     string
	hasURI  bool
	poster  *gen.NdefSmartPoster
}

type ndefProblem struct {
	problem gen.ValueProblem
	record  int
}

func ParseNDEF(value string, container gen.ParseNdefRequestContainer) gen.NdefResult {
	r := gen.NdefResult{Value: value, Problems: []gen.ValueProblem{}, Records: []gen.NdefRecord{}}
	var p ndefProblem
	switch {
	case value == "":
		p = ndefProblem{ProblemEmpty, -1}
	case len(value)%2 != 0:
		p = ndefProblem{ProblemLength, -1}
	default:
		b, err := hex.DecodeString(value)
		if err != nil {
			p = ndefProblem{ProblemCharset, -1}
			break
		}
		ok := true
		switch container {
		case gen.ParseNdefRequestContainerMessage:
		case gen.ParseNdefRequestContainerTlv:
			b, ok = ndefFromTLV(b)
		case gen.ParseNdefRequestContainerNlen:
			b, ok = ndefFromFile(b, 2)
		case gen.ParseNdefRequestContainerEnlen:
			b, ok = ndefFromFile(b, 4)
		}
		if container != gen.ParseNdefRequestContainerMessage {
			if !ok {
				p = ndefProblem{ProblemContainer, -1}
				break
			}
			r.Message = gen.NewOptString(upperHex(b))
			if len(b) == 0 {
				break
			}
		}
		var recs []ndefRecord
		recs, p = readNDEF(b)
		r.Records = ndefRecords(recs)
	}
	setNDEFProblem(&r.Valid, &r.Problems, &r.Record, p)
	return r
}

// The TLV types of a Type 1, 2 and 5 tag's data area (NFC Forum Type 2 Tag 1.0, as tags_defs.h of the Android 14
// NFC stack defines them); Lock and Memory Control TLVs have 3 value bytes.
const (
	tlvNull        = 0x00
	tlvLockControl = 0x01
	tlvMemControl  = 0x02
	tlvNDEF        = 0x03
	tlvProprietary = 0xFD
	tlvTerminator  = 0xFE
)

// ndefFromTLV gives the value of the first NDEF Message TLV (NFC Forum Type 2 Tag 1.0), reading the TLVs before it
// as rw_t2t_ndef.cc of the Android 14 NFC stack does: a length is one byte, or FF and two bytes.
func ndefFromTLV(b []byte) ([]byte, bool) {
	for i := 0; i < len(b); {
		t := b[i]
		i++
		switch t {
		case tlvNull:
			continue
		case tlvTerminator:
			return nil, false
		case tlvLockControl, tlvMemControl, tlvNDEF, tlvProprietary:
		default:
			return nil, false
		}
		if i >= len(b) {
			return nil, false
		}
		n := int(b[i])
		i++
		if n == 0xFF {
			if i+2 > len(b) {
				return nil, false
			}
			n = int(b[i])<<8 | int(b[i+1])
			i += 2
		}
		if n > len(b)-i || (t == tlvLockControl || t == tlvMemControl) && n != 3 {
			return nil, false
		}
		if t == tlvNDEF {
			return b[i : i+n], true
		}
		i += n
	}
	return nil, false
}

// ndefFromFile gives the message of a Type 4 tag's NDEF file: a big-endian length of size bytes (2, NLEN, or 4,
// ENLEN) and the message (NFC Forum Type 4 Tag 3.0, as rw_t4t.cc of the Android 14 NFC stack reads it).
func ndefFromFile(b []byte, size int) ([]byte, bool) {
	if len(b) < size {
		return nil, false
	}
	n := 0
	for _, c := range b[:size] {
		n = n<<8 | int(c)
	}
	if n > len(b)-size {
		return nil, false
	}
	return b[size : size+n], true
}

func setNDEFProblem(valid *bool, problems *[]gen.ValueProblem, record *gen.OptInt, p ndefProblem) {
	*valid = p.problem == ""
	if p.problem == "" {
		return
	}
	*problems = append(*problems, p.problem)
	if p.record >= 0 {
		*record = gen.NewOptInt(p.record)
	}
}

func ndefRecords(recs []ndefRecord) []gen.NdefRecord {
	out := make([]gen.NdefRecord, len(recs))
	for i, rec := range recs {
		o := gen.NdefRecord{Tnf: ndefTNFs[rec.tnf], Type: rec.typ, ID: rec.id, Payload: upperHex(rec.payload)}
		if rec.chunks > 1 {
			o.Chunks = gen.NewOptInt(rec.chunks)
		}
		if rec.text != nil {
			o.Text = gen.NewOptNdefText(*rec.text)
		}
		if rec.hasURI {
			o.URI = gen.NewOptString(rec.uri)
		}
		if rec.poster != nil {
			o.SmartPoster = gen.NewOptNdefSmartPoster(*rec.poster)
		}
		out[i] = o
	}
	return out
}

// readNDEF reads the records of a message, joining chunked payloads, as NFC Forum NDEF 1.0 lays them out (checked
// against android.nfc.NdefRecord.parse of Android 14 and ndeflib 0.3.3). It gives the records read up to and
// including the one with the first problem.
func readNDEF(b []byte) ([]ndefRecord, ndefProblem) {
	var recs []ndefRecord
	pos := 0
	inChunk := false
	for {
		idx := len(recs)
		if inChunk {
			idx--
		}
		if pos >= len(b) {
			if inChunk {
				return recs, ndefProblem{ProblemChunk, idx}
			}
			return recs, ndefProblem{ProblemFlags, idx - 1}
		}
		h, next, ok := readNDEFHeader(b, pos)
		if !ok {
			return recs, ndefProblem{ProblemLength, idx}
		}
		flags, tnf := b[pos], b[pos]&0x07
		cf := flags&ndefCF != 0
		switch {
		case (flags&ndefMB != 0) != (pos == 0):
			return recs, ndefProblem{ProblemFlags, idx}
		case tnf == tnfReserved:
			return recs, ndefProblem{ProblemTNF, idx}
		case inChunk && (tnf != tnfUnchanged || h.typ != "" || flags&ndefIL != 0):
			return recs, ndefProblem{ProblemChunk, idx}
		case !inChunk && tnf == tnfUnchanged:
			return recs, ndefProblem{ProblemTNF, idx}
		case cf && flags&ndefME != 0:
			return recs, ndefProblem{ProblemChunk, idx}
		}
		if inChunk {
			last := &recs[idx]
			last.payload = append(last.payload, h.payload...)
			last.chunks++
		} else {
			if cf && tnf == tnfEmpty {
				return recs, ndefProblem{ProblemChunk, idx}
			}
			if p := checkNDEFFields(tnf, h, cf); p != "" {
				return recs, ndefProblem{p, idx}
			}
			recs = append(recs, ndefRecord{tnf: tnf, typ: h.typ, id: h.id, payload: h.payload, chunks: 1})
		}
		pos = next
		inChunk = cf
		if !cf {
			if p := decodeNDEFContent(&recs[idx]); p != "" {
				return recs, ndefProblem{p, idx}
			}
		}
		if flags&ndefME != 0 {
			if pos < len(b) {
				return recs, ndefProblem{ProblemLength, idx}
			}
			return recs, ndefProblem{}
		}
	}
}

type ndefHeader struct {
	typ, id string
	payload []byte
}

func readNDEFHeader(b []byte, pos int) (ndefHeader, int, bool) {
	var h ndefHeader
	flags := b[pos]
	i := pos + 1
	if i >= len(b) {
		return h, 0, false
	}
	typeLen := int(b[i])
	i++
	var payloadLen int
	if flags&ndefSR != 0 {
		if i >= len(b) {
			return h, 0, false
		}
		payloadLen = int(b[i])
		i++
	} else {
		if i+4 > len(b) {
			return h, 0, false
		}
		payloadLen = int(b[i])<<24 | int(b[i+1])<<16 | int(b[i+2])<<8 | int(b[i+3])
		i += 4
	}
	idLen := 0
	if flags&ndefIL != 0 {
		if i >= len(b) {
			return h, 0, false
		}
		idLen = int(b[i])
		i++
	}
	if len(b)-i < typeLen+idLen+payloadLen {
		return h, 0, false
	}
	h.typ = string(b[i : i+typeLen])
	i += typeLen
	h.id = string(b[i : i+idLen])
	i += idLen
	end := i + payloadLen
	h.payload = b[i:end:end]
	return h, end, true
}

// checkNDEFFields checks the type, ID and payload a TNF allows (NFC Forum NDEF 1.0: TNF 0 has none, TNF 5 and 6 no
// type; ndeflib 0.3.3 also requires a type for TNF 1 to 4) and the form of the type.
func checkNDEFFields(tnf byte, h ndefHeader, chunked bool) gen.ValueProblem {
	switch tnf {
	case tnfEmpty:
		if h.typ != "" || h.id != "" || len(h.payload) != 0 {
			return ProblemTNF
		}
		return ""
	case tnfUnknown:
		if h.typ != "" {
			return ProblemTNF
		}
	default:
		if h.typ == "" {
			return ProblemTNF
		}
		if !ndefTypeValid(tnf, h.typ) {
			return ProblemRecordType
		}
	}
	if !uriRefValid(h.id) {
		return ProblemCharset
	}
	return ""
}

var (
	// RFC 2141 section 2.2 <other> characters with letters and digits: the characters of NFC Forum RTD 1.0
	// well-known and external type names.
	rtdChars = newCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789()+,-.:=@;$_!*'%")
	// RFC 1035 section 2.3.1: letters, digits, hyphens and the dots between labels.
	domainChars = newCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-.")
	// RFC 2045 section 5.1: a token is printable ASCII but space and tspecials.
	mimeTokenChars = newCharset("!#$%&'*+-.0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ^_`abcdefghijklmnopqrstuvwxyz{|}~")
	// RFC 3986 section 2: unreserved and reserved characters and "%".
	uriChars = newCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?#[]@!$&'()*+,;=%")
	// RFC 3986 section 3.1.
	schemeChars = newCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+-.")
	// RFC 5646 section 2.1: subtags of letters and digits joined by "-".
	languageChars = newCharset("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-")
)

func ndefTypeValid(tnf byte, t string) bool {
	switch tnf {
	case tnfWellKnown:
		return inSet(rtdChars, t) && percentValid(t)
	case tnfExternal:
		domain, name, ok := strings.Cut(t, ":")
		return ok && domain != "" && name != "" && inSet(domainChars, domain) && inSet(rtdChars, name) &&
			percentValid(name)
	case tnfMedia:
		mt, _, _ := strings.Cut(t, ";")
		typ, sub, ok := strings.Cut(strings.TrimSpace(mt), "/")
		return ok && typ != "" && sub != "" && inSet(mimeTokenChars, typ) && inSet(mimeTokenChars, sub) &&
			printableASCII(t)
	case tnfAbsoluteURI:
		scheme, _, ok := strings.Cut(t, ":")
		return ok && scheme != "" && isLetter(scheme[0]) && inSet(schemeChars, scheme) && uriRefValid(t)
	}
	return false
}

func isLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

func uriRefValid(s string) bool { return inSet(uriChars, s) && percentValid(s) }

func percentValid(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && (i+2 >= len(s) || !isHex(s[i+1]) || !isHex(s[i+2])) {
			return false
		}
	}
	return true
}

func printableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

func decodeNDEFContent(rec *ndefRecord) gen.ValueProblem {
	if rec.tnf != tnfWellKnown {
		return ""
	}
	switch rec.typ {
	case "T":
		t, p := decodeNDEFText(rec.payload)
		rec.text = t
		return p
	case "U":
		u, p := decodeNDEFURI(rec.payload)
		rec.uri, rec.hasURI = u, p == ""
		return p
	case "Sp":
		sp, p := decodeSmartPoster(rec.payload)
		rec.poster = sp
		return p
	}
	return ""
}

// decodeNDEFText reads a Text record (NFC Forum Text RTD 1.0): a status byte (bit 7 UTF-16, bit 6 reserved, bits
// 5 to 0 the length of the language code), the IANA language code and the text; UTF-16 text without a byte order
// mark is big-endian.
func decodeNDEFText(p []byte) (*gen.NdefText, gen.ValueProblem) {
	if len(p) == 0 {
		return nil, ProblemLength
	}
	status := p[0]
	if status&0x40 != 0 {
		return nil, ProblemFormat
	}
	n := int(status & 0x3F)
	if n == 0 || 1+n > len(p) {
		return nil, ProblemLength
	}
	lang := string(p[1 : 1+n])
	if !inSet(languageChars, lang) {
		return nil, ProblemCharset
	}
	body := p[1+n:]
	t := &gen.NdefText{Language: gen.NewOptString(lang), Encoding: gen.NewOptNdefTextEncoding(gen.NdefTextEncodingUtf8)}
	if status&0x80 == 0 {
		if !utf8.Valid(body) {
			return nil, ProblemCharset
		}
		t.Text = string(body)
		return t, ""
	}
	t.Encoding = gen.NewOptNdefTextEncoding(gen.NdefTextEncodingUtf16)
	s, ok := decodeUTF16(body)
	if !ok {
		return nil, ProblemCharset
	}
	t.Text = s
	return t, ""
}

func decodeUTF16(b []byte) (string, bool) {
	if len(b)%2 != 0 {
		return "", false
	}
	order := binary.ByteOrder(binary.BigEndian)
	if len(b) >= 2 {
		switch {
		case b[0] == 0xFE && b[1] == 0xFF:
			b = b[2:]
		case b[0] == 0xFF && b[1] == 0xFE:
			order, b = binary.LittleEndian, b[2:]
		}
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = order.Uint16(b[2*i:])
	}
	var sb strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		switch {
		case utf16.IsSurrogate(rune(u)):
			if u >= 0xDC00 || i+1 == len(units) {
				return "", false
			}
			r := utf16.DecodeRune(rune(u), rune(units[i+1]))
			if r == utf8.RuneError {
				return "", false
			}
			sb.WriteRune(r)
			i++
		default:
			sb.WriteRune(rune(u))
		}
	}
	return sb.String(), true
}

// The URI identifier codes of the NFC Forum URI RTD 1.0, table 3; 0x24 to 0xFF are reserved.
var uriPrefixes = [...]string{
	"", "http://www.", "https://www.", "http://", "https://", "tel:", "mailto:", "ftp://anonymous:anonymous@",
	"ftp://ftp.", "ftps://", "sftp://", "smb://", "nfs://", "ftp://", "dav://", "news:", "telnet://", "imap:",
	"rtsp://", "urn:", "pop:", "sip:", "sips:", "tftp:", "btspp://", "btl2cap://", "btgoep://", "tcpobex://",
	"irdaobex://", "file://", "urn:epc:id:", "urn:epc:tag:", "urn:epc:pat:", "urn:epc:raw:", "urn:epc:", "urn:nfc:",
}

// decodeNDEFURI reads a URI record: the identifier code and the rest of the URI in UTF-8, without control
// characters (as ndeflib 0.3.3 checks it).
func decodeNDEFURI(p []byte) (string, gen.ValueProblem) {
	if len(p) == 0 {
		return "", ProblemLength
	}
	if int(p[0]) >= len(uriPrefixes) {
		return "", ProblemCode
	}
	rest := p[1:]
	if !utf8.Valid(rest) {
		return "", ProblemCharset
	}
	for _, c := range rest {
		if c < 0x20 {
			return "", ProblemCharset
		}
	}
	return uriPrefixes[p[0]] + string(rest), ""
}

// The Smart Poster actions of the NFC Forum Smart Poster RTD 1.0: do the action, save for later, open for editing.
var posterActions = [...]gen.NdefSmartPosterAction{
	gen.NdefSmartPosterActionDo, gen.NdefSmartPosterActionSave, gen.NdefSmartPosterActionEdit,
}

// decodeSmartPoster reads a Smart Poster record (NFC Forum Smart Poster RTD 1.0): an NDEF message with exactly one
// URI record, titles (Text records, at most one per language), at most one action ("act", one byte), size ("s",
// 32 bits) and type ("t", a media type in UTF-8) record, and icons (image or video media records); other records
// are ignored.
func decodeSmartPoster(p []byte) (*gen.NdefSmartPoster, gen.ValueProblem) {
	if len(p) == 0 {
		return nil, ProblemFormat
	}
	recs, prob := readNDEF(p)
	if prob.problem != "" {
		return nil, prob.problem
	}
	sp := &gen.NdefSmartPoster{}
	uris := 0
	var seenAct, seenSize, seenType bool
	for _, r := range recs {
		switch {
		case r.tnf == tnfWellKnown && r.typ == "U":
			uris++
			sp.URI = r.uri
		case r.tnf == tnfWellKnown && r.typ == "T":
			for _, t := range sp.Titles {
				if strings.EqualFold(t.Language.Value, r.text.Language.Value) {
					return nil, ProblemDuplicateIdentifier
				}
			}
			sp.Titles = append(sp.Titles, *r.text)
		case r.tnf == tnfWellKnown && r.typ == "act":
			if seenAct {
				return nil, ProblemDuplicateIdentifier
			}
			seenAct = true
			if len(r.payload) != 1 {
				return nil, ProblemLength
			}
			if int(r.payload[0]) >= len(posterActions) {
				return nil, ProblemCode
			}
			sp.Action = gen.NewOptNdefSmartPosterAction(posterActions[r.payload[0]])
		case r.tnf == tnfWellKnown && r.typ == "s":
			if seenSize {
				return nil, ProblemDuplicateIdentifier
			}
			seenSize = true
			if len(r.payload) != 4 {
				return nil, ProblemLength
			}
			sp.Size = gen.NewOptInt64(int64(binary.BigEndian.Uint32(r.payload)))
		case r.tnf == tnfWellKnown && r.typ == "t":
			if seenType {
				return nil, ProblemDuplicateIdentifier
			}
			seenType = true
			if !utf8.Valid(r.payload) {
				return nil, ProblemCharset
			}
			sp.Type = gen.NewOptString(string(r.payload))
		case r.tnf == tnfMedia && (strings.HasPrefix(r.typ, "image/") || strings.HasPrefix(r.typ, "video/")):
			sp.Icons = append(sp.Icons, gen.NdefIcon{Type: r.typ, Data: upperHex(r.payload)})
		}
	}
	if uris != 1 {
		return nil, ProblemFormat
	}
	return sp, ""
}
