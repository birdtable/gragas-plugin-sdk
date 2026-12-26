package declarative

import (
	"github.com/birdtable/go-files/jsonmerge"
)

// Merge answers base with project merged into it, as compact JSON ended by a newline. It is a call to
// go-files's jsonmerge and holds no merge logic of its own; what it promises is that package's contract:
//   - objects merge member by member, the preset's order is kept, and what the project adds follows;
//   - a list that listKeys names, by its RFC 6901 pointer (each list index written *), merges element by element
//     on the member listKeys maps it to, such as "id"; every other list is the project's, whole;
//   - the project wins at every scalar, whether it weakens a rule or not, and a null never deletes a member;
//   - an input that is not one JSON value, a name twice in an object, a keyed place that is not a list, an
//     element without its string key, a key twice in a list and a clash of kinds are refused, each naming the
//     input and the place.
func Merge(base, project []byte, listKeys map[string]string) ([]byte, error) {
	return jsonmerge.Merge(base, project, listKeys)
}
