package main

import (
	"flag"
	"fmt"
	"io"
)

type options struct {
	port, dataDir    string
	browser, version bool
}

const commands = `Usage: daraja-local [flags]      start the emulator
       daraja-local quit        stop the one that is running
       daraja-local update      replace this binary with the latest release
       daraja-local uninstall   remove Daraja Local, and your projects if you say so

Flags:
`

func defineFlags(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.port, "port", "", "port to listen on; overrides DARAJA_LOCAL_PORT (default: first free from 7060)")
	fs.StringVar(&o.dataDir, "data-dir", "", "where projects and the request log are kept; overrides DARAJA_LOCAL_DATA_DIR (default ~/.daraja-local)")
	fs.BoolVar(&o.browser, "browser", true, "open the dashboard in your browser when it starts")
	fs.BoolVar(&o.version, "version", false, "print the version and exit")
}

// parseFlags reads the flags for starting the emulator; ok is false when it should exit with code.
func parseFlags(args []string, out io.Writer) (o options, code int, ok bool) {
	fs := flag.NewFlagSet("daraja-local", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.Usage = func() {
		fmt.Fprint(out, commands)
		fs.PrintDefaults()
	}
	defineFlags(fs, &o)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return o, 0, false
		}
		return o, 2, false
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(out, "daraja-local: unexpected %q\n\n", fs.Arg(0))
		fs.Usage()
		return o, 2, false
	}
	return o, 0, true
}
