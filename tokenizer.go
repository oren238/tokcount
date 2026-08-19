package main

// Counts records bytes, estimated tokens, and byte-class totals for one input.
type Counts struct {
	Bytes      int `json:"bytes"`
	Tokens     int `json:"tokens"`
	WordBytes  int `json:"word_bytes"`
	SpaceBytes int `json:"space_bytes"`
	PunctBytes int `json:"punct_bytes"`
	OtherBytes int `json:"other_bytes"`
}

const (
	classWord = iota
	classSpace
	classPunct
	classOther
)

func classify(b byte) int {
	switch {
	case b >= 'a' && b <= 'z',
		b >= 'A' && b <= 'Z',
		b >= '0' && b <= '9',
		b == '_':
		return classWord
	case b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f':
		return classSpace
	case b >= 0x21 && b <= 0x7e:
		return classPunct
	default:
		return classOther
	}
}

// Estimate applies the byte-class heuristic to data. Runs are scored as:
// word ceil(n/4), whitespace one token, punctuation n tokens, other ceil(n/2).
func Estimate(data []byte) Counts {
	var counts Counts
	counts.Bytes = len(data)
	for i := 0; i < len(data); {
		class := classify(data[i])
		j := i + 1
		for j < len(data) && classify(data[j]) == class {
			j++
		}
		run := j - i
		switch class {
		case classWord:
			counts.WordBytes += run
			counts.Tokens += (run + 3) / 4
		case classSpace:
			counts.SpaceBytes += run
			counts.Tokens++
		case classPunct:
			counts.PunctBytes += run
			counts.Tokens += run
		default:
			counts.OtherBytes += run
			counts.Tokens += (run + 1) / 2
		}
		i = j
	}
	return counts
}
