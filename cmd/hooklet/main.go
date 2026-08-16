package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Bz-Lxt/hooklet"
)

func main() {
	reg := hooklet.New()
	if err := reg.Register("upper", func(s string) (string, error) {
		return strings.ToUpper(s), nil
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	arg := ""
	if len(os.Args) > 1 {
		arg = os.Args[1]
	}
	out, err := reg.Run("upper", arg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(out)
}
