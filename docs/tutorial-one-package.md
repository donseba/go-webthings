# One package in your own app

Add one of go-webthings' packages to a Go application you already have, without the rest. The bakery's kitchen keeps its orders in a small Go app of its own, apart from the website. This tutorial gives it [go-partial](https://docs.gowebthings.com/go-partial): its page comes from a layout and template files, and with [htmx](https://htmx.org) a new order or a finished one updates the list without loading the whole page again. It takes about twenty minutes and needs none of the other tutorials.

![Adding an order and finishing one, while only the list changes](https://docs.gowebthings.com/assets/tutorials/one-package/orders.webp)

## Before you start

You need Go 1.26 or newer. The app stands in for one of your own: a `net/http` server with `html/template`, as many Go applications have.

## The app as it is

Make a folder for the app and a Go module:

```sh
mkdir order-board
cd order-board
go mod init example.com/order-board
```

Create `board.go`, which keeps the orders in memory:

```go
package main

import "sync"

// Order is an order the bakery's kitchen bakes.
type Order struct {
	ID       int
	Customer string
	Item     string
	Done     bool
}

// Board keeps the orders, in memory: a restart forgets them.
type Board struct {
	mu     sync.Mutex
	orders []Order
}

// Add adds an order.
func (b *Board) Add(customer, item string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.orders = append(b.orders, Order{ID: len(b.orders) + 1, Customer: customer, Item: item})
}

// Finish marks the order with id as done.
func (b *Board) Finish(id int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for i := range b.orders {
		if b.orders[i].ID == id {
			b.orders[i].Done = true
		}
	}
}

// Orders returns a copy of the orders.
func (b *Board) Orders() []Order {
	b.mu.Lock()
	defer b.mu.Unlock()

	return append([]Order(nil), b.orders...)
}
```

and `main.go`, the app's page and its forms, as an app without go-partial has them:

```go
package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <title>Order board</title>
</head>
<body>
    <h1>Order board</h1>
    <ul>
        {{range .}}
            <li>
                {{.Customer}}: {{.Item}}
                {{if .Done}}(done){{else}}
                    <form method="post" action="/orders/{{.ID}}/done"><button>Done</button></form>
                {{end}}
            </li>
        {{end}}
    </ul>
    <form method="post" action="/orders">
        <input name="customer" placeholder="Customer" required>
        <input name="item" placeholder="Bread" required>
        <button>Add</button>
    </form>
</body>
</html>
`))

func main() {
	board := &Board{}
	board.Add("Ruth Fisher", "Walnut bread")

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if err := page.Execute(w, board.Orders()); err != nil {
			log.Println(err)
		}
	})

	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		board.Add(r.FormValue("customer"), r.FormValue("item"))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	mux.HandleFunc("POST /orders/{id}/done", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		board.Finish(id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	log.Println("serving http://127.0.0.1:8093")
	log.Fatal(http.ListenAndServe("127.0.0.1:8093", mux))
}
```

Start it:

```sh
go run .
```

Open http://127.0.0.1:8093 and add an order. It works, but every form sends the browser to a new page: the whole page loads again, to change one line of the list.

## A layout and templates

go-partial renders a page from a layout and the page's content, from template files, and can render one part of the page on its own. Move the HTML into three files. Create `templates/layout.gohtml`, the frame of every page:

```gohtml
<!doctype html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <title>Order board</title>
    <style>
        body { max-width: 36rem; margin: 3rem auto; padding: 0 1rem; font-family: system-ui, sans-serif; }
        ul { padding: 0; list-style: none; }
        li { display: flex; justify-content: space-between; align-items: center; padding: 0.6rem 0; border-bottom: 1px solid #ddd; }
        form { display: flex; gap: 0.5rem; margin: 0; }
        section > form { margin-top: 1.5rem; }
        input { flex: 1; padding: 0.4rem; }
    </style>
</head>
<body>
    {{ content }}
</body>
</html>
```

`{{ content }}` is where go-partial puts the page's content; the styles make the list a little easier on the eye. Create `templates/orders.gohtml`, the content of the page:

```gohtml
<main>
    <h1>Order board</h1>
    {{ template "list.gohtml" . }}
</main>
```

and `templates/list.gohtml`, the list with its forms, the part that changes:

```gohtml
<section id="orders">
    <ul>
        {{ range .Orders }}
            <li>
                {{ .Customer }}: {{ .Item }}
                {{ if .Done }}(done){{ else }}
                    <form method="post" action="/orders/{{ .ID }}/done"><button>Done</button></form>
                {{ end }}
            </li>
        {{ end }}
    </ul>
    <form method="post" action="/orders">
        <input name="customer" placeholder="Customer" required>
        <input name="item" placeholder="Bread" required>
        <button>Add</button>
    </form>
</section>
```

Then replace `main.go` with a version that renders the page with go-partial:

```go
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/donseba/go-partial"
	"github.com/donseba/go-partial/connector"
)

// OrdersPage is the data of the page and of its list.
type OrdersPage struct {
	Orders []Order
}

func main() {
	board := &Board{}
	board.Add("Ruth Fisher", "Walnut bread")

	log.Println("serving http://127.0.0.1:8093")
	log.Fatal(http.ListenAndServe("127.0.0.1:8093", newServer(board)))
}

// newServer returns the app's routes, with the templates in templates/.
func newServer(board *Board) http.Handler {
	root := partial.NewID("layout", "layout.gohtml").
		SetConnector(connector.NewHTMX(nil)).
		SetFileSystem(os.DirFS("templates"))

	// render writes the page, or only the part of it a request targets.
	render := func(w http.ResponseWriter, r *http.Request) {
		view := OrdersPage{Orders: board.Orders()}

		content := partial.NewID("content", "orders.gohtml").SetDot(view)
		content.With(partial.NewID("orders", "list.gohtml").SetDot(view))

		page := root.Clone()
		page.SetContent(content)

		if err := partial.Write(r.Context(), w, r, page); err != nil {
			log.Println("render:", err)
		}
	}

	// changed answers a form: htmx gets the list again, a browser without
	// it a redirect to the page.
	changed := func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("HX-Request") != "true" {
			http.Redirect(w, r, "/", http.StatusSeeOther)

			return
		}

		render(w, r)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", render)

	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		board.Add(r.FormValue("customer"), r.FormValue("item"))
		changed(w, r)
	})

	mux.HandleFunc("POST /orders/{id}/done", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		board.Finish(id)
		changed(w, r)
	})

	return mux
}
```

- `root` is the layout, set up once: its file system, and the connector, here for htmx, which tells go-partial what the browser asks for.
- For each request, `render` makes the page: a clone of the layout with the content, `orders.gohtml`, and its data, `SetDot`. `With` registers the list as a part of the content with the ID `orders`, the `id` of its `<section>`.
- `partial.Write` writes the whole page, or only the part a request asks for by its ID.
- `changed` answers the forms. Without htmx it redirects, as before; the next section uses the rest.

Add go-partial to the module, stop the app with Ctrl+C and start it again:

```sh
go get github.com/donseba/go-partial@v0.16.0
go run .
```

The page shows the same orders, now from the files in `templates/`, with the styles of the layout. go-partial reads them again for every request, so a change to a template shows when you reload the page.

## Only the list, with htmx

[htmx](https://htmx.org) is a small script that sends a form or a link itself and puts the HTML it gets back in the page. In `templates/layout.gohtml`, add it before `</head>`:

```gohtml
<script src="https://unpkg.com/htmx.org@2.0.4"></script>
```

Then tell the forms in `templates/list.gohtml` where their answer goes. Change `<form method="post" action="/orders/{{ .ID }}/done">` to `<form method="post" action="/orders/{{ .ID }}/done" hx-post="/orders/{{ .ID }}/done" hx-target="#orders" hx-swap="outerHTML">`, and change `<form method="post" action="/orders">` to `<form method="post" action="/orders" hx-post="/orders" hx-target="#orders" hx-swap="outerHTML">`.

Reload the page, add an order and finish one: only the list changes. htmx posts the form and sends two headers with it: `HX-Request`, which `changed` reads, and `HX-Target: orders`, the `id` of the element the answer goes to. go-partial finds the part with that ID and writes only the list's `<section>`, which htmx puts in place of the old one. Without JavaScript, the forms still work as before.

See the answer htmx gets, in a second terminal:

```sh
curl -i -H "HX-Request: true" -H "HX-Target: orders" http://127.0.0.1:8093/
```

It is the `<section id="orders">` alone, without the layout. Its headers include `Vary: HX-Request` and `Vary: HX-Target`, so a cache keeps the page and the list apart.

## A test

`newServer` returns an `http.Handler`, so a test can ask it what a browser and htmx get. Create `main_test.go`:

```go
package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// TestOrders checks that a browser gets the whole page, and htmx only the
// list after it adds an order.
func TestOrders(t *testing.T) {
	server := httptest.NewServer(newServer(&Board{}))
	defer server.Close()

	page := send(t, http.MethodGet, server.URL+"/", nil, nil)
	if !strings.Contains(page, "<html") || !strings.Contains(page, `<section id="orders">`) {
		t.Fatalf("the page should come whole:\n%s", page)
	}

	form := url.Values{"customer": {"Ann Lee"}, "item": {"Rye bread"}}
	htmx := http.Header{"HX-Request": {"true"}, "HX-Target": {"orders"}}

	list := send(t, http.MethodPost, server.URL+"/orders", form, htmx)
	if strings.Contains(list, "<html") || !strings.Contains(list, "Ann Lee: Rye bread") {
		t.Fatalf("htmx should get only the list, with the new order:\n%s", list)
	}
}

// send makes a request with a form and headers, and returns the answer.
func send(t *testing.T, method, address string, form url.Values, header http.Header) string {
	t.Helper()

	request, err := http.NewRequest(method, address, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}

	request.Header = header.Clone()
	if request.Header == nil {
		request.Header = http.Header{}
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}

	return string(body)
}
```

Run it:

```sh
go test ./...
```

## What you built

- A page from a layout and template files, rendered with go-partial, in an app that keeps its own routes and data.
- A part of the page that go-partial renders on its own, by its ID, when htmx asks for it.
- Forms that work with and without JavaScript.
- A test of both answers, with `httptest`.

## Next steps

- [go-partial](https://docs.gowebthings.com/go-partial) covers more of it, such as out-of-band updates of other parts of the page, flash messages and server-sent events; its showcase, `go run ./examples/showcase` in its repository, shows them working.
- [go-form](https://docs.gowebthings.com/go-form) makes the forms from Go structs, with validation, and [go-clue](https://docs.gowebthings.com/go-clue) checks the templates against the data they get, in your editor.
- [Is go-webthings for you?](choosing.md) lists the other packages, and the tutorial [Your first site](tutorial-first-site.md) starts a whole site instead.
