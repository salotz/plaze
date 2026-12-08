package play

import (
	"os"
	"strconv"
	"strings"
)

// ExpandContext is the substitution environment for a play body.
type ExpandContext struct {
	Args  []string
	CWD   string
	Stdin string
}

// Expand replaces $ARGUMENTS, $1..$N, $CWD, $PLAY, $STDIN in the body.
func Expand(p Play, ctx ExpandContext) string {
	s := p.Body
	args := ctx.Args
	joined := strings.Join(args, " ")
	replacer := strings.NewReplacer(
		"$ARGUMENTS", joined,
		"${ARGUMENTS}", joined,
		"$CWD", ctx.CWD,
		"${CWD}", ctx.CWD,
		"$PLAY", p.FQ(),
		"${PLAY}", p.FQ(),
		"$STDIN", ctx.Stdin,
		"${STDIN}", ctx.Stdin,
	)
	s = replacer.Replace(s)
	for i := 1; i <= 9; i++ {
		val := ""
		if i-1 < len(args) {
			val = args[i-1]
		}
		key := "$" + strconv.Itoa(i)
		s = strings.ReplaceAll(s, key, val)
	}
	return s
}

// DefaultCWD returns the process working directory, or "." on error.
func DefaultCWD() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}
