package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/fernandezvara/kli"
)

func main() {
	cfg := kli.New()
	cfg.SetName("app")

	cfg.Command("read").
		ShortHelp("Print a file: app read [--number] <file>").
		AllowArgs().
		Func(read).
		Config(func(cc *kli.CommandConfig) {
			cc.Define("NUMBER").Bool().Flag("n").Flag("number").Description("Number the lines")
		})

	err := cfg.Execute(os.Args)
	if err != nil && !kli.IsReported(err) {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(kli.ExitCode(err))
}

func read(ctx *kli.CommandContext) error {
	// AllowArgs accepts any number of arguments: the command checks the count
	args := ctx.Positional()
	if len(args) != 1 {
		return kli.Exit(kli.ExitUsage, errors.New("usage: app read [--number] <file>"))
	}

	number, err := kli.Get[bool](ctx, "NUMBER")
	if err != nil {
		return err
	}

	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		prefix := ""
		if number {
			prefix = fmt.Sprintf("%4d  ", line)
		}
		if _, err := fmt.Fprintln(ctx.Stdout(), prefix+scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}
