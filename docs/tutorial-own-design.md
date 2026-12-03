# Your own design

Give Corner Bakery a design of its own: a theme in a folder of its own, with a layout, templates for its pages and news, a stylesheet, a logo, and settings that editors change in the admin. It builds on the first tutorial, [Your first site](tutorial-first-site.md), and takes about half an hour.

![Corner Bakery in its own theme, with its logo, menu and the latest news](https://docs.gowebthings.com/assets/tutorials/own-design/finished.png)

## Before you start

You need the site of the tutorial [Your first site](tutorial-first-site.md), in its folder `corner-bakery`. If `task dev` still runs, stop it with Ctrl+C: the new theme needs a fresh start.

## A theme of your own

A theme is a folder in `templates/`. What a theme does not have itself, it takes from `default/`, so a new theme can start almost empty and grow one file at a time. Make the folders of the bakery's theme:

```sh
mkdir -p templates/bakery/assets templates/bakery/partials templates/bakery/news
```

Create `templates/bakery/theme.json`:

```json
{
  "title": "Corner Bakery",
  "description": "Warm paper, a crust-coloured accent and room for the bread.",
  "settings": [
    {"name": "accent", "label": "Accent colour", "type": "color", "default": "#9a4a1f", "css": "--accent"},
    {"name": "headings", "label": "Headings", "type": "select", "options": ["serif", "sans"], "default": "serif"}
  ]
}
```

The title and description are what the admin shows. The settings are what editors may change there: `accent` becomes the CSS custom property `--accent`, and the layout below writes `headings` on the page as an attribute. [Themes](themes.md) lists every kind of setting.

The site reads its themes when it starts, so start it again:

```sh
task dev
```

In the admin, open **Theme**. Next to Default and Editorial, there is **Corner Bakery**. Choose **Use this theme** and confirm. The site looks plain again: the theme has no templates yet, so every page comes from `default/`.

## The layout

The layout is the frame around every page: the head, the header with the menu, and the footer. Create `templates/bakery/layout.gohtml`:

```gohtml
{{/* @dot github.com/donseba/go-webthings/frontend.View */}}
<!doctype html>
<html lang="{{.Locale}}" data-headings="{{.Theme.Values.headings}}">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    {{slot "head"}}
    {{styles "webthings.css" "site.css"}}
</head>
<body>
    <header class="masthead">
        <a class="brand" href="{{.Site.HomeURL}}">
            {{with .Site.LogoURL}}<img src="{{.}}" alt="" width="72" height="72">{{end}}
            <span>{{.Site.Name}}</span>
        </a>
        {{with .Site.Tagline}}<p class="tagline">{{.}}</p>{{end}}

        <nav class="menu" aria-label="Menu">
            {{range .Menu}}
                <a href="{{.URL}}"{{if .Active}} aria-current="page"{{end}}>{{.Title}}</a>
            {{end}}
        </nav>
    </header>

    {{with .Editor}}<p class="edit"><a href="{{.EditURL}}">Edit this page</a></p>{{end}}

    {{content}}

    <footer class="footer">
        <p><strong>{{.Site.Name}}</strong> · Open Tuesday to Saturday, 7:00 to 16:00</p>
        {{if ne .Module "newsletter"}}{{newsletterForm "newsletter"}}{{end}}
    </footer>
</body>
</html>
```

- The `@dot` line names the data of the template, `frontend.View`, for editors that check templates, such as [go-clue](https://docs.gowebthings.com/go-clue).
- `{{slot "head"}}` writes the page's title, description and the other tags in `<head>`; `{{styles}}` links the stylesheets, the theme's settings last, so the accent an editor chooses wins.
- `.Site` holds the site settings, `.Menu` the pages of the menu, and `.Editor` the edit link for signed-in editors. `{{content}}` places the page itself.
- `{{newsletterForm "newsletter"}}` is the newsletter module's sign-up form, as in the starter's other themes.

Reload the site: no restart this time, because `task dev` reads the templates on every request.

## The stylesheet

A theme's `assets/` folder is served at `/theme/<theme>/`. Create `templates/bakery/assets/site.css`:

```css
/* Corner Bakery: warm paper, a crust-coloured accent and room for the
   bread. --accent is the colour editors choose under Theme; this one is
   its fallback. */
:root {
    --accent: #9a4a1f;
    --paper: #fbf6ee;
    --ink: #2b211a;
    --muted: #75655a;
    --line: #e6d9c7;
}

body {
    margin: 0;
    background: var(--paper);
    color: var(--ink);
    font: 1.0625rem/1.65 system-ui, sans-serif;
    /* The colour of the components, such as the newsletter form. */
    --wt-accent: var(--accent);
}

a {
    color: var(--accent);
}

h1, h2, h3, .brand span {
    font-family: Georgia, "Iowan Old Style", serif;
    line-height: 1.2;
}

[data-headings="sans"] :is(h1, h2, h3, .brand span) {
    font-family: system-ui, sans-serif;
}

.masthead {
    padding: 2.5rem 1.25rem 0;
    border-bottom: 4px double var(--line);
    text-align: center;
}

.brand {
    display: inline-flex;
    align-items: center;
    gap: 0.9rem;
    color: var(--ink);
    font-size: 2.6rem;
    font-weight: 700;
    text-decoration: none;
}

.tagline {
    margin: 0.4rem 0 0;
    color: var(--muted);
    font-style: italic;
}

.menu {
    display: flex;
    justify-content: center;
    gap: 1.5rem;
    padding: 1.25rem 0;
}

.menu a {
    color: var(--ink);
    font-size: 0.85rem;
    letter-spacing: 0.08em;
    text-decoration: none;
    text-transform: uppercase;
}

.menu a[aria-current="page"],
.menu a:hover {
    border-bottom: 2px solid var(--accent);
    color: var(--accent);
}

.edit {
    max-width: 44rem;
    margin: 1rem auto 0;
    padding: 0 1.25rem;
    font-size: 0.85rem;
    text-align: right;
}

.page {
    max-width: 44rem;
    margin: 0 auto;
    padding: 2.5rem 1.25rem 3rem;
}

.page h1 {
    margin: 0 0 1rem;
    font-size: 2.4rem;
}

.latest {
    margin-top: 2.5rem;
}

.latest h2 {
    padding-bottom: 0.5rem;
    border-bottom: 1px solid var(--line);
    color: var(--accent);
    font-size: 1rem;
    letter-spacing: 0.08em;
    text-transform: uppercase;
}

.card {
    padding: 1rem 0;
    border-bottom: 1px solid var(--line);
}

.card h3 {
    margin: 0.25rem 0;
    font-size: 1.35rem;
}

.card h3 a {
    color: var(--ink);
    text-decoration: none;
}

.card h3 a:hover {
    color: var(--accent);
}

.card p,
.lead {
    margin: 0;
    color: var(--muted);
}

time,
.kicker {
    color: var(--muted);
    font-size: 0.8rem;
    letter-spacing: 0.06em;
    text-transform: uppercase;
}

.lead {
    margin: 0.5rem 0 1.5rem;
    font-size: 1.2rem;
}

.footer {
    padding: 2rem 1.25rem 3rem;
    border-top: 4px double var(--line);
    color: var(--muted);
    text-align: center;
}

.footer form {
    max-width: 28rem;
    margin: 1.5rem auto 0;
    text-align: left;
}
```

Reload the site: it has the bakery's colours, its name in large serif letters and the menu below it.

## Pages and news

The layout is the frame; each page in it comes from a content template. A post appears on the home page and on the news page, so its card is a partial, a template that other templates include. Create `templates/bakery/partials/card.gohtml`:

```gohtml
{{/* @dot github.com/donseba/go-webthings/modules/publishing.Post */}}
<article class="card">
    {{if not .Date.IsZero}}<time datetime="{{.Date.Format "2006-01-02"}}">{{date .Date "long"}}</time>{{end}}
    <h3><a href="{{.URL}}">{{.Title}}</a></h3>
    {{with .Excerpt}}<p>{{.}}</p>{{end}}
</article>
```

Create `templates/bakery/page.gohtml`, which shows every page of the page tree, and on the home page the three newest posts:

```gohtml
{{/* @dot github.com/donseba/go-webthings/frontend.Page */}}
<main id="content" class="page">
    <h1>{{.Title}}</h1>
    {{.Body}}

    {{if .IsHome}}
        {{with posts "news" 3}}
            <section class="latest">
                <h2>Fresh from the oven</h2>
                {{range .}}{{template "partials/card.gohtml" .}}{{end}}
            </section>
        {{end}}
    {{end}}
</main>
```

A module's screens live in a folder named after its instance key: `news/` for the News module of `main.go`. Create `templates/bakery/news/list.gohtml`, the news page:

```gohtml
{{/* @dot github.com/donseba/go-webthings/modules/publishing.ListView */}}
<main id="content" class="page">
    <h1>{{.Title}}</h1>
    {{range .Posts}}
        {{template "partials/card.gohtml" .}}
    {{else}}
        <p>No news yet: the oven is still warming up.</p>
    {{end}}
</main>
```

and `templates/bakery/news/post.gohtml`, the page of one post:

```gohtml
{{/* @dot github.com/donseba/go-webthings/modules/publishing.Post */}}
<main id="content" class="page">
    <p class="kicker"><a href="{{moduleURL "news"}}">News</a></p>
    <h1>{{.Title}}</h1>
    {{if not .Date.IsZero}}<time datetime="{{.Date.Format "2006-01-02"}}">{{date .Date "long"}}</time>{{end}}
    {{with .Excerpt}}<p class="lead">{{.}}</p>{{end}}
    {{.Body}}
</main>
```

Open the news page, http://127.0.0.1:8092/en/news, and the post. The search page and the "not found" page still come from `default/`, until the theme has its own `search.gohtml` and `404.gohtml`. [Templates](templates.md) lists which template gets which data.

![The news page in the bakery's theme](https://docs.gowebthings.com/assets/tutorials/own-design/news.png)

## A logo

Download [the bakery's logo](https://docs.gowebthings.com/assets/tutorials/own-design/corner-bakery-logo.png). In the admin, open **Media**, choose the file under **File**, then **Upload**. Open **Site settings**, choose the logo under **Logo**, in the General card, and **Save**. The layout shows it next to the name, with `{{with .Site.LogoURL}}`.

## Settings for editors

The theme's settings are now in the admin. Open **Theme**: below the themes is **Settings of Corner Bakery**. Choose another **Accent colour**, such as a dark green, set **Headings** to `sans`, then **Save**, and reload the site.

![The site before, the accent colour and the headings changed in the admin, and the site after](https://docs.gowebthings.com/assets/tutorials/own-design/settings.webp)

The accent reaches the stylesheet as `--accent`, from a small stylesheet of the settings that `{{styles}}` links last. The headings reach it as the `data-headings` attribute on `<html>`, which a rule in `site.css` follows. Neither needs a `style` attribute, so the theme also works under a strict Content-Security-Policy. Then set them back to the bakery's own, **Accent colour** `#9a4a1f` and **Headings** `serif`, as the next tutorials show it.

## When a template is wrong

Make a mistake on purpose. In `templates/bakery/layout.gohtml`, change `<span>{{.Site.Name}}</span>` to `<span>{{.Site.Nmae}}</span>` and reload the site.

![The error page of development mode, with the template and the line of the mistake](https://docs.gowebthings.com/assets/tutorials/own-design/error.png)

In development mode the page shows the error, with the template and its line. Visitors of a site in production get the theme's error page instead, without the details. Change it back to `{{.Site.Name}}` and reload. Had you restarted the site with the mistake, it would not have started: the start checks every template of every theme, and lists each problem with its file and line.

## What you built

- A theme is a folder: `theme.json`, `layout.gohtml`, a template for the pages, a folder per module instance, partials, and `assets/`.
- Whatever a theme lacks comes from `default/`, so a theme can grow one file at a time.
- Settings reach the stylesheet as a custom property or as an attribute, and editors change them under **Theme**.

## Next steps

- The tutorial [An agenda with sign-ups](tutorial-agenda.md) adds workshops that visitors sign up for.
- [Templates](templates.md) lists the data of every template, and [Template functions](template-functions.md) the functions, such as `posts` and `date`.
- [Themes](themes.md) covers assets, regions and components; [Theme checklist](theme-checklist.md) lists what a complete theme needs.
- [HTMX](htmx.md) makes links swap only the content of the page, as the Editorial theme does.
