package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const appName = "sakiko"

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	global := flag.NewFlagSet(appName, flag.ContinueOnError)
	global.SetOutput(stderr)
	configFlag := global.String("config", "", "watchlist config path")

	if err := global.Parse(args); err != nil {
		return 2
	}

	remaining := global.Args()
	if len(remaining) == 0 {
		printUsage(stdout)
		return 0
	}

	configPath, err := resolveConfigPath(*configFlag)
	if err != nil {
		fmt.Fprintf(stderr, "config path: %v\n", err)
		return 1
	}

	cmd := remaining[0]
	cmdArgs := remaining[1:]

	switch cmd {
	case "add":
		return cmdAdd(cmdArgs, configPath, stdout, stderr)
	case "remove", "rm":
		return cmdRemove(cmdArgs, configPath, stdout, stderr)
	case "list", "ls":
		return cmdList(ctx, configPath, stdout, stderr)
	case "quote", "q":
		return cmdQuote(ctx, cmdArgs, stdout, stderr)
	case "watch", "w":
		return cmdWatch(ctx, cmdArgs, configPath, stdout, stderr)
	case "path":
		fmt.Fprintln(stdout, configPath)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", cmd)
		printUsage(stderr)
		return 2
	}
}

func cmdAdd(args []string, configPath string, stdout, stderr io.Writer) int {
	opts, positionals, err := parseAddArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "add: %v\n", err)
		printAddUsage(stderr)
		return 2
	}
	if len(positionals) == 0 {
		printAddUsage(stderr)
		return 2
	}

	symbol, err := NormalizeSymbol(positionals[0])
	if err != nil {
		fmt.Fprintf(stderr, "add: %v\n", err)
		return 2
	}

	list, err := LoadWatchlist(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "load watchlist: %v\n", err)
		return 1
	}

	name := opts.name
	if name == "" && len(positionals) > 1 {
		name = strings.Join(positionals[1:], " ")
	}

	change := WatchItemChange{
		Symbol:      symbol,
		Name:        name,
		NameSet:     name != "",
		Above:       opts.above.value,
		AboveSet:    opts.above.set,
		Below:       opts.below.value,
		BelowSet:    opts.below.set,
		Note:        opts.note,
		NoteSet:     opts.noteSet,
		ClearAlerts: opts.clearAlerts,
	}

	added := list.Upsert(change, time.Now())
	if err := SaveWatchlist(configPath, list); err != nil {
		fmt.Fprintf(stderr, "save watchlist: %v\n", err)
		return 1
	}

	action := "updated"
	if added {
		action = "added"
	}
	fmt.Fprintf(stdout, "%s %s (%s)\n", action, DisplaySymbol(symbol), configPath)
	return 0
}

func cmdRemove(args []string, configPath string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "remove: missing symbol")
		fmt.Fprintln(stderr, "usage: sakiko remove SYMBOL [SYMBOL...]")
		return 2
	}

	list, err := LoadWatchlist(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "load watchlist: %v\n", err)
		return 1
	}

	removed := 0
	for _, raw := range args {
		symbol, err := NormalizeSymbol(raw)
		if err != nil {
			fmt.Fprintf(stderr, "remove: %v\n", err)
			return 2
		}
		if list.Remove(symbol) {
			removed++
			fmt.Fprintf(stdout, "removed %s\n", DisplaySymbol(symbol))
		} else {
			fmt.Fprintf(stdout, "not found %s\n", DisplaySymbol(symbol))
		}
	}

	if removed > 0 {
		if err := SaveWatchlist(configPath, list); err != nil {
			fmt.Fprintf(stderr, "save watchlist: %v\n", err)
			return 1
		}
	}
	return 0
}

func cmdList(ctx context.Context, configPath string, stdout, stderr io.Writer) int {
	list, err := LoadWatchlist(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "load watchlist: %v\n", err)
		return 1
	}
	if len(list.Items) == 0 {
		fmt.Fprintf(stdout, "watchlist is empty. Try: sakiko add 600519 Guizhou-Moutai --below 1300 --above 1500\n")
		return 0
	}

	provider := NewTencentProvider()
	quotes, err := provider.Fetch(ctx, list.Symbols())
	if err != nil {
		fmt.Fprintf(stderr, "fetch quotes: %v\n", err)
		return 1
	}

	PrintQuoteTable(stdout, list.Items, quotes)
	return 0
}

func cmdQuote(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "quote: missing symbol")
		fmt.Fprintln(stderr, "usage: sakiko quote SYMBOL [SYMBOL...]")
		return 2
	}

	items := make([]WatchItem, 0, len(args))
	symbols := make([]string, 0, len(args))
	for _, raw := range args {
		symbol, err := NormalizeSymbol(raw)
		if err != nil {
			fmt.Fprintf(stderr, "quote: %v\n", err)
			return 2
		}
		items = append(items, WatchItem{Symbol: symbol})
		symbols = append(symbols, symbol)
	}

	provider := NewTencentProvider()
	quotes, err := provider.Fetch(ctx, symbols)
	if err != nil {
		fmt.Fprintf(stderr, "fetch quotes: %v\n", err)
		return 1
	}

	PrintQuoteTable(stdout, items, quotes)
	return 0
}

func cmdWatch(ctx context.Context, args []string, configPath string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	interval := fs.Duration("interval", 30*time.Second, "refresh interval")
	clear := fs.Bool("clear", true, "clear screen before each refresh")
	bell := fs.Bool("bell", false, "ring terminal bell when alert is triggered")
	once := fs.Bool("once", false, "render once and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *interval < time.Second {
		fmt.Fprintln(stderr, "watch: interval must be at least 1s")
		return 2
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	provider := NewTencentProvider()
	for {
		list, err := LoadWatchlist(configPath)
		if err != nil {
			fmt.Fprintf(stderr, "load watchlist: %v\n", err)
			return 1
		}
		if len(list.Items) == 0 {
			fmt.Fprintf(stdout, "watchlist is empty. Try: sakiko add 600519 Guizhou-Moutai\n")
			return 0
		}

		quotes, err := provider.Fetch(ctx, list.Symbols())
		if err != nil {
			fmt.Fprintf(stderr, "fetch quotes: %v\n", err)
			return 1
		}

		if *clear {
			fmt.Fprint(stdout, "\033[H\033[2J")
		}
		fmt.Fprintf(stdout, "%s  refreshed: %s  interval: %s\n\n", appName, time.Now().Format("2006-01-02 15:04:05"), interval.String())
		PrintQuoteTable(stdout, list.Items, quotes)

		if *bell && HasTriggeredAlert(list.Items, quotes) {
			fmt.Fprint(stdout, "\a")
		}

		if *once {
			return 0
		}

		timer := time.NewTimer(*interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			fmt.Fprintln(stdout, "\nstopped")
			return 0
		case <-timer.C:
		}
	}
}

type addOptions struct {
	above       optionalFloat
	below       optionalFloat
	clearAlerts bool
	name        string
	note        string
	noteSet     bool
}

type optionalFloat struct {
	value float64
	set   bool
}

func parseAddArgs(args []string) (addOptions, []string, error) {
	var opts addOptions
	var positionals []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}

		switch {
		case arg == "--above" || arg == "-a":
			value, err := nextFloat(args, &i, arg)
			if err != nil {
				return opts, nil, err
			}
			opts.above = optionalFloat{value: value, set: true}
		case strings.HasPrefix(arg, "--above="):
			value, err := parseFloatFlag(strings.TrimPrefix(arg, "--above="), arg)
			if err != nil {
				return opts, nil, err
			}
			opts.above = optionalFloat{value: value, set: true}
		case arg == "--below" || arg == "-b":
			value, err := nextFloat(args, &i, arg)
			if err != nil {
				return opts, nil, err
			}
			opts.below = optionalFloat{value: value, set: true}
		case strings.HasPrefix(arg, "--below="):
			value, err := parseFloatFlag(strings.TrimPrefix(arg, "--below="), arg)
			if err != nil {
				return opts, nil, err
			}
			opts.below = optionalFloat{value: value, set: true}
		case arg == "--name" || arg == "-n":
			value, err := nextString(args, &i, arg)
			if err != nil {
				return opts, nil, err
			}
			opts.name = value
		case strings.HasPrefix(arg, "--name="):
			opts.name = strings.TrimPrefix(arg, "--name=")
		case arg == "--note":
			value, err := nextString(args, &i, arg)
			if err != nil {
				return opts, nil, err
			}
			opts.note = value
			opts.noteSet = true
		case strings.HasPrefix(arg, "--note="):
			opts.note = strings.TrimPrefix(arg, "--note=")
			opts.noteSet = true
		case arg == "--clear-alerts":
			opts.clearAlerts = true
		case strings.HasPrefix(arg, "-"):
			return opts, nil, fmt.Errorf("unknown flag %s", arg)
		default:
			positionals = append(positionals, arg)
		}
	}

	return opts, positionals, nil
}

func nextFloat(args []string, index *int, flagName string) (float64, error) {
	value, err := nextString(args, index, flagName)
	if err != nil {
		return 0, err
	}
	return parseFloatFlag(value, flagName)
}

func nextString(args []string, index *int, flagName string) (string, error) {
	*index = *index + 1
	if *index >= len(args) {
		return "", fmt.Errorf("%s needs a value", flagName)
	}
	return args[*index], nil
}

func parseFloatFlag(value, flagName string) (float64, error) {
	parsed, err := parsePositiveFloat(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", flagName, err)
	}
	return parsed, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `sakiko - command-line stock watchlist monitor

Usage:
  sakiko [--config PATH] add SYMBOL [NAME] [--below PRICE] [--above PRICE]
  sakiko [--config PATH] remove SYMBOL [SYMBOL...]
  sakiko [--config PATH] list
  sakiko quote SYMBOL [SYMBOL...]
  sakiko [--config PATH] watch [--interval 30s] [--bell]
  sakiko [--config PATH] path

Symbols:
  600519 / 600519.SH / sh600519    Shanghai A-share
  000001 / 000001.SZ / sz000001    Shenzhen A-share
  00700 / 0700.HK / hk00700        Hong Kong
  AAPL / usAAPL                    US

Examples:
  sakiko add 600519 "Guizhou Moutai" --below 1300 --above 1500
  sakiko add AAPL --below 250
  sakiko list
  sakiko watch --interval 10s --bell`)
}

func printAddUsage(w io.Writer) {
	fmt.Fprintln(w, `usage: sakiko add SYMBOL [NAME] [--below PRICE] [--above PRICE] [--note TEXT] [--clear-alerts]`)
}
