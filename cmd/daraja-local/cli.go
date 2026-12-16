package main

import (
	"flag"
	"fmt"
	"io"
)

type options struct {
	port, dataDir, host string
	tlsCert, tlsKey     string
	browser, version    bool
	expose              bool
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
	fs.StringVar(&o.host, "host", "", "interface to listen on; anything but loopback needs -expose (default 127.0.0.1)")
	fs.BoolVar(&o.expose, "expose", false, "allow -host to be reachable from other machines: apps use HTTP or HTTPS, the dashboard HTTPS with a new link each run")
	fs.StringVar(&o.tlsCert, "tls-cert", "", "serve HTTPS with this certificate (PEM) instead of one made for -expose")
	fs.StringVar(&o.tlsKey, "tls-key", "", "the private key (PEM) for -tls-cert")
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
