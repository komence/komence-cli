package cli

import (
	"flag"
	"io"
	"slices"
	"strings"
)

// command is one thing a person can type.
type command struct {
	// path is `<resource> <verb>`, in the words of the API, or one word.
	path string
	// arguments shows what follows; "" when nothing does.
	arguments string
	summary   string
	// needs are the flags without which it does nothing, takes the other ones.
	needs, takes []string
	detail       string
	run          func(a *app, arguments []string) error
}

// commands is in the order of the help. A function, since the help reads it too.
func commands() []command {
	return slices.Concat(accountCommands(), structureCommands(), fieldCommands(), recordCommands(), otherCommands())
}

// find reads the command, one or two words, and gives back what follows.
func find(args []string) (command, []string, error) {
	all := commands()
	if len(args) == 0 {
		args = []string{"help"}
	}
	first := strings.TrimLeft(args[0], "-")
	if first != args[0] && (first == "version" || first == "help" || first == "h") {
		args = append([]string{map[bool]string{true: "version", false: "help"}[first == "version"]}, args[1:]...)
	}
	for size := min(2, len(args)); size > 0; size-- {
		path := strings.Join(args[:size], " ")
		if i := slices.IndexFunc(all, func(c command) bool { return c.path == path }); i >= 0 {
			return all[i], args[size:], nil
		}
	}
	return command{}, nil, unknown(all, args)
}

func unknown(all []command, args []string) error {
	var verbs []string
	for _, c := range all {
		if verb, ok := strings.CutPrefix(c.path, args[0]+" "); ok {
			verbs = append(verbs, verb)
		}
	}
	if len(verbs) == 0 {
		return usageError("%q is not a command", args[0])
	}
	return usageError("`%s` is followed by one of: %s", args[0], strings.Join(verbs, ", "))
}

func (a *app) flagsOf(c command) *flag.FlagSet {
	set := flag.NewFlagSet(c.path, flag.ContinueOnError)
	set.SetOutput(io.Discard)
	for _, name := range slices.Concat(c.needs, c.takes, []string{"json"}) {
		known[name].define(set, name, &a.flags)
	}
	return set
}

// parse reads the flags, wherever they are, and gives what is not one.
func (a *app) parse(c command, args []string) ([]string, error) {
	set := a.flagsOf(c)
	var arguments []string
	for len(args) > 0 {
		if err := set.Parse(args); err != nil {
			return nil, usageError("%v", err)
		}
		rest := set.Args()
		if used := len(args) - len(rest); used > 0 && args[used-1] == "--" {
			arguments = append(arguments, rest...)
			break
		}
		if len(rest) == 0 {
			break
		}
		arguments, args = append(arguments, rest[0]), rest[1:]
	}
	return arguments, a.checkUsage(c, set, arguments)
}

func (a *app) checkUsage(c command, set *flag.FlagSet, arguments []string) error {
	given := map[string]bool{}
	set.Visit(func(f *flag.Flag) { given[f.Name] = true })
	for _, name := range c.needs {
		if !given[name] {
			return usageError("`komence %s` needs --%s", c.path, name)
		}
	}
	isMany := strings.Contains(c.arguments, "...")
	isOptional := c.arguments == "" || strings.HasPrefix(c.arguments, "[")
	expected := len(strings.Fields(c.arguments))
	if len(arguments) < expected && !isOptional || len(arguments) > expected && !isMany {
		return usageError("usage: %s", c.usage())
	}
	return nil
}

func (c command) usage() string {
	parts := []string{"komence", c.path}
	if c.arguments != "" {
		parts = append(parts, c.arguments)
	}
	for _, name := range c.needs {
		parts = append(parts, "--"+name+" "+known[name].value)
	}
	if len(c.takes) > 0 {
		parts = append(parts, "[flags]")
	}
	return strings.Join(parts, " ")
}
