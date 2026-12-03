# A module of your own

Write the bakery's own module, "Today's bread": a bread for every day of the week, kept in the admin, stored in a table of its own, shown on the home page and checked by a test. It builds on the tutorial [Visitors and e-mail](tutorial-visitors.md), takes about forty minutes, and needs a little Go: structs, functions and methods.

![Today's bread on the bakery's home page](https://docs.gowebthings.com/assets/tutorials/own-module/home.png)

## Before you start

You need the site of the tutorial [Visitors and e-mail](tutorial-visitors.md), with `task dev` running in its folder `corner-bakery`, and you signed in to the admin as `admin@example.test`. Mailpit may run or not: this module sends no e-mail.

## What a module is

A module is a Go package with a function, usually `Module`, that returns a `webthings.Module`: its name, its tables and a function `Setup`, which builds what the module adds to the site when it starts. Here that is a section in the admin and a template function for the home page. The modules you used so far, such as News, Comments and Forms, are made the same way; yours lives in the site's own folder, in a package `bread`.

## A table

A module keeps its content in tables of its own, which the site creates from schema files when it starts. Create `bread/schema/20261204090000_init.sqlite.sql`:

```sql
CREATE TABLE bakery_bread (
    id         TEXT PRIMARY KEY,
    instance   TEXT NOT NULL,
    published  BOOLEAN NOT NULL DEFAULT FALSE,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    created_by TEXT,
    updated_at TIMESTAMP NOT NULL,
    updated_by TEXT,
    deleted_at TIMESTAMP,
    deleted_by TEXT,
    day        INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX bakery_bread_instance ON bakery_bread (instance, position);

CREATE TABLE bakery_bread_translation (
    item_id     TEXT NOT NULL REFERENCES bakery_bread (id) ON DELETE CASCADE,
    locale      TEXT NOT NULL,
    name        TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (item_id, locale)
);
```

`bakery_bread` has a row per bread, with what every language shares: the `day` it is baked, from 1 for Monday to 7 for Sunday. Its other columns are the ones go-webthings fills itself: the module's instance, whether the bread is published, its place in the list, and who made, changed and deleted it, and when. `bakery_bread_translation` has the bread's `name` and `description` in each language. The tables of go-webthings start with `wt_`, so the bakery's start with `bakery_`.

The file's name starts with a date and time, its version: a later change of the tables gets a file with a newer one. The site runs on SQLite, but a module may also run on PostgreSQL and MySQL, and every version needs a file for each. Create `bread/schema/20261204090000_init.postgres.sql`:

```sql
CREATE TABLE bakery_bread (
    id         UUID PRIMARY KEY,
    instance   VARCHAR(64) NOT NULL,
    published  BOOLEAN NOT NULL DEFAULT FALSE,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    created_by UUID,
    updated_at TIMESTAMPTZ NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMPTZ,
    deleted_by UUID,
    day        INTEGER NOT NULL DEFAULT 1
);

CREATE INDEX bakery_bread_instance ON bakery_bread (instance, position);

CREATE TABLE bakery_bread_translation (
    item_id     UUID NOT NULL REFERENCES bakery_bread (id) ON DELETE CASCADE,
    locale      VARCHAR(35) NOT NULL,
    name        VARCHAR(100) NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (item_id, locale)
);
```

and `bread/schema/20261204090000_init.mysql.sql`:

```sql
CREATE TABLE bakery_bread (
    id         VARCHAR(36) PRIMARY KEY,
    instance   VARCHAR(64) NOT NULL,
    published  BOOLEAN NOT NULL DEFAULT FALSE,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME(6) NOT NULL,
    created_by VARCHAR(36) NULL,
    updated_at DATETIME(6) NOT NULL,
    updated_by VARCHAR(36) NULL,
    deleted_at DATETIME(6) NULL,
    deleted_by VARCHAR(36) NULL,
    day        INTEGER NOT NULL DEFAULT 1,
    INDEX bakery_bread_instance (instance, position)
) ENGINE=InnoDB;

CREATE TABLE bakery_bread_translation (
    item_id     VARCHAR(36) NOT NULL,
    locale      VARCHAR(35) NOT NULL,
    name        VARCHAR(100) NOT NULL DEFAULT '',
    description TEXT NOT NULL,
    PRIMARY KEY (item_id, locale),
    FOREIGN KEY (item_id) REFERENCES bakery_bread (id) ON DELETE CASCADE
) ENGINE=InnoDB;
```

## The bread in Go

Package `content` of go-webthings reads and writes the tables: drafts and publishing, the order, the languages and the trash. The module describes a bread to it with two structs, whose `db` tags name the columns. Create `bread/bread.go`, with the package, its imports and the bread:

```go
// Package bread is the bakery's own module: a bread for every day of the
// week, kept in the admin, and today's bread on the website.
package bread

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"time"

	webthings "github.com/donseba/go-webthings"
	"github.com/donseba/go-webthings/admin"
	"github.com/donseba/go-webthings/admin/editor"
	"github.com/donseba/go-webthings/content"
	"github.com/donseba/go-webthings/frontend"
	"github.com/donseba/go-webthings/site"

	"github.com/donseba/go-form/v2"
)

// Fields are what every language of a bread shares: the day it is baked,
// from 1 (Monday) to 7 (Sunday).
type Fields struct {
	Day int `db:"day"`
}

// Text is a bread in one language.
type Text struct {
	Name        string `db:"name"`
	Description string `db:"description"`
}

// Item is a bread as the database keeps it.
type Item = content.Item[Fields, Text]

var errDay = errors.New("bread_invalid_day")

func spec() content.Spec[Fields, Text] {
	return content.Spec[Fields, Text]{
		Table: "bakery_bread",
		Complete: func(text Text) bool {
			return text.Name != ""
		},
		Check: func(fields Fields, translations []content.Translation[Text]) error {
			if fields.Day < 1 || fields.Day > 7 {
				return errDay
			}

			for _, translation := range translations {
				if content.TooLong(100, translation.Text.Name) || content.TooLong(500, translation.Text.Description) {
					return content.ErrTooLong
				}
			}

			return nil
		},
	}
}
```

`spec` tells `content` the table and two rules: `Complete` says when a language of a bread can be shown, here once it has a name, and `Check` runs before every save and refuses a day that does not exist or a text that is too long.

## Today's bread

Now the module's service: what the rest of the site asks of it. Add to the end of `bread/bread.go`:

```go
// Bread is a bread as templates see it.
type Bread struct {
	Name        string
	Description string
}

// Service is one instance of the module.
type Service struct {
	key   string
	items *content.Collection[Fields, Text]
	site  *site.Service
}

// Of returns the instance with key from a started app, or nil.
func Of(app *webthings.App, key string) *Service {
	service, _ := app.Service(key).(*Service)

	return service
}

// On returns the published breads of the weekday of day that have a name in
// locale.
func (s *Service) On(ctx context.Context, locale string, day time.Time) ([]Bread, error) {
	items, err := s.items.ListPublished(ctx, s.key, locale)
	if err != nil {
		return nil, err
	}

	var breads []Bread

	for _, item := range items {
		if item.Fields.Day != weekday(day) {
			continue
		}

		text, _ := item.Text(locale)
		breads = append(breads, Bread{Name: text.Name, Description: text.Description})
	}

	return breads, nil
}

// Today returns today's breads, today in the site's timezone.
func (s *Service) Today(ctx context.Context, locale string) ([]Bread, error) {
	snapshot, err := s.site.Snapshot(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().In(snapshot.Settings().Location())

	return s.On(ctx, locale, now)
}

// weekday numbers the day of t from 1 (Monday) to 7 (Sunday).
func weekday(t time.Time) int {
	if t.Weekday() == time.Sunday {
		return 7
	}

	return int(t.Weekday())
}
```

`ListPublished` returns the published breads with a name in a language, in their order. `On` keeps those of one day of the week, and `Today` asks it for today, in the timezone you chose in the setup guide.

## The admin

Package `admin/editor` makes a whole section of the admin for content like this: a list with a tab per language, a form per language, publishing, moving in the order and the trash. The module gives it a form for one language and two functions between the form and the bread. Add to the end of `bread/bread.go`:

```go
// breadInput is the editor's form for one language of a bread.
type breadInput struct {
	Name        string                 `form:"input,text" label:"Name"        required:"true" maxLength:"100"`
	Day         form.SortedSelect[int] `form:"dropdown"   label:"Day"         required:"true"`
	Description string                 `form:"textarea"   label:"Description"                 maxLength:"500"`
}

// days are the days of the week for the form, Monday first.
func days(selected int) form.SortedSelect[int] {
	var options []form.Option[int]

	for day := 1; day <= 7; day++ {
		options = append(options, form.Option[int]{Value: day, Label: time.Weekday(day % 7).String()})
	}

	return form.NewOrderedSelect(options...).Selected(selected)
}

func section(env webthings.Env, service *Service) admin.Section {
	return editor.New(editor.Config[Fields, Text, breadInput]{
		ID:       env.Key,
		Title:    env.Title,
		Icon:     "sun",
		NewLabel: "New bread",
		Store:    service.items.In(env.Key),
		Locales:  env.Locales,
		Label: func(text Text) string {
			return text.Name
		},
		Notes: func(_ context.Context, items []Item, _ string) map[string]string {
			notes := make(map[string]string, len(items))

			for _, item := range items {
				notes[item.ID] = time.Weekday(item.Fields.Day % 7).String()
			}

			return notes
		},
		Form: func(_ context.Context, item Item, locale string) (breadInput, error) {
			text, _ := item.Text(locale)

			return breadInput{Name: text.Name, Day: days(item.Fields.Day), Description: text.Description}, nil
		},
		Apply: func(_ context.Context, in breadInput, draft *content.Draft[Fields, Text], locale string) error {
			draft.Fields = Fields{Day: in.Day.Get()}
			draft.Translations = content.SetText(draft.Translations, locale, Text{
				Name:        in.Name,
				Description: in.Description,
			})

			return nil
		},
		Issue: func(err error) string {
			if errors.Is(err, errDay) {
				return "Choose the day the bread is baked."
			}

			return ""
		},
	})
}
```

The tags of `breadInput` are [go-form](https://github.com/donseba/go-form)'s: the kind of field, its label and its limits, which go-form checks before anything is saved. `Form` fills the form from a bread, `Apply` writes the form into the bread, `Notes` shows the day next to each bread in the list, and `Issue` turns `errDay` into a message for the editor.

## The module

Last, the function `Module` and the parts. Add to the end of `bread/bread.go`:

```go
//go:embed schema/*.sql
var schemaFiles embed.FS

// Module adds the breads of the week. key names the instance; title is what
// editors see in the admin.
func Module(key, title string) webthings.Module {
	schema, _ := fs.Sub(schemaFiles, "schema")

	return webthings.Module{
		Type:   "bread",
		Key:    key,
		Title:  title,
		Schema: schema,
		Setup:  setup,
		Funcs: template.FuncMap{
			"todaysBread": today,
		},
	}
}

func setup(env webthings.Env) (webthings.Parts, error) {
	breadSpec := spec()
	breadSpec.Changed = env.Changed

	items, err := content.NewCollection(env.DB, breadSpec)
	if err != nil {
		return webthings.Parts{}, err
	}

	service := &Service{key: env.Key, items: items, site: env.Site}

	return webthings.Parts{
		Admin:   []admin.Section{section(env, service)},
		Service: service,
	}, nil
}

// today returns today's breads in the page's language, for
// {{range todaysBread "bread"}} in a template.
func today(ctx context.Context, key string) []Bread {
	service, ok := frontend.ServiceOf[*Service](ctx, key)
	if !ok {
		return nil
	}

	breads, err := service.Today(ctx, frontend.Locale(ctx))
	if err != nil {
		slog.ErrorContext(ctx, "template todaysBread", "module", key, "error", err)
	}

	return breads
}
```

`//go:embed` puts the schema files in the program, and `Schema` hands them to the site, which runs them once. `Setup` runs when the site starts: it opens the table, and returns the admin section and the service. `Changed` tells the site's page cache that a bread changed, so a published bread shows at once. `todaysBread` is the template function: templates call it with the key of the instance, and it asks the service for today's breads in the page's language.

## Add it to the site

In `main.go`, add the package to the imports, below the others:

```go
"example.com/corner-bakery/bread"
```

and the module to the list in `siteModules`, below the blog:

```go
bread.Module("bread", "Bread").Group("Content"),
```

`example.com/corner-bakery` is the site's module path, from the first tutorial, so its folder `bread` is the package `example.com/corner-bakery/bread`. Stop `task dev` with Ctrl+C and start it again; the start creates the tables:

```sh
task dev
```

The admin now has **Bread** under **Content**, with the list, the form, publishing and the trash that `editor` made.

![The form of a bread in the admin](https://docs.gowebthings.com/assets/tutorials/own-module/form.png)

## On the home page

In `templates/bakery/page.gohtml`, add today's bread to the home page, after `{{if .IsHome}}`:

```gohtml
{{with todaysBread "bread"}}
    <section class="latest">
        <h2>{{tl localizer "Today's bread"}}</h2>
        {{range .}}
            <article class="card">
                <h3>{{.Name}}</h3>
                <p>{{.Description}}</p>
            </article>
        {{end}}
    </section>
{{end}}
```

It uses the classes of the latest news, so it needs no new CSS. Without a bread for today, `with` leaves the section out.

In the admin, open **Bread** and choose **New bread**. Enter the **Name** `Walnut bread`, choose today as **Day**, so it shows at once, and enter the **Description** `Rye and wheat, with a handful of walnuts in every loaf.` Then choose **Save** and **Publish**, and open the home page.

![The home page without today's bread, the bread in the admin, and the home page with it](https://docs.gowebthings.com/assets/tutorials/own-module/bread.webp)

The page cache of a site online keeps a page for a minute, so the next day's bread shows within a minute after midnight. On the Dutch home page the bread shows once it has a Dutch name, in its tab **Nederlands**; `translations/nl.po` translates "Today's bread" as in [Two languages](tutorial-languages.md).

## A test

Package `sitetest` starts a whole site with a module in a test, on a database of its own, signed in to the admin, and drives the admin as a browser does. Create `bread/bread_test.go`:

```go
package bread_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/donseba/go-webthings/sitetest"

	"example.com/corner-bakery/bread"
)

// TestOn writes two breads in the admin and checks that a Tuesday gets the
// bread of Tuesday only.
func TestOn(t *testing.T) {
	s := sitetest.Start(t, bread.Module("bread", "Bread"))

	for _, loaf := range []struct{ name, day string }{
		{"Rye bread", "2"},
		{"Spelt bread", "3"},
	} {
		edit := s.Submit(s.App.AdminURL("admin.bread.new", url.Values{"locale": {"en"}}), url.Values{
			"Name": {loaf.name},
			"Day":  {loaf.day},
		})
		s.Publish(edit + "?locale=en")
	}

	tuesday := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)

	breads, err := bread.Of(s.App, "bread").On(t.Context(), "en", tuesday)
	if err != nil {
		t.Fatal(err)
	}

	if len(breads) != 1 || breads[0].Name != "Rye bread" {
		t.Errorf("on a Tuesday got %v, want only the rye bread", breads)
	}
}
```

`Submit` sends the admin's form for a new bread, as **Save** does, and returns the address of the bread; `Publish` publishes it. The test asks for the breads of a Tuesday, a fixed date, so it gives the same answer on any day. Run the site's tests in a second terminal, in `corner-bakery`:

```sh
task test
```

It runs the starter's own test of the templates too, and ends with `ok` for each package. Change `"2"` to `"4"` in the test and run it again: it fails, because the rye bread is no longer baked on Tuesday. Change it back.

## What you built

- A module is a Go package with a function `Module`; `Setup` builds its parts when the site starts.
- Schema files create the module's tables, with a file for each database.
- `content` keeps the breads, with drafts, publishing, languages and the trash; `editor` makes their admin from a form struct.
- A template function brings the module's content to any template.
- `sitetest` tests the module in a whole site.

## Next steps

- The tutorial [Put it online](tutorial-online.md) puts the bakery's site on a server of its own, with HTTPS and backups.
- [Writing a module](writing-a-module.md) explains every part of a module, with a module for links.
- [The admin of a module](module-admin.md) covers screens of a module's own and the permissions.
- [Caching and testing a module](module-caching-and-testing.md) covers the page cache and more of `sitetest`.
