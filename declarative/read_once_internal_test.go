package declarative

import (
	"fmt"
	"testing"

	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/model"
	"github.com/birdtable/gragas-plugin-sdk/declarative/internal/ordered"
)

// The YAML config read keeps the words of each refusal and the order they are
// tried in: the parse, no document, then the two readings of a scalar.
func TestConfigDocumentRefusesInTheSameWords(t *testing.T) {
	apartWords := func(line int, text string) string {
		return printed("line %d holds the value %q, which YAML 1.1 and YAML 1.2 read as different values, and which of them the tool read is not known: nothing in it is compared", line, text).Error()
	}
	_, syntax := ordered.ParseStrict([]byte("a: yes\nb: [\n"))
	_, twice := ordered.ParseStrict([]byte("a: yes\na: 1\n"))
	for doc, want := range map[string]string{
		"":                  printed("it printed no document").Error(),
		"# yes\n":           printed("it printed no document").Error(),
		"~\n":               printed("it printed no document").Error(),
		"a: yes\nb: [\n":    printed("%v", syntax).Error(),
		"a: yes\na: 1\n":    printed("%v", twice).Error(),
		"a: 1\nb: on\n":     apartWords(2, "on"),
		"a: 1\ny: 2\n":      apartWords(2, "y"),
		"a: 'on'\nb: two\n": "",
	} {
		v, err := configDocument(model.ConfigYAML, []byte(doc))
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != want || (v == nil) != (want != "") {
			t.Errorf("%s: value %v, refusal %q, want %q", fmt.Sprintf("%q", doc), v, got, want)
		}
	}
}
