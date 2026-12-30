package declarative

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/model"
	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
)

// How one part of a value stands against the preset's: looser, the same or tighter.
const (
	looser  = -1
	same    = 0
	tighter = 1
)

func sign(n int) int {
	switch {
	case n < 0:
		return looser
	case n > 0:
		return tighter
	}
	return same
}

// stable is v as one text that equal values share: numbers by their value,
// object members in key order, text quoted. v is a value of the ordered
// package's parse, or a Go value of a binding.
func stable(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(x)
	case string:
		return strconv.Quote(x)
	case int:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		// A whole binary64 inside int64's range is that whole number, so 2
		// and 2.0 are one value, and a whole number is compared exactly,
		// never through binary64 (Fable's remark 6 on 41bd64e9).
		if x >= -(1<<63) && x < 1<<63 && x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', -1, 64)
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = stable(e)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case *ordered.Map:
		return stable(ordered.Plain(x))
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = strconv.Quote(k) + ":" + stable(x[k])
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	return fmt.Sprintf("%T:%v", v, v)
}

// valueRank is where a value, as stable text, stands in the scale: its place
// in the order, or below every place where it reads as off.
func valueRank(scale model.ValueScale, v string) (int, bool) {
	if slices.ContainsFunc(scale.Off, func(o any) bool { return stable(o) == v }) {
		return -1, true
	}
	i := slices.IndexFunc(scale.Order, func(o any) bool { return stable(o) == v })
	return i, i >= 0
}

// off is whether the entry's value, as the config printed it, is one of the
// scale's off values.
func off(scale model.ValueScale, value any) bool {
	return value != nil && slices.ContainsFunc(scale.Off, func(o any) bool { return stable(o) == stable(value) })
}

// scaleOf is the scale that ranks the values of key: the key's own, where the
// adapter gives it one, and else the adapter's.
func scaleOf(scale model.ValueScale, key string) model.ValueScale {
	if i := slices.IndexFunc(scale.Keys, func(k model.KeyScale) bool { return k.Key == key }); i >= 0 {
		return model.ValueScale{Off: scale.Keys[i].Off, Order: scale.Keys[i].Order}
	}
	return model.ValueScale{Off: scale.Off, Order: scale.Order}
}
