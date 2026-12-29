package main

import (
	"fmt"
	"github.com/gphotosuploader/gphotos-uploader-cli/v6/internal/feedback"
	"os"

	"github.com/gphotosuploader/gphotos-uploader-cli/v6/internal/cli"
)

func main() {
	gphotosCmd := cli.NewCommand()
	if err := gphotosCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error occurred: %s", err)
		os.Exit(int(feedback.ErrGeneric))
	}
	os.Exit(int(feedback.Success))
}
