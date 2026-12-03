# Visitors and e-mail

Let visitors write to the bakery, comment on its news and sign up for its newsletter, and see every e-mail the site sends arrive in an inbox on your own computer. It builds on the tutorial [Two languages](tutorial-languages.md) and takes about thirty minutes.

![Mailpit's inbox with the bakery's e-mails: a test, a message from the contact form, a comment, a confirmation and a newsletter](https://docs.gowebthings.com/assets/tutorials/visitors/inbox.png)

## Before you start

You need the site of the tutorial [Two languages](tutorial-languages.md), with `task dev` running in its folder `corner-bakery`, and you signed in to the admin as `admin@example.test`.

You also need [Mailpit](https://mailpit.axllent.org), a mail server for your own computer: it accepts every e-mail, sends none of them on, and shows them in the browser. Install it as [its site](https://mailpit.axllent.org/docs/install/) describes, such as with `brew install mailpit` on a Mac.

## Mail that arrives

So far the site wrote its e-mail to the log, in the terminal where `task dev` runs. Open a second terminal and start Mailpit there:

```sh
mailpit
```

Mailpit takes e-mail on port 1025 and shows it at http://127.0.0.1:8025.

The starter's `main.go` sends e-mail through the mail server in the variable `WEBTHINGS_SMTP_HOST`, and writes it to the log while that is empty. In the terminal of `task dev`, stop the site with Ctrl+C, point it to Mailpit and start it again:

```sh
export WEBTHINGS_SMTP_HOST=127.0.0.1
export WEBTHINGS_SMTP_PORT=1025
export WEBTHINGS_SMTP_FROM="Corner Bakery <hello@corner-bakery.test>"
task dev
```

`WEBTHINGS_SMTP_FROM` is the sender the e-mails show. The variables stay set in this terminal, so every `task dev` there sends its e-mail to Mailpit. A site online gets a real mail server the same way, with `WEBTHINGS_SMTP_USERNAME` and `WEBTHINGS_SMTP_PASSWORD` as well; see [Configuration](configuration.md#the-starters-environment-variables).

Open http://127.0.0.1:8092/admin/site/guide/mail, the step **E-mail** of the setup guide from the first tutorial. It now says that the site sends e-mail with `SMTP 127.0.0.1:1025`. Choose **Send a test e-mail to admin@example.test** and open Mailpit: the e-mail "Test e-mail from Corner Bakery" is there.

## A contact form

Contact forms come from the module **Forms**, which the starter does not use yet. Modules are Go code, so a new one goes in `main.go`. Add its package to the imports at the top, below the one of the events module:

```go
"github.com/donseba/go-webthings/modules/forms"
```

and the module to the list in `siteModules`, below the newsletter:

```go
forms.Module("contact", "Contact").Group("Visitors"),
```

`contact` is the key of this form, in its addresses and template names, and `Contact` its name in the admin, where `Group` places it under **Visitors**, next to the comments and the newsletter.

The site reads Go code when it starts. Stop `task dev` with Ctrl+C and start it again:

```sh
task dev
```

The start warns that the bakery's theme has no template for the form yet, and names the command that writes one. It warns for the starter's other themes too:

```text
WARN missing template theme=bakery template=contact/form.gohtml or=forms/form.gohtml generate="task templates -- contact"
```

Open one more terminal, go to the folder `corner-bakery`, and write the bakery's templates for the form:

```sh
WEBTHINGS_THEME=bakery task templates -- contact
```

It writes `templates/bakery/contact/form.gohtml`, the page of the form, and `templates/bakery/mail/contact/notify.gohtml`, the e-mail about each message, as starting points to change. The page shows the form with `form_render`: every field with its label, what the visitor entered and the errors, a hidden trap for spam robots and the button. In `templates/bakery/contact/form.gohtml`, change `<main id="content">` to `<main id="content" class="page">`, for the bakery's page layout.

In the admin, open **Contact** under **Visitors** and choose **New form**. Enter the **Title** `Write to the bakery` and the **Introduction** `A question about an order, a cake for a birthday or a workshop? Write to us.` Under **Fields**, enter one field per line, with its name, type and label, and a placeholder if you like; a `*` after the name makes it required:

```text
name* | text | Name
email* | email | E-mail | you@example.com
message* | textarea | Message
```

Enter the **Success message** `Thank you for writing. We answer within two days, usually sooner.` and the **Notification e-mail** `hello@corner-bakery.test`, then choose **Save** and **Publish**.

The setup guide of the first tutorial made a page **Contact**, still a draft. Open **Pages** and then **Contact**, choose **Contact** under **Shows on this page**, then **Save draft** and **Publish this revision**.

![The contact page in the bakery's theme](https://docs.gowebthings.com/assets/tutorials/visitors/contact.png)

Now be a visitor. Open http://127.0.0.1:8092/en/contact, enter the **Name** `Ruth Fisher`, the **E-mail** `ruth@example.test` and the **Message** `Do you bake a gluten-free loaf? I would like to order one for Saturday.`, and choose **Send**. The page thanks Ruth, and Mailpit has an e-mail "Write to the bakery" to `hello@corner-bakery.test`, with her answers and a link to the message in the admin. Replying to it answers Ruth: the e-mail has her address as the address to reply to.

In the admin, **Contact** › **Submissions** lists her message. **Archive** marks it as handled.

## Comments below the news

The starter has the module **Comments** already; the bakery's theme does not show it yet. In `templates/bakery/news/post.gohtml`, add the comments before `</main>`:

```gohtml
{{commentThread "comments" .ID}}
```

`commentThread` shows the approved comments on a post, with their replies, and a form for a new one. `.ID` is the post's, so every post has a conversation of its own.

In the admin, open **Comments** and **Settings**. **Approve messages before they are shown** is on: a new comment waits for you. Enter the **Notification address** `hello@corner-bakery.test` and choose **Save**.

As a visitor, open the post Our sourdough is back. Below it, enter the **Name** `Ruth Fisher` and the **Message** `Finally! Saturday mornings were not the same without it.`, then choose **Post comment**. The page says that comments are shown after approval, and Mailpit has an e-mail "Comments: Ruth Fisher".

In the admin, **Comments** lists the comment under **Pending**. **Approve** shows it on the site; choose **Reply** instead, enter the **Reply** `So were ours. See you on Saturday, Ruth!` and choose **Send reply**. A reply approves the comment it answers, and shows at once, signed with the site's name.

![A visitor's comment waiting for approval, the reply in the admin, and both below the post](https://docs.gowebthings.com/assets/tutorials/visitors/comment.webp)

The Dutch version of the post shows the same conversation, with the form in Dutch: the starter's `nl.po` translates it.

## The newsletter

The box at the bottom of every page, since [Your own design](tutorial-own-design.md), is the sign-up form of the newsletter module. In the admin, open **Newsletter**, then **Texts** and **New texts**. Enter the **Title** `Fresh from the bakery` and the **Introduction** `Once a month: new bread, the workshops and news from the bakery.`, keep the **Mailing footer**, and choose **Save** and **Publish**. The box now has this title; its tab **Nederlands** holds the Dutch texts the same way.

As a visitor, enter `ruth@example.test` in the box and choose **Subscribe**. The box asks Ruth to check her inbox: Mailpit has an e-mail "Please confirm your subscription" with a link. Only who can read the e-mail can confirm the address, so nobody gets the newsletter for someone else.

![The confirmation e-mail in Mailpit](https://docs.gowebthings.com/assets/tutorials/visitors/confirmation.png)

Open the link: the site says that the subscription is confirmed, and **Newsletter** in the admin lists Ruth as confirmed.

Now write to the subscribers. Open **Newsletter**, then **Mailings** and **New mailing**. Enter the **Subject** `Croissants, from scratch`, choose **English (en)** as **Language** and write the **Message** `Our new workshop teaches you to laminate, shape and bake croissants. Sign up on the workshops page.` Choose **Save**: the mailing shows a preview and how many confirmed subscribers it reaches. Choose **Send to subscribers** and confirm. It goes out in the background; Mailpit soon has it, ending with the footer and Ruth's own link to unsubscribe.

![The newsletter in Mailpit, with the link to unsubscribe](https://docs.gowebthings.com/assets/tutorials/visitors/mailing.png)

## Against spam

The site keeps the robots out without anything for you to do:

- Every form of these modules has a hidden field that people never see and robots fill in. A post with it is answered as if it worked, and stored nowhere.
- Each visitor may send the contact form 10 times in 10 minutes, comment 5 times in 10 minutes and sign up 20 times an hour; posts from other websites are refused.
- Comments wait for approval as long as **Approve messages before they are shown** is on, and the site stores no visitor's IP address with them.

## What you built

- Mailpit catches the site's e-mail on your own computer; the starter's `WEBTHINGS_SMTP_` variables point the site to a mail server.
- A module is added in `main.go`, and `task templates` writes starting points for its templates.
- A contact form, built in the admin, with an inbox and an e-mail for each message.
- Comments below the news, which wait for your approval, and your reply.
- A newsletter whose subscribers confirm their address, and a mailing with a link to unsubscribe.

## Next steps

- The tutorial [A module of your own](tutorial-own-module.md) writes the bakery's own module, with a table, an admin, a template function and a test.
- [E-mail](mail.md) covers the senders, the e-mails' templates and their languages.
- [Visitor forms](visitor-forms.md) explains how the forms check what visitors send.
- The modules' own pages, [Forms](../modules/forms/README.md), [Comments](../modules/comments/README.md) and [Newsletter](../modules/newsletter/README.md), describe everything they can do, such as a guestbook or importing subscribers.
