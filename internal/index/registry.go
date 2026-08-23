package index

// indexTags records per-key occupancy after a structural index is built
// from a JSON document. recordIndexTag is supposed to stamp each key
// that walk discovered.
var indexTags map[string]int

func recordIndexTag(key string, n int) {
	indexTags[key] = n
}
