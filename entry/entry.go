package entry

import (
	"app/constants"
	"fmt"
	"io"
)

func Entry(out io.Writer, program string) {
	Version(out)
	fmt.Fprintf(out, "Use `%s help` to display commands.\n", program)
}

func Version(out io.Writer) {
	fmt.Fprintf(out, "%s v%s\n", constants.Name, constants.Version)
}
