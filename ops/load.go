package ops

import (
	"sync"
	"sync/atomic"
)

// Unit is a load unit of the operations: the tables one group of operations builds (launchpad
// docs/platform/performance.md section 2). The GS1 dictionary is the gs1syntax unit, built from its data package.
type Unit struct {
	Name string
	Load func()
}

func Units() []Unit {
	return []Unit{{"epc", func() { epc.get() }}}
}

// epcTables are the lookup tables of parseEpc and encodeEpc (TDS 2.3 sections 7, 14 and 15).
type epcTables struct {
	aiEncodings    map[string]aiEncoding
	codingByHeader [256]*coding
	codingByName   map[string]*coding
	plusByHeader   [256]*plusCoding
	plusByName     map[string]*plusCoding
	hostSeq7       map[string]int
	hostText7      [128]string
	hostCode14     map[string]int
	syntaxes       map[string]epcSyntax
	gs1Keys        map[string][]gs1KeyScheme
}

var epc = lazy[*epcTables]{build: func() *epcTables {
	t := &epcTables{
		aiEncodings: aiEncodingsOf(), codingByName: map[string]*coding{}, plusByName: map[string]*plusCoding{},
		hostSeq7: hostSeq7Of(), syntaxes: epcSyntaxesOf(), gs1Keys: gs1KeysOf(),
	}
	for _, c := range codings {
		t.codingByHeader[c.header] = c
		t.codingByName[c.name] = c
	}
	for _, c := range plusCodings {
		t.plusByHeader[c.header] = c
		t.plusByName[c.name] = c
	}
	t.hostText7, t.hostCode14 = hostTablesOf(t.hostSeq7)
	return t
}}

// lazy builds its value once, on the first get. A package-level sync.OnceValue allocates its closure at package init
// (Go 1.27.4); a lazy literal does not.
type lazy[T any] struct {
	build func() T
	done  atomic.Bool
	mu    sync.Mutex
	v     T
}

func (l *lazy[T]) get() T {
	if l.done.Load() {
		return l.v
	}
	return l.slow()
}

func (l *lazy[T]) slow() T {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.done.Load() {
		l.v = l.build()
		l.done.Store(true)
	}
	return l.v
}
