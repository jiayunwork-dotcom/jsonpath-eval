package merge

import "fmt"

func Union(a, b []any) []any {
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		key := fmt.Sprintf("%v", v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

func Intersect(a, b []any) []any {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

func Difference(a, b []any) []any {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	var out []any
	seen := map[string]bool{}
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

func SymmetricDifference(a, b []any) []any {
	aSet := map[string]bool{}
	bSet := map[string]bool{}
	for _, v := range a {
		aSet[fmt.Sprintf("%v", v)] = true
	}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	seen := map[string]bool{}
	var out []any
	for _, v := range a {
		key := fmt.Sprintf("%v", v)
		if !bSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		key := fmt.Sprintf("%v", v)
		if !aSet[key] && !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}

func IsSubset(a, b []any) bool {
	bSet := map[string]bool{}
	for _, v := range b {
		bSet[fmt.Sprintf("%v", v)] = true
	}
	for _, v := range a {
		if !bSet[fmt.Sprintf("%v", v)] {
			return false
		}
	}
	return true
}

func IsDisjoint(a, b []any) bool {
	return len(Intersect(a, b)) == 0
}
