# An agenda with sign-ups

Give the bakery's workshops a page of their own, where visitors sign up for a place. It builds on the tutorials [Your first site](tutorial-first-site.md) and [Your own design](tutorial-own-design.md), and takes about twenty-five minutes.

![A workshop's page in the bakery's theme, with its date, its places and the sign-up form](https://docs.gowebthings.com/assets/tutorials/agenda/event.png)

## Before you start

You need the site of the tutorial [Your own design](tutorial-own-design.md), with `task dev` running in its folder `corner-bakery`, and the bakery's theme in use.

## The agenda and its sign-ups

The starter's `main.go` already has an agenda and sign-ups for it, in `siteModules`:

```go
events.Module("agenda", "Agenda").Group("Agenda"),
registrations.Module("signup", "Sign-ups", registrations.ForEvents("agenda")).Group("Agenda"),
```

Each line is a module instance: a key, the title editors see, and a heading of the admin's navigation. `agenda` holds events. `signup` takes sign-ups, and `ForEvents("agenda")` links it to the agenda's events, so every event can have places to sign up for. Both have a section in the admin already, under **Agenda**. [Using modules](modules.md) shows how to add others.

## A page for the workshops

A module shows on the site once a page shows it. In the admin, open **Pages** and choose **New page**. Enter the title `Workshops`, choose **Agenda** under **Shows on this page**, then **Save draft** and **Publish this revision**.

The menu now has **Workshops**. Its page lists the upcoming events: none yet.

## A workshop

Open **Agenda** in the admin and choose **New event**. Enter the title `Sourdough for beginners`, a **Start** on a Saturday a few weeks from now at 9:00 and an **End** on the same day at 12:00. As **Summary**, write `Three hours of kneading, folding and baking, and a loaf to take home.`, and as **Location** `Corner Bakery, in the back`. Then **Save draft** and **Publish this revision**.

The times are in the event's own **Timezone**, which a new event takes from the site settings.

## Open the sign-ups

Open **Sign-ups**: it lists every event of the agenda, the workshop with **Closed**. Choose it, then **Settings**. Tick **Open for registration**, set **Places** to `8` and **Price per adult** to `35.00`, then **Save**.

## The agenda in the bakery's theme

The agenda's pages come from `default/` until the bakery's theme has its own. Create `templates/bakery/agenda/list.gohtml`, the list of workshops:

```gohtml
{{/* @dot github.com/donseba/go-webthings/modules/events.ListView */}}
<main id="content" class="page">
    <h1>{{.Title}}</h1>
    {{range .Events}}
        <article class="card">
            <time datetime="{{.Start.Format "2006-01-02T15:04"}}">{{template "partials/when.gohtml" .When}}</time>
            <h3><a href="{{.URL}}">{{.Title}}</a></h3>
            {{with .Summary}}<p>{{.}}</p>{{end}}
        </article>
    {{else}}
        <p>No workshops planned yet.</p>
    {{end}}

    <p class="kicker">
        {{if .Past}}<a href="{{.UpcomingURL}}">Coming up</a>{{else}}<a href="{{.PastURL}}">Past workshops</a>{{end}}
    </p>
</main>
```

and `templates/bakery/agenda/event.gohtml`, the page of one workshop:

```gohtml
{{/* @dot github.com/donseba/go-webthings/modules/events.Event */}}
<main id="content" class="page">
    <p class="kicker"><a href="{{moduleURL "agenda"}}">Workshops</a></p>
    <h1>{{.Title}}</h1>
    <time datetime="{{.Start.Format "2006-01-02T15:04"}}">{{template "partials/when.gohtml" .When}}</time>
    {{with .Location}}<p class="lead">{{.}}</p>{{end}}
    {{.Body}}

    {{registrationForm "signup" .ID}}
</main>
```

- `partials/when.gohtml` writes when an event takes place, as "Saturday 9 January 2027 · 09:00 – 12:00". The theme does not have it, so it comes from `default/`.
- `{{registrationForm "signup" .ID}}` is the sign-up module's form for this event: the price, the places left and the fields. It shows nothing for an event without sign-ups, so every event can use the same template.

![The workshops page of the bakery](https://docs.gowebthings.com/assets/tutorials/agenda/agenda.png)

## Sign up as a visitor

Open the workshop's page in a private window, so you see it as a visitor and not as an editor. Fill in the form with your name and an address such as `ada@example.test`, keep one place, and choose **Sign up**.

![The workshop's page before, signing up, and the page after with the registration code](https://docs.gowebthings.com/assets/tutorials/agenda/signup.webp)

The page thanks you, gives a registration code such as `K7Q4-9M2X`, and now has 7 of 8 places left. The site also sent a confirmation, with the code, to the address you entered. Without a mail server it is written to the log:

```text
INFO mail not sent (no sender configured) to=ada@example.test subject="Registration K7Q4-9M2X: Sourdough for beginners" …
```

## The sign-ups in the admin

Open **Sign-ups** in the admin again. The workshop is **Open**, with one registration and one place taken. Choose it to see the registration: its code, the name and address, the places and the total, €35.00, with the payment pending.

![The workshop's registrations in the admin](https://docs.gowebthings.com/assets/tutorials/agenda/signups.png)

From here, editors change a registration's payment status, add a note or cancel it, and **Export CSV** downloads the list. Visitors cancel their own registration with their code, once the sign-ups are on a page of their own.

## What you built

- Module instances come from `main.go`; the admin places them on pages.
- An event is published like a page, with drafts and revisions.
- The sign-ups belong to the agenda's events, and their form is one line in the event's template.

## Next steps

- The tutorial [Working together](tutorial-together.md) gives the bakery a colleague, whose workshops go online once you approve them.
- [Events](https://modules.gowebthings.com/events) and [Registrations](https://modules.gowebthings.com/registrations) describe both modules in full, such as past events, places for children and the page where visitors look up their registration.
