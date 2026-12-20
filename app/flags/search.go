package flags

import (
	"flag"
	"pvault/app/flow/prompt"
	"strings"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

var RESULT_STYLE = style.New(style.YELLOW)
var HIGHLIGHT_STYLE = style.New(style.YELLOW, style.UNDERLINE)

type SearchFlag struct {
	term *string
}

func NewSearchFlag(flags *flag.FlagSet) SearchFlag {
	return SearchFlag{
		term: flags.String("s", "", "the search term"),
	}
}

func (f SearchFlag) Display(v Vault) error {
	names, err := v.SearchNames(*f.term)
	if err != nil {
		return err
	}

	f.displayMatches(names)
	return nil
}

func (f SearchFlag) Select(v Vault) (string, error) {
	names, err := v.SearchNames(*f.term)
	if err != nil {
		return "", err
	}

	if len(names) == 0 {
		return "", errors.New("no matches found")
	}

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

func (f SearchFlag) displayMatches(matches []string) {
	for i, match := range matches {
		f.displayMatch(match, i)
	}
}

func (f SearchFlag) displayMatch(match string, index int) {
	start := strings.Index(strings.ToLower(match), strings.ToLower(*f.term))
	end := start + len(*f.term)

	RESULT_STYLE.Printf("[%d] %s", index, match[:start])
	HIGHLIGHT_STYLE.Print(match[start:end])
	RESULT_STYLE.Println(match[end:])
}
