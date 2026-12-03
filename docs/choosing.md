# Is go-webthings for you?

go-webthings fits one kind of project well: a website that editors keep up to date, built and run by Go developers. This page helps you decide before you start, and shows the two ways in: a whole site, or one of the packages it is built on in an application of your own.

## A good fit

- A website that other people keep up to date: pages, news, an agenda, forms and sign-ups, in one language or several, with an admin for editors.
- HTML rendered on the server with Go templates, and [htmx](htmx.md) where a part of a page updates in place.
- A single binary that you deploy yourself: on SQLite with nothing else to run, or on PostgreSQL or MySQL.
- The site's code in your own repository: its configuration, its list of modules and its templates.

## Not a good fit

- **An API or a single-page app.** go-webthings renders HTML on the server. Its [Content API](api.md) is read-only, for apps that show the published content. For a service, choose a router or a toolkit made for services.
- **A hosted website builder.** There is nothing to sign up for: you build the site with Go and run it yourself.
- **Visitor accounts, a shop or a forum.** Visitors can comment, sign up for events and subscribe to the newsletter without an account, but accounts for visitors, a shop and a forum are not part of go-webthings.
- **Background work.** There are no job queues or workflows. Modules send their e-mail themselves; anything else runs next to the site, in code of your own.

[Introduction](introduction.md) lists what go-webthings runs and what your site brings.

## Two ways in

### Start a site

Copy the starter, a complete website with two themes, and follow the tutorial [Your first site](tutorial-first-site.md). It takes about twenty minutes, from an empty folder to a site with its own name, design, pages and news. [Getting started](getting-started.md) covers the same ground as a reference.

### Use one package in your own application

go-webthings is built on packages that work on their own in any `net/http` application, without the admin or the database:

| Package | What it does |
| --- | --- |
| [go-router](https://docs.gowebthings.com/go-router) | Routing with named routes, groups, middleware and hosts |
| [go-partial](https://docs.gowebthings.com/go-partial) | Rendering pages and htmx fragments from Go templates |
| [go-form](https://docs.gowebthings.com/go-form) | HTML forms from Go structs, with validation and CSRF protection |
| [go-translator](https://docs.gowebthings.com/go-translator) | Translations from `.po` files, with plurals and contexts |
| [go-importmap](https://docs.gowebthings.com/go-importmap) | JavaScript packages through an import map, without a build step |
| [go-clue](https://docs.gowebthings.com/go-clue) | Checks of your templates against the data they get, in your editor |

Add one where it helps and keep the rest of your application as it is. The tutorial [One package in your own app](tutorial-one-package.md) does so with go-partial and htmx, in a small `net/http` app.

## See it first

[The demo](https://demo.gowebthings.com) is a finished site: the website of a made-up ceramics studio. Its admin opens with a read-only account of your own, so you can see every screen without changing anything.

## Its status

go-webthings is young. Its versions start with 0, so a new minor version may change the API; the release notes say what changed. The starter requires a released version, so a site only changes when you update it.
