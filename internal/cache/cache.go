// Package cache provides a persistent compile cache for JSONPath queries.
//
// Compiled queries (segment sequences) are expensive to lex+parse repeatedly.
// The cache maps a raw path string to its compiled Query and persists the cache
// to disk as a binary file with CRC32 integrity. On load, the cache is rebuilt
// from disk; if the file is corrupt or missing, the cache starts empty.
//
// File format (little-endian):
//
//	[magic 4B]["JPCC"] [version 1B][0x01]
//	[entry_count uint32]
//	for each entry:
//	    [path_len uint16] [path ...]
//	    [seg_count uint16]
//	    for each segment:
//	        [type byte] [payload ...]
//	[crc32 4B]
//
// Segment type codes:
//
//	0x01 Root
//	0x02 Child   → [key_len uint16][key]
//	0x03 Recursive → [key_len uint16][key]
//	0x04 Index   → [idx int32]
//	0x05 Slice   → [has_start byte][start int32][has_end byte][end int32]
//	0x06 Wildcard
//	0x07 Filter  → [field_len uint16][field][op_len uint16][op][cmp_type byte][cmp_data...]
package cache

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"sync"

	"jsonpath-eval/internal/parser"
)

var fileMagic = [4]byte{'J', 'P', 'C', 'C'}

const currentVersion = 1

var (
	ErrBadMagic           = errors.New("cache: invalid magic bytes")
	ErrUnsupportedVersion = errors.New("cache: unsupported version")
	ErrCorrupt            = errors.New("cache: data corrupted")
	ErrTruncated          = errors.New("cache: file truncated")
)

// Cache is a compile cache for JSONPath queries.
type Cache struct {
	mu      sync.RWMutex
	entries map[string]parser.Query
	path    string
	dirty   bool
}

// New creates a cache backed by the file at path. If the file exists and is
// valid, entries are loaded.
func New(path string) *Cache {
	c := &Cache{
		entries: make(map[string]parser.Query),
		path:    path,
	}
	if data, err := os.ReadFile(path); err == nil {
		if entries, err := decode(data); err == nil {
			c.entries = entries
		}
	}
	return c
}

// Get retrieves a compiled query from the cache. Returns false if not cached.
func (c *Cache) Get(pathExpr string) (parser.Query, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	q, ok := c.entries[pathExpr]
	return q, ok
}

// Put stores a compiled query in the cache.
func (c *Cache) Put(pathExpr string, q parser.Query) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[pathExpr] = q
	c.dirty = true
}

// Len returns the number of cached entries.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Flush writes the cache to disk if it has been modified since last flush.
func (c *Cache) Flush() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.dirty {
		return nil
	}
	data, err := encode(c.entries)
	if err != nil {
		return err
	}
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("cache: write: %w", err)
	}
	if err := os.Rename(tmp, c.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("cache: rename: %w", err)
	}
	c.dirty = false
	return nil
}

// IsDirty reports whether the cache has unsaved changes.
func (c *Cache) IsDirty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dirty
}

// segment type codes
const (
	segRoot      byte = 0x01
	segChild     byte = 0x02
	segRecursive byte = 0x03
	segIndex     byte = 0x04
	segSlice     byte = 0x05
	segWildcard  byte = 0x06
	segFilter    byte = 0x07
)

// cmp type codes for filter
const (
	cmpFloat  byte = 0x01
	cmpString byte = 0x02
	cmpBool   byte = 0x03
)

func encode(entries map[string]parser.Query) ([]byte, error) {
	buf := make([]byte, 0, 1024)
	buf = append(buf, fileMagic[:]...)
	buf = append(buf, currentVersion)
	buf = binary.LittleEndian.AppendUint32(buf, uint32(len(entries)))

	for path, q := range entries {
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(path)))
		buf = append(buf, path...)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(q.Segs)))
		for _, seg := range q.Segs {
			encoded, err := encodeSeg(seg)
			if err != nil {
				return nil, err
			}
			buf = append(buf, encoded...)
		}
	}

	crc := crc32.ChecksumIEEE(buf)
	buf = binary.LittleEndian.AppendUint32(buf, crc)
	return buf, nil
}

func encodeSeg(seg parser.Segment) ([]byte, error) {
	var buf []byte
	switch s := seg.(type) {
	case parser.RootSeg:
		buf = append(buf, segRoot)
	case parser.ChildSeg:
		buf = append(buf, segChild)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(s.Key)))
		buf = append(buf, s.Key...)
	case parser.RecursiveSeg:
		buf = append(buf, segRecursive)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(s.Key)))
		buf = append(buf, s.Key...)
	case parser.IndexSeg:
		buf = append(buf, segIndex)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(int32(s.Index)))
	case parser.SliceSeg:
		buf = append(buf, segSlice)
		if s.Start != nil {
			buf = append(buf, 1)
			buf = binary.LittleEndian.AppendUint32(buf, uint32(int32(*s.Start)))
		} else {
			buf = append(buf, 0)
			buf = binary.LittleEndian.AppendUint32(buf, 0)
		}
		if s.End != nil {
			buf = append(buf, 1)
			buf = binary.LittleEndian.AppendUint32(buf, uint32(int32(*s.End)))
		} else {
			buf = append(buf, 0)
			buf = binary.LittleEndian.AppendUint32(buf, 0)
		}
	case parser.WildcardSeg:
		buf = append(buf, segWildcard)
	case parser.FilterSeg:
		buf = append(buf, segFilter)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(s.Field)))
		buf = append(buf, s.Field...)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(s.Op)))
		buf = append(buf, s.Op...)
		cmpBuf, err := encodeCmp(s.Cmp)
		if err != nil {
			return nil, err
		}
		buf = append(buf, cmpBuf...)
	default:
		return nil, fmt.Errorf("cache: unknown segment type")
	}
	return buf, nil
}

func encodeCmp(v any) ([]byte, error) {
	var buf []byte
	switch c := v.(type) {
	case float64:
		buf = append(buf, cmpFloat)
		buf = binary.LittleEndian.AppendUint64(buf, math.Float64bits(c))
	case string:
		buf = append(buf, cmpString)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(c)))
		buf = append(buf, c...)
	case bool:
		buf = append(buf, cmpBool)
		if c {
			buf = append(buf, 1)
		} else {
			buf = append(buf, 0)
		}
	default:
		// fallback: encode as string
		s := fmt.Sprint(v)
		buf = append(buf, cmpString)
		buf = binary.LittleEndian.AppendUint16(buf, uint16(len(s)))
		buf = append(buf, s...)
	}
	return buf, nil
}

func decode(data []byte) (map[string]parser.Query, error) {
	if len(data) < 13 {
		return nil, ErrTruncated
	}

	// CRC check
	payload := data[:len(data)-4]
	storedCRC := binary.LittleEndian.Uint32(data[len(data)-4:])
	if crc32.ChecksumIEEE(payload) != storedCRC {
		return nil, ErrCorrupt
	}

	pos := 0
	var m [4]byte
	copy(m[:], data[pos:pos+4])
	pos += 4
	if m != fileMagic {
		return nil, ErrBadMagic
	}

	ver := data[pos]
	pos++
	if ver != currentVersion {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedVersion, ver)
	}

	count := int(binary.LittleEndian.Uint32(data[pos : pos+4]))
	pos += 4

	entries := make(map[string]parser.Query, count)
	for i := 0; i < count; i++ {
		if pos+2 > len(payload) {
			return nil, ErrTruncated
		}
		pathLen := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+pathLen > len(payload) {
			return nil, ErrTruncated
		}
		path := string(data[pos : pos+pathLen])
		pos += pathLen

		if pos+2 > len(payload) {
			return nil, ErrTruncated
		}
		segCount := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2

		segs := make([]parser.Segment, 0, segCount)
		for j := 0; j < segCount; j++ {
			seg, newPos, err := decodeSeg(data, pos, len(payload))
			if err != nil {
				return nil, err
			}
			segs = append(segs, seg)
			pos = newPos
		}
		entries[path] = parser.Query{Segs: segs}
	}
	return entries, nil
}

func decodeSeg(data []byte, pos, limit int) (parser.Segment, int, error) {
	if pos >= limit {
		return nil, pos, ErrTruncated
	}
	typ := data[pos]
	pos++

	switch typ {
	case segRoot:
		return parser.RootSeg{}, pos, nil
	case segChild:
		if pos+2 > limit {
			return nil, pos, ErrTruncated
		}
		kl := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+kl > limit {
			return nil, pos, ErrTruncated
		}
		key := string(data[pos : pos+kl])
		pos += kl
		return parser.ChildSeg{Key: key}, pos, nil
	case segRecursive:
		if pos+2 > limit {
			return nil, pos, ErrTruncated
		}
		kl := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+kl > limit {
			return nil, pos, ErrTruncated
		}
		key := string(data[pos : pos+kl])
		pos += kl
		return parser.RecursiveSeg{Key: key}, pos, nil
	case segIndex:
		if pos+4 > limit {
			return nil, pos, ErrTruncated
		}
		idx := int(int32(binary.LittleEndian.Uint32(data[pos : pos+4])))
		pos += 4
		return parser.IndexSeg{Index: idx}, pos, nil
	case segSlice:
		if pos+10 > limit {
			return nil, pos, ErrTruncated
		}
		hasStart := data[pos] == 1
		pos++
		startVal := int(int32(binary.LittleEndian.Uint32(data[pos : pos+4])))
		pos += 4
		hasEnd := data[pos] == 1
		pos++
		endVal := int(int32(binary.LittleEndian.Uint32(data[pos : pos+4])))
		pos += 4
		var start, end *int
		if hasStart {
			start = &startVal
		}
		if hasEnd {
			end = &endVal
		}
		return parser.SliceSeg{Start: start, End: end}, pos, nil
	case segWildcard:
		return parser.WildcardSeg{}, pos, nil
	case segFilter:
		if pos+2 > limit {
			return nil, pos, ErrTruncated
		}
		fl := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+fl > limit {
			return nil, pos, ErrTruncated
		}
		field := string(data[pos : pos+fl])
		pos += fl

		if pos+2 > limit {
			return nil, pos, ErrTruncated
		}
		ol := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+ol > limit {
			return nil, pos, ErrTruncated
		}
		op := string(data[pos : pos+ol])
		pos += ol

		cmpVal, newPos, err := decodeCmp(data, pos, limit)
		if err != nil {
			return nil, pos, err
		}
		return parser.FilterSeg{Field: field, Op: op, Cmp: cmpVal}, newPos, nil
	default:
		return nil, pos, fmt.Errorf("cache: unknown segment type %d", typ)
	}
}

func decodeCmp(data []byte, pos, limit int) (any, int, error) {
	if pos >= limit {
		return nil, pos, ErrTruncated
	}
	typ := data[pos]
	pos++
	switch typ {
	case cmpFloat:
		if pos+8 > limit {
			return nil, pos, ErrTruncated
		}
		bits := binary.LittleEndian.Uint64(data[pos : pos+8])
		pos += 8
		return math.Float64frombits(bits), pos, nil
	case cmpString:
		if pos+2 > limit {
			return nil, pos, ErrTruncated
		}
		sl := int(binary.LittleEndian.Uint16(data[pos : pos+2]))
		pos += 2
		if pos+sl > limit {
			return nil, pos, ErrTruncated
		}
		s := string(data[pos : pos+sl])
		pos += sl
		return s, pos, nil
	case cmpBool:
		if pos >= limit {
			return nil, pos, ErrTruncated
		}
		b := data[pos] == 1
		pos++
		return b, pos, nil
	default:
		return nil, pos, fmt.Errorf("cache: unknown cmp type %d", typ)
	}
}
