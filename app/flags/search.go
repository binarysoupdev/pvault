package flags

import (
	"flag"
	"pvault/app/util"
	"strings"

	"github.com/binarysoupdev/go-extensions/errors"
	"github.com/binarysoupdev/got-style/style"
)

type SearchFlags struct {
	term *string

	highlightStyle style.Style
	resultStyle    style.Style
}

func NewSearchFlags(flags *flag.FlagSet) SearchFlags {
	return SearchFlags{
		term:           flags.String("s", "", "the search term"),
		highlightStyle: style.New(style.YELLOW, style.UNDERLINE),
		resultStyle:    style.New(style.YELLOW),
	}
}

func (f SearchFlags) Term() string {
	return *f.term
}

func (f SearchFlags) Select(v Vault) (string, error) {
	names, err := v.SearchNames(*f.term)
	if err != nil {
		return "", err
	}

	if len(names) == 0 {
		return "", errors.New("no matches found")
	}
	f.displayMatches(names)

	if len(names) == 1 {
		return names[0], nil
	}

	index := util.PromptNumber("Enter INDEX: ", 1, len(names))
	return names[index-1], nil
}

func (f SearchFlags) displayMatches(matches []string) {
	for i, match := range matches {
		f.displayMatch(match, i)
	}
}

func (f SearchFlags) displayMatch(match string, index int) {
	start := strings.Index(strings.ToLower(match), strings.ToLower(*f.term))
	end := start + len(*f.term)

	f.resultStyle.Printf("[%d] %s", index+1, match[:start])
	f.highlightStyle.Print(match[start:end])
	f.resultStyle.Println(match[end:])
}
