# Two languages

Give the bakery's site a Dutch version next to the English one, with its own addresses, a language switch and the theme's texts in Dutch. It builds on the tutorial [Working together](tutorial-together.md) and takes about twenty-five minutes.

![The bakery's home page in Dutch, with the language switch at the top right](https://docs.gowebthings.com/assets/tutorials/languages/home-nl.png)

## Before you start

You need the site of the tutorial [Working together](tutorial-together.md), with `task dev` running in its folder `corner-bakery`, and you signed in to the admin as `admin@example.test`.

## Add Dutch

Every address of the site starts with its language, such as `/en/news`. A second language gets addresses of its own.

In the admin, open **Site settings**. On the card **General**, tick **Nederlands (nl)** under **Languages** and choose **Save**. Keep **English** as the **Default language**: the address `/` keeps leading to the English home page.

The card **Texts per language** now has a tab **Nederlands**, with **Missing translation**. Open it, enter the **Site title** `Corner Bakery` and the **Tagline** `Vers brood uit de buurt, sinds 1952`, and choose **Save**.

## The home page in Dutch

Open http://127.0.0.1:8092/nl/: it is "not found". Every page of a language hangs below the home page, so the Dutch site starts once the home page has a Dutch title.

In the admin, open **Pages** and then **Home**. The editor has a tab per language; choose **Nederlands**. Enter the **Title** `Welkom` and, under **Content**:

> Welkom bij Corner Bakery. Elke ochtend bakken we brood, broodjes en taart, met meel van een molen verderop aan de rivier.

Then choose **Save draft** and **Publish this revision**. A revision holds every language, so publishing it publishes the English and the Dutch home page together. Reload http://127.0.0.1:8092/nl/.

![The Dutch address not found, translating the home page in the admin, and the Dutch home page](https://docs.gowebthings.com/assets/tutorials/languages/home.webp)

## The other pages

The Dutch menu is still empty: a page shows in a language once it is translated there. Translate the pages the same way, each in its **Nederlands** tab, with **Save draft** and **Publish this revision**:

| Page | Dutch title |
| --- | --- |
| About us | `Over ons` |
| News | `Nieuws` |
| Workshops | `Workshops` |

The **Web address** is made from the title, so Over ons is at `/nl/over-ons` and Nieuws at `/nl/nieuws`. Give About us a few lines of Dutch content too; the News and Workshops pages show their module and need only a title.

## The news and the workshop

Module items are translated in the same tabs. Open **News**, choose `Our sourdough is back` and its tab **Nederlands**. Enter the **Title** `Ons zuurdesem is terug`, the **Summary** `Het zuurdesem waar we om bekend staan, borrelt weer.` and a few lines of **Content**, then **Save draft** and **Publish this revision**.

Open **Agenda**, choose `Sourdough for beginners` and its tab **Nederlands**. Enter the **Title** `Zuurdesem voor beginners`, the **Summary** `Drie uur kneden, vouwen en bakken, en een brood om mee naar huis te nemen.` and the **Location** `Corner Bakery, achterin`, then **Save draft**.

Since [Working together](tutorial-together.md), the agenda asks for a review, also of your own changes. Choose **Submit for review**; then, under **Review this revision**, tick **Publish this revision now** and choose **Approve**.

The Dutch workshops page lists the sourdough workshop, with its date in Dutch, such as "zaterdag 26 december 2026". Croissants from scratch is not there: it has no Dutch translation, so the Dutch site leaves it out until it has one.

## A language switch

Visitors need a way to the other language. The layout gets `.Languages`: every language the site has, each with the address of the same page in that language. In `templates/bakery/layout.gohtml`, add the language switch at the end of the masthead, before `</header>`:

```gohtml
<nav class="languages" aria-label="Language">
    {{range .Languages}}
        <a href="{{.URL}}" hreflang="{{.Locale}}" lang="{{.Locale}}"{{if .Active}} aria-current="true"{{end}}>{{.Locale}}</a>
    {{end}}
</nav>
```

and add to the end of `templates/bakery/assets/site.css`:

```css
.masthead {
    position: relative;
}

.languages {
    position: absolute;
    top: 1rem;
    right: 1.25rem;
    display: flex;
    gap: 0.75rem;
}

.languages a {
    color: var(--muted);
    font-size: 0.8rem;
    letter-spacing: 0.08em;
    text-decoration: none;
    text-transform: uppercase;
}

.languages a[aria-current="true"] {
    color: var(--accent);
    font-weight: 700;
}
```

Reload a page and choose **NL**: the switch leads to the same page in Dutch, such as from `/en/news` to `/nl/nieuws`. On a news post or a workshop, it leads to that post or workshop in the other language.

## The theme's own texts

The Dutch pages still say "Fresh from the oven" and "Open Tuesday to Saturday, 7:00 to 16:00": those texts are written in the templates, not in the admin. Templates translate them with `tl localizer`, which looks a text up in the page's language.

In `templates/bakery/page.gohtml`, change `<h2>Fresh from the oven</h2>` to `<h2>{{tl localizer "Fresh from the oven"}}</h2>`.

In `templates/bakery/layout.gohtml`, change `· Open Tuesday to Saturday, 7:00 to 16:00` to `· {{tl localizer "Open Tuesday to Saturday, 7:00 to 16:00"}}`.

The translations are in `translations/`, a `.po` file per language. The starter's `nl.po` already translates the texts of its own templates and of the modules' forms, such as the sign-up form. Add the bakery's two to the end of `translations/nl.po`:

```text
msgid "Fresh from the oven"
msgstr "Vers uit de oven"

msgid "Open Tuesday to Saturday, 7:00 to 16:00"
msgstr "Open van dinsdag tot zaterdag, van 7:00 tot 16:00"
```

The site reads the translations when it starts. Stop `task dev` with Ctrl+C and start it again:

```sh
task dev
```

The Dutch home page now says "Vers uit de oven", and the English one still "Fresh from the oven": a text without a translation shows as written. The workshop's page needs no work of yours: its date and the sign-up form are in Dutch already.

The newsletter box at the bottom still has the title "Newsletter": that text belongs to the module, which keeps its texts per language under **Newsletter** › **Texts**.

![The sourdough workshop on the Dutch site, with its date and the sign-up form in Dutch](https://docs.gowebthings.com/assets/tutorials/languages/workshop-nl.png)

## What you built

- Every language has addresses of its own, and a page shows in a language once it is translated there.
- A revision holds every language: publishing it publishes all its translations.
- The layout's `.Languages` links to the same page in every language.
- Texts in templates are translated with `tl localizer` and a `.po` file per language; dates follow the page's language by themselves.

## Next steps

- The tutorial [Visitors and e-mail](tutorial-visitors.md) lets visitors write to the bakery, comment and subscribe, and sends real e-mail on your own computer.
- [Languages](languages.md) describes the languages in full, such as `task translations`, which collects every text of the templates for a translation program such as Poedit, and the names of months and days for other languages.
- [Search and SEO](search-and-seo.md) covers the links between the languages that search engines read.
