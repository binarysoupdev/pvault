package version

import (
	"pvault/build"

	"github.com/binarysoupdev/got-style/style"
)

const VERSION = "3.0.0-beta1"

func Print() {
	style.New(style.BOLD, style.UNDERLINE).Printf("%s @v%s\n", build.AppName(), VERSION)
}
