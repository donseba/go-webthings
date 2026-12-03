# Tutorial: your first site

Build the website of a bakery, from an empty folder to a site with its own name, design, pages and news. It takes about twenty minutes, and you need no knowledge of go-webthings beforehand.

![The finished site: Corner Bakery, with its menu, home page and news](https://docs.gowebthings.com/assets/tutorials/first-site/finished.png)

## Before you start

You need:

- Go 1.27 or newer.
- [Task](https://taskfile.dev), which runs the starter's commands.

No database server and no C compiler: the site keeps its data in SQLite, in a folder of its own.

## Copy the starter

The starter is a complete website to build on: a Go program with its configuration and its modules, and two themes. Copy it into a new folder, `corner-bakery`:

```sh
go run golang.org/x/tools/cmd/gonew@latest github.com/donseba/go-webthings-clone example.com/corner-bakery
cd corner-bakery
```

[gonew](https://pkg.go.dev/golang.org/x/tools/cmd/gonew) copies the starter and gives its Go module your own path, here `example.com/corner-bakery`. For a site you keep, use a path of your own, such as `github.com/you/corner-bakery`.

![Copying the starter with gonew and starting it with task dev](https://docs.gowebthings.com/assets/tutorials/first-site/terminal.gif)

## Start the site

```sh
WEBTHINGS_ADMIN_LANGUAGE=en task dev
```

The first start downloads go-webthings and its libraries, creates the database in `var/`, publishes an empty home page and creates an administrator account: `admin@example.test` with the password `change-me-please`. Those are for your own computer only; a real site gets its own.

`task dev` is the development mode: the site reads the templates again on every request, so a change shows when you reload the page. The starter's admin speaks Dutch unless you ask for another language, which `WEBTHINGS_ADMIN_LANGUAGE=en` does.

Open http://127.0.0.1:8092/. The site uses the starter's `default` theme: plain HTML that shows every field of its data, on purpose without a design, for you to build on. It is still in Dutch, the starter's first language; the setup below changes that.

![The new site in the plain default theme](https://docs.gowebthings.com/assets/tutorials/first-site/start.png)

## Set up the site

Open http://127.0.0.1:8092/admin/ and sign in with `admin@example.test` and `change-me-please`. The dashboard says the setup is not finished. Choose **Continue setup**: a guide of five steps, each of which saves at once.

1. **Site.** Choose **English** as the default language, untick **Nederlands** and choose your timezone, then **Save languages**. Enter the site title `Corner Bakery` and the tagline `Fresh bread from the neighbourhood since 1952`, then **Save and continue**.
2. **Theme.** Under **Editorial**, choose **Use this theme** and confirm. Editorial is the starter's finished design. Set **Accent colour** to **forest**, choose **Save colours and settings**, then **Save and continue**. A logo can wait.
3. **E-mail.** Choose **Send a test e-mail**. The site has no mail server yet, so it writes the message to the log, in the terminal where `task dev` runs:

   ```text
   INFO mail not sent (no sender configured) to=admin@example.test subject="Test e-mail from Corner Bakery" …
   ```

   Then choose **Next step**.
4. **Pages.** Tick only **News**, **About us** and **Contact**, then **Create the ticked pages**. The News page is published at once; About us and Contact are drafts for you to write. Choose **Next step**.
5. **Security.** Set **Content-Security-Policy** to **Report only**, then **Save and continue**, and **Finish setup**.

![The Theme step of the setup guide, with Editorial chosen](https://docs.gowebthings.com/assets/tutorials/first-site/setup-theme.png)

Open the site again: it has its name, its tagline, the Editorial design and a menu with News.

## Write the home page

In the admin, open **Pages** and then **Home**. Under **Content**, write a few lines, for example:

> Welcome to Corner Bakery. We bake bread, buns and cakes every morning, with flour from a mill down the river.

Choose **Save draft**. The text is now a draft: visitors still see the previous version. Choose **Publish this revision** to put it on the site. Do the same for **About us**, with a few lines about the bakery.

![Writing the home page and publishing it](https://docs.gowebthings.com/assets/tutorials/first-site/home-editor.webp)

Every save keeps a revision, so an earlier version can come back. [Editing and publishing](editing.md) covers drafts, revisions and scheduled publishing.

## Post the news

Open **News** in the admin and choose **New post**. Enter the title `Our sourdough is back`, a short **Summary** and a few lines of **Content**, then **Save draft** and **Publish this revision**.

Open http://127.0.0.1:8092/en/news: the post is there, with its own page.

![The news page with the first post](https://docs.gowebthings.com/assets/tutorials/first-site/news.png)

News is a module: `main.go` lists the modules of the site in `siteModules`, and the setup guide put the News module on a page of its own. [Using modules](modules.md) shows how to add others, such as the agenda.

## Change a template

Everything visitors see comes from the templates of the active theme, here `templates/editorial/`. Add the opening hours to the footer of every page. Open `templates/editorial/layout.gohtml`, find the site's name in the footer:

```gohtml
<p class="colophon__name">{{.Site.Name}}</p>
```

and add a line below it:

```gohtml
<p class="colophon__name">{{.Site.Name}}</p>
<p>Open Tuesday to Saturday, 7:00 to 16:00</p>
```

Save the file and reload the site: the footer shows the opening hours, without a restart, because `task dev` reads the templates on every request.

![The footer with the opening hours](https://docs.gowebthings.com/assets/tutorials/first-site/footer.png)

## What you built

- A website that is a small Go program: `main.go` holds its configuration and modules, `templates/` its two themes.
- Its content, settings and accounts are in the SQLite database in `var/`, which the admin manages. Delete `var/` to start again from an empty site.
- `task dev` while you work on templates; `task run` serves the site as it would in production.

## Next steps

- [Getting started](getting-started.md) explains the starter in more detail.
- [Themes](themes.md) and [Templates](templates.md) cover the design, and [Using modules](modules.md) the modules.
- [Deployment](deployment.md) puts the site online.
