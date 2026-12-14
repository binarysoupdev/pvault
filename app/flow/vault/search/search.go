package search_flow

import (
	"flag"
	"pvault/app/flow/prompt"
	vault_flow "pvault/app/flow/vault"
	"strings"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

var RESULT_STYLE = style.New(style.YELLOW)
var HIGHLIGHT_STYLE = style.New(style.YELLOW, style.UNDERLINE)

type SearchFlow struct {
	term *string
}

func NewSearchFlow(flags *flag.FlagSet) SearchFlow {
	return SearchFlow{
		term: flags.String("s", "", "the search term"),
	}
}

func (f SearchFlow) SearchNames(v vault_flow.Vault) ([]string, error) {
	names, err := v.SearchNames(*f.term)
	if err != nil {
		return nil, errors.Chain(err, "error searching names")
	}

	if len(names) == 0 {
		return nil, errors.New("no matches found")
	}

	return names, nil
}

func (f SearchFlow) Display(names []string) {
	f.displayMatches(names)
}

func (f SearchFlow) Select(names []string) (string, error) {
	if len(names) == 1 {
		f.displayMatch(names[0], 0)
		return names[0], nil
	}

	f.displayMatches(names)
	index := prompt.Number("Enter INDEX: ", -1)

	if index < 0 || index >= len(names) {
		return "", errors.Format("invalid index \"%d\"", index)
	}

	return names[index], nil
}

func (f SearchFlow) displayMatches(matches []string) {
	for i, match := range matches {
		f.displayMatch(match, i)
	}
}

func (f SearchFlow) displayMatch(match string, index int) {
	start := strings.Index(strings.ToLower(match), strings.ToLower(*f.term))
	end := start + len(*f.term)

	RESULT_STYLE.Printf("[%d] %s", index, match[:start])
	HIGHLIGHT_STYLE.Print(match[start:end])
	RESULT_STYLE.Println(match[end:])
}
