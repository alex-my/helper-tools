package action

import (
	"fmt"
	"io"
	"os"
)

func PWD(out io.Writer) error {
	pwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get current directory: %w", err)
	}
	_, err = fmt.Fprintln(out, pwd)
	return err
}
