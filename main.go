package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// options holds the parsed command line settings for one run.
type options struct {
	top    int
	minLen int
	unique bool
	inputs []string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run executes the CLI and returns the process exit code.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return exitUsage
	}

	counter, err := countInputs(opts, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return exitError
	}

	printReport(stdout, counter, opts)
	return exitOK
}

// parseFlags validates the command line before any file is opened.
func parseFlags(args []string, stderr io.Writer) (*options, error) {
	fs := flag.NewFlagSet("wcgo", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := &options{}
	fs.IntVar(&opts.top, "top", 10, "words to print, 0 prints every word")
	fs.IntVar(&opts.minLen, "min-len", 1, "skip words shorter than this many characters")
	fs.BoolVar(&opts.unique, "unique", false, "print the unique word count only")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: wcgo [flags] file [file...]")
		fmt.Fprintln(stderr, "use - as the file name to read standard input")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if opts.top < 0 {
		return nil, errors.New("--top must be zero or greater")
	}
	if opts.minLen < 1 {
		return nil, errors.New("--min-len must be at least 1")
	}
	opts.inputs = fs.Args()
	if len(opts.inputs) == 0 {
		return nil, errors.New("no input file given")
	}
	return opts, nil
}

// countInputs reads every named file and returns the shared tally.
func countInputs(opts *options, stdin io.Reader) (*Counter, error) {
	counter := NewCounter(opts.minLen)
	for _, name := range opts.inputs {
		if name == "-" {
			if err := CountReader(stdin, counter); err != nil {
				return nil, fmt.Errorf("stdin: %w", err)
			}
			continue
		}
		if err := countFile(name, counter); err != nil {
			return nil, err
		}
	}
	return counter, nil
}

// countFile opens one path and feeds it to the counter.
func countFile(name string, counter *Counter) error {
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := CountReader(file, counter); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// printReport writes the ranked table or the unique total.
func printReport(w io.Writer, counter *Counter, opts *options) {
	if opts.unique {
		fmt.Fprintf(w, "unique\t%d\n", counter.Unique())
		return
	}
	for i, item := range counter.Top(opts.top) {
		fmt.Fprintf(w, "%2d\t%-24s\t%d\n", i+1, item.Word, item.Count)
	}
	fmt.Fprintf(w, "\nwords\t%d\tunique\t%d\n", counter.Total(), counter.Unique())
}
