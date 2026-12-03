# Working together

Give the bakery a colleague. Sam writes the workshops in the admin, and they go online once you approve them. It builds on the tutorial [An agenda with sign-ups](tutorial-agenda.md) and takes about twenty minutes.

![The admin's dashboard, with a workshop waiting for your review](https://docs.gowebthings.com/assets/tutorials/together/attention.png)

## Before you start

You need the site of the tutorial [An agenda with sign-ups](tutorial-agenda.md), with `task dev` running in its folder `corner-bakery`. Sign in to the admin as `admin@example.test`: that account is an administrator, and administrators may do everything.

## A group for the bakers

Editors get their rights from groups. Open **Groups** in the admin, enter the **Group name** `Bakers` under **New group** and choose **Add group**.

The group opens with its matrix of rights: a row for every section of the admin, and a column for every action. In the row **Agenda**, tick **Create** and **Edit**, then choose **Save**. **Read** is ticked with them, as every right starts with seeing the section.

![The group Bakers, which may read, create and edit in the agenda](https://docs.gowebthings.com/assets/tutorials/together/group.png)

Without **Publish**, the bakers write drafts that someone else puts online. Without **Review**, they cannot approve them either.

## An account for Sam

Open **Accounts**. Under **New account**, enter the **Email** `sam@example.test`, the **Name** `Sam Miller` and a **Password** of at least 12 characters, such as `flour-and-water`. Keep the **Role** **Editor (rights from groups)** and choose **Create account**.

Choose Sam's account in the list. Under **Groups**, tick **Bakers** and choose **Save groups**. Sam has the group's rights from the next click on.

## Ask for a review

Open **Site settings**. On the card **Review**, tick **Agenda** under **Sections that need a review**, and choose **Save**.

From now on, an event goes online only once a reviewer approves it, also when it is scheduled. Administrators may review in every section; in a group, the **Review** right lets others review too.

## Sam writes a workshop

Open a private window, or another browser, so this one stays signed in as you. There, sign in at `http://localhost:8092/admin` as `sam@example.test`. Sam's admin has only the **Dashboard**, **Agenda**, **Trash** and **Your account**, and none of the sections Sam has no rights in, such as **Pages** or **Sign-ups**.

Open **Agenda**, choose **New event** and enter the title `Croissants from scratch`, a **Start** on the Saturday two weeks after the sourdough workshop at 9:00, and an **End** on the same day at 13:00. As **Summary**, write `Laminating, shaping and baking: a morning of butter and patience.` Then choose **Save draft**.

The **Publication** box has no **Publish this revision**. It says that the revision can be published once a reviewer approves it, and offers **Submit for review**. Choose it: the review becomes **In review**.

![Sam's workshop, in review](https://docs.gowebthings.com/assets/tutorials/together/submitted.png)

The site tells every other reviewer of the agenda. Without a mail server, the e-mail is written to the log:

```text
INFO mail not sent (no sender configured) to=admin@example.test subject="Waiting for your review: Croissants from scratch" …
```

## Send it back

In your own window, open the **Dashboard**. Under **Needs attention** it lists Sam's workshop, waiting for review. Choose it.

The workshop opens with **Review this revision**: **Approve** or **Reject**, each with a note. It does not say what to bring yet. As **Reason for rejection**, write `Say what to bring: an apron and a box for the croissants.` and choose **Reject**.

In Sam's window, open the workshop again. Its review is **Rejected**, with your note. Change the **Summary** to `Laminating, shaping and baking: a morning of butter and patience. Bring an apron and a box for the croissants.`, then choose **Save draft** and **Submit for review**. Saving makes a new revision, and every new revision needs a new approval.

## Approve and publish

In your window, choose the workshop on the dashboard once more. Under **Review this revision**, tick **Publish this revision now** and choose **Approve**. The workshop is approved and online at once, on the page **Workshops**.

![The workshops page before, approving Sam's workshop in the admin, and the workshops page after](https://docs.gowebthings.com/assets/tutorials/together/approve.webp)

**Publish this revision now** is there for reviewers who may also publish. Without the publish right, a reviewer only approves, and someone who may publish puts the revision online.

The new workshop takes no sign-ups yet. Sam has no rights in **Sign-ups**, so you open them, as for the sourdough workshop.

## What you built

- Editors get their rights from groups, per section and per action.
- Without the publish right, an editor writes drafts. With a review, nothing goes online until a reviewer approves it.
- A reviewer sends a revision back with a note, and every change needs a new approval.

## Next steps

- The tutorial [Two languages](tutorial-languages.md) gives the site a Dutch version, with a language switch.
- [Accounts and permissions](permissions.md) describes the roles, the matrix of rights and two-step sign-in, which every account can turn on under **Your account**.
- [Editing and publishing](editing.md#review-before-publishing) describes the review in full.
