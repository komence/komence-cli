package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/settings"
)

func otherCommands() []command {
	return []command{
		{path: "config list", summary: "Show the settings of this computer", run: (*app).listConfig},
		{path: "config set", arguments: "api-url <address>", summary: "Use another address of the API", run: (*app).setConfig},
		{path: "config unset", arguments: "api-url", summary: "Go back to the usual address", run: (*app).unsetConfig},
		{path: "version", summary: "Print the version", run: (*app).version},
		{path: "help", arguments: "[<command>...]", summary: "Explain a command", run: (*app).explainCommand},
	}
}

func (a *app) version([]string) error {
	if a.flags.json {
		return a.printValue(map[string]string{"version": Version, "contract": api.ContractVersion})
	}
	_, err := fmt.Fprintf(a.Out, "komence %s (API contract %s)\n", Version, api.ContractVersion)
	return err
}

func (a *app) listConfig([]string) error {
	if err := a.locate(); err != nil {
		return err
	}
	file, err := settings.Read(a.folder)
	if err != nil {
		return err
	}
	kept := a.keptIn(file.Store).Store.Name()
	if a.flags.json {
		return a.printValue(map[string]string{"apiUrl": a.base.String(), "folder": a.folder, "store": kept})
	}
	return a.printRows([]string{"SETTING", "VALUE"}, [][]string{
		{"api-url", a.base.String()}, {"folder", a.folder}, {"access kept in", kept},
	})
}

func (a *app) setConfig(arguments []string) error { return a.changeAddress(arguments[0], arguments[1]) }

func (a *app) unsetConfig(arguments []string) error { return a.changeAddress(arguments[0], "") }

func (a *app) changeAddress(name, address string) error {
	if name != "api-url" {
		return usageError("the only setting is api-url")
	}
	folder, err := settings.Folder(a.Getenv)
	if err != nil {
		return err
	}
	file, err := settings.Read(folder)
	if err != nil {
		return err
	}
	if address != "" {
		read, err := settings.ParseAddress(address)
		if err != nil {
			return usageError("%v", err)
		}
		address = read.String()
	}
	file.APIURL = address
	return settings.Write(folder, file)
}

// isHelp finds --help anywhere, but in the value of nothing: `--` ends the search.
func (a *app) isHelp(_ command, rest []string) bool {
	for _, argument := range rest {
		if argument == "--" {
			return false
		}
		if argument == "--help" || argument == "-help" || argument == "-h" {
			return true
		}
	}
	return false
}

func (a *app) explainCommand(words []string) error {
	path := strings.Join(words, " ")
	for _, c := range commands() {
		if c.path == path && path != "" {
			return a.help(c)
		}
	}
	a.printCommands(path)
	return nil
}

func (a *app) printCommands(resource string) {
	fmt.Fprint(a.Out, "The Komence command line.\n\nUsage: komence <resource> <verb> [id] [flags]\n\n")
	table := tabwriter.NewWriter(a.Out, 0, 0, 2, ' ', 0)
	for _, c := range commands() {
		if resource == "" || strings.HasPrefix(c.path, resource+" ") {
			fmt.Fprintf(table, "  %s\t%s\n", c.path, c.summary)
		}
	}
	table.Flush()
	fmt.Fprint(a.Out, "\n`komence help <command>` explains one. Every command takes --json.\n\n", environmentHelp, "\n", exitHelp)
}

const environmentHelp = `Environment:
  KOMENCE_TOKEN       a personal token, for scripts and CI: it replaces the sign-in
  KOMENCE_API_URL     another address of the API
  KOMENCE_CONFIG_DIR  another folder for the settings
`

func (a *app) help(c command) error {
	if c.path == "help" {
		return a.explainCommand(nil)
	}
	fmt.Fprintf(a.Out, "%s\n\nUsage: %s\n", c.summary, c.usage())
	if c.detail != "" {
		fmt.Fprintf(a.Out, "\n%s\n", c.detail)
	}
	fmt.Fprint(a.Out, "\nFlags:\n")
	table := tabwriter.NewWriter(a.Out, 0, 0, 2, ' ', 0)
	for _, name := range append(append(append([]string{}, c.needs...), c.takes...), "json") {
		fmt.Fprintf(table, "  --%s %s\t%s\n", name, known[name].value, known[name].help)
	}
	return table.Flush()
}
