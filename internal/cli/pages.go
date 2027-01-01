package cli

import (
	"encoding/json"
	"math"

	"github.com/komence/komence-cli/internal/api"
)

// pageSize is the largest page of the API, and what a list prints by default.
const pageSize = 100

// page is a list as the API gives it.
type page struct {
	Data       []json.RawMessage `json:"data"`
	HasMore    bool              `json:"hasMore"`
	NextCursor *string           `json:"nextCursor"`
}

// ask gets one page.
type ask func(size int, cursor string) (json.RawMessage, error)

func rawOf[T any](answer api.Answer[T], err error) (json.RawMessage, error) { return answer.Raw, err }

// limit is how many items are wanted; none with --all.
func (a *app) limit() (int, error) {
	if a.flags.limit < 0 || a.flags.all && a.flags.limit != 0 {
		return 0, usageError("--limit takes a number over 0, without --all")
	}
	if a.flags.all {
		return math.MaxInt, nil
	}
	if a.flags.limit == 0 {
		return pageSize, nil
	}
	return a.flags.limit, nil
}

// collect follows the pages until there are enough. A page can be empty and not be the last.
func (a *app) collect(get ask) (page, error) {
	all := page{Data: []json.RawMessage{}}
	limit, err := a.limit()
	if err != nil {
		return all, err
	}
	for cursor := a.flags.cursor; ; cursor = *all.NextCursor {
		var next page
		raw, err := get(min(pageSize, limit-len(all.Data)), cursor)
		if err == nil {
			err = json.Unmarshal(raw, &next)
		}
		if err != nil {
			return all, err
		}
		all = page{append(all.Data, next.Data...), next.HasMore, next.NextCursor}
		if !next.HasMore || next.NextCursor == nil || len(all.Data) >= limit {
			return all, nil
		}
	}
}

func printPages[T any](a *app, get ask, columns []column[T]) error {
	found, err := a.collect(get)
	if err != nil {
		return err
	}
	return a.printPage(found, func(items []json.RawMessage) error { return printTable(a, items, columns) })
}

func (a *app) printPage(found page, table func([]json.RawMessage) error) error {
	if a.flags.json {
		return a.printValue(found)
	}
	if len(found.Data) == 0 {
		a.tell("Nothing to show.")
		return nil
	}
	if err := table(found.Data); err != nil {
		return err
	}
	if found.HasMore {
		a.tell("There is more: use --all, or --limit with a higher number.")
	}
	return nil
}
