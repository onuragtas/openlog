// The second half of symbolication: the symbol table of the file a mapping points at.
//
// No build tag — debug/elf is a parser, so this is tested here rather than only on a machine that can run
// BPF. The awkward part is that /proc/<pid>/maps gives a **file offset** while ELF symbols carry **virtual
// addresses**, and the two are only related through the PT_LOAD program headers. Skipping that conversion
// does not fail: it names every frame after whichever symbol sits at the wrong address.
package symbol

import (
	"debug/elf"
	"fmt"
	"sort"
)

// MaxTableBytes bounds one file's symbols. A single binary must not be able to spend the whole
// symbolication budget: past this it is treated as stripped, which costs names in that one file and
// keeps the profiler inside its memory limit.
var MaxTableBytes = 8 << 20

// maxRawSymbols bounds what is read to find out. debug/elf parses a whole symbol table at once, so a
// database server of several hundred MB cost more than the unit's MemoryMax every interval, only for its
// table to be thrown away. A file past this has far more than MaxTableBytes of functions.
func maxRawSymbols() uint64 { return 4 * uint64(MaxTableBytes) }

// rawSymbols is the size of a symbol section and of its names.
func rawSymbols(f *elf.File, kind elf.SectionType) uint64 {
	s := f.SectionByType(kind)
	if s == nil {
		return 0
	}
	size := s.Size
	if int(s.Link) < len(f.Sections) {
		size += f.Sections[s.Link].Size
	}
	return size
}

// Table is one file's symbols, sorted by address so a lookup is a binary search.
type Table struct {
	addrs []uint64
	sizes []uint64
	names []string
	// loads are the PT_LOAD segments, kept to convert a file offset into a virtual address.
	loads []load
	// bytes is roughly what this table costs in memory, for the resolver's budget.
	bytes int
}

// Bytes is roughly what the table costs in memory.
func (t *Table) Bytes() int { return t.bytes }

type load struct{ off, vaddr, filesz uint64 }

// LoadTable reads the symbols of an on-disk file.
func LoadTable(path string) (*Table, error) {
	f, err := elf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("symbol: open %s: %w", path, err)
	}
	defer f.Close()
	return NewTable(f)
}

// NewTable builds a table from an already-parsed file.
//
// Both .symtab and .dynsym are read. A stripped binary has only the dynamic table, which holds far fewer
// names but still enough to tell one shared library's exported function from another.
func NewTable(f *elf.File) (*Table, error) {
	t := &Table{}
	for _, p := range f.Progs {
		if p.Type == elf.PT_LOAD {
			t.loads = append(t.loads, load{off: p.Off, vaddr: p.Vaddr, filesz: p.Filesz})
		}
	}

	type entry struct {
		addr, size uint64
		name       string
	}
	var all []entry
	add := func(syms []elf.Symbol) {
		for _, s := range syms {
			// Only functions with a real address are useful here; a data symbol never appears in a stack.
			if s.Value == 0 || s.Name == "" || elf.ST_TYPE(s.Info) != elf.STT_FUNC {
				continue
			}
			all = append(all, entry{addr: s.Value, size: s.Size, name: s.Name})
		}
	}
	if rawSymbols(f, elf.SHT_SYMTAB) > maxRawSymbols() || rawSymbols(f, elf.SHT_DYNSYM) > maxRawSymbols() {
		return t, nil // as below, without reading it first
	}
	if syms, err := f.Symbols(); err == nil {
		add(syms)
	}
	if dyn, err := f.DynamicSymbols(); err == nil {
		add(dyn)
	}
	if len(all) == 0 {
		// Not an error: a stripped binary is normal, and the caller falls back to the address.
		return t, nil
	}
	// Measure before building. A Go binary or a JVM can carry hundreds of thousands of symbols, and three
	// parallel slices of them is the allocation that killed this process under MemoryMax.
	size := 0
	for _, e := range all {
		size += 8 + 8 + 16 + len(e.name) // addr, size, string header, bytes
	}
	if size > MaxTableBytes {
		// Deliberately not an error: the caller names frames "<binary>+0x<offset>", which still says which
		// binary burned the CPU (contract §7).
		return t, nil
	}
	sort.Slice(all, func(i, j int) bool { return all[i].addr < all[j].addr })
	// Exact capacities: growing three slices to their final length doubles the peak.
	t.addrs = make([]uint64, 0, len(all))
	t.sizes = make([]uint64, 0, len(all))
	t.names = make([]string, 0, len(all))
	for _, e := range all {
		t.addrs = append(t.addrs, e.addr)
		t.sizes = append(t.sizes, e.size)
		t.names = append(t.names, e.name)
	}
	t.bytes = size
	return t, nil
}

// VaddrFor converts a file offset into the virtual address the symbols are expressed in.
//
// This is the conversion that makes every other number mean something. A file offset is only inside one
// PT_LOAD segment, and the shift between the two is that segment's own.
func (t *Table) VaddrFor(fileOffset uint64) (uint64, bool) {
	for _, l := range t.loads {
		if fileOffset >= l.off && fileOffset < l.off+l.filesz {
			return fileOffset - l.off + l.vaddr, true
		}
	}
	return 0, false
}

// Lookup names the function containing a virtual address.
//
// A symbol with a size covers [addr, addr+size); one without a size — common in hand-written assembly —
// is credited with everything up to the next symbol, which is the best available answer and is why the
// table is kept sorted.
func (t *Table) Lookup(vaddr uint64) (string, bool) {
	if len(t.addrs) == 0 {
		return "", false
	}
	i := sort.Search(len(t.addrs), func(i int) bool { return t.addrs[i] > vaddr })
	if i == 0 {
		return "", false // below the first symbol
	}
	i--
	if s := t.sizes[i]; s > 0 && vaddr >= t.addrs[i]+s {
		return "", false // in the gap after a sized symbol
	}
	return t.names[i], true
}

// Empty reports whether the file carried no usable symbols.
func (t *Table) Empty() bool { return len(t.addrs) == 0 }
