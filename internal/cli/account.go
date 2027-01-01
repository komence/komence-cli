package cli

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/komence/komence-cli/internal/api"
	"github.com/komence/komence-cli/internal/session"
)

func accountCommands() []command {
	return []command{
		{path: "login", summary: "Connect this computer to Komence", takes: []string{"device", "store"}, run: (*app).login,
			detail: "Opens your browser, where you choose what the CLI may do and in which workspaces.\nWith --device, or on a computer without a browser, you finish on any other device."},
		{path: "logout", summary: "Disconnect this computer, and end its access", run: (*app).logout},
		{path: "whoami", summary: "Say who is signed in, with which rights", run: (*app).whoami},
	}
}

func (a *app) logout([]string) error {
	if err := a.locate(); err != nil {
		return err
	}
	kept, err := a.kept()
	if err != nil {
		return err
	}
	err = kept.End(a.ctx)
	if errors.Is(err, session.ErrNone) {
		a.tell("This computer was not signed in.")
		return nil
	}
	if err != nil {
		return err
	}
	a.tell("Signed out. The access has ended, and nothing is left on this computer.")
	return nil
}

func (a *app) whoami([]string) error {
	client, err := a.client()
	if err != nil {
		return err
	}
	me, err := client.GetMe(a.ctx)
	if err != nil {
		return err
	}
	if a.flags.json {
		return a.printJSON(me.Raw)
	}
	a.flags.all = true
	found, err := a.collect(func(size int, cursor string) (json.RawMessage, error) {
		return rawOf(client.ListWorkspaces(a.ctx, api.ListWorkspacesOptions{PageSize: size, Cursor: cursor}))
	})
	if err != nil {
		return err
	}
	return printOne(a, me.Raw, a.identity(found.Data))
}

func (a *app) identity(workspaces []json.RawMessage) []column[api.Me] {
	return []column[api.Me]{
		{"Signed in as", func(me api.Me) string { return me.Name + " (" + me.Email + ")" }},
		{"Access", func(me api.Me) string {
			// The contract: an unknown scope is a read-only one.
			if me.Token.Scope == api.TokenInfoScopeReadWrite {
				return "read and write"
			}
			return "read only"
		}},
		{"Workspaces", func(me api.Me) string { return reach(me.Token.Workspaces, workspaces) }},
		{"Address", func(api.Me) string { return a.base.String() }},
	}
}

func reach(allowed json.RawMessage, workspaces []json.RawMessage) string {
	var names []string
	for _, raw := range workspaces {
		var workspace api.Workspace
		if json.Unmarshal(raw, &workspace) == nil {
			names = append(names, workspace.Name)
		}
	}
	slices.Sort(names)
	if string(allowed) == `"all"` {
		return "all of yours: " + strings.Join(names, ", ")
	}
	return "only " + strings.Join(names, ", ")
}
