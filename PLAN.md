# Pouch

A wishlist app: lists of things you want, shared by link so people can buy them for you. Use it for birthdays, Christmas and baby showers. It starts with books.

## Core ideas

- Every user gets a generic wishlist by default. They can also create event lists (Christmas, baby shower, etc.).
- Event lists can have a date. Lists are archived after the date, and members get a reminder before it.
- A list can be for someone else, like a baby. The recipient has their own name and shipping address, separate from the owner.
- The shipping address lets people buy for the recipient directly.
- Adding an item from a URL shows a product preview and the price when possible.
- Lists can be shared with other users, who get notifications when the list changes.
- Lists can have a budget. The amount left goes down as items are marked purchased.
- Each list has one currency. Item prices and the budget all use it.

## Accounts last

Nobody has to make an account until a feature can't work without one.

- Everyone starts with a Supabase anonymous session, created in the background. It has a real user ID, so anonymous users can own lists, be members and buy items like anyone else.
- Their lists are saved on the server like anyone else's. Pouch never deletes them on its own. Only someone who can edit a list can delete it.
- Access is tied to the anonymous session in their browser. If they clear it or switch devices, a private edit link is how they get back in. A link icon on the list page shows it.
- The share link and the edit link must be hard to mix up. Security isn't a big concern for now, so this is just about avoiding mistakes:
  - The main "Share" button only ever copies the share link (`/l/k3x9Qa`).
  - The edit link lives behind its own link icon, and looks different (`/edit/<8 characters>`).
- Offer login with an emailed code at moments where it helps, never as a wall. Google can come later.
- Signing up later keeps everything. Supabase links the anonymous user to the new account.
- Once an anonymous user has a list, Your lists asks them to log in so they don't lose it. "Not now" hides it for 14 days in that browser.
- Logged-in users can delete their account from the account menu. It deletes the lists only they own. Lists with another owner stay with that owner, and their items lose the "added by".

Only these need an account:

- **Email notifications:** need an email address. In-app notifications work without one.
- **Private profiles:** invite-only means inviting a known account.
- **Getting back in without the edit link:** for example, on a new phone.

## List types

Every list is a wishlist: things someone wants, which people with the share link can buy. There are no separate bookshelves, collections or link buckets.

Each list also has a type, picked when it's made. The type decides how items get added:

- **Books:** search Open Library. Items come with their cover, author and ISBN.
- **Anything:** add things by hand, with a name, an optional link and a note. Pasting a link fills in the name from the link itself (`/products/wooden-stacking-rings` becomes "Wooden stacking rings"). Nothing is fetched.

Notes:
- The first version had a `kind` (gift or collection), which was about the list's purpose. It was dropped in migration `00002_drop_list_kind.sql`. The type is about what goes in the list, not why.
- If "books we already have" is ever needed, it fits better as a state on an item (for example "got it") than as a second kind of list.

## Sharing

Access comes from which link someone opens. There's no role setting on the list. The owner's Share dialog shows the view link and the collaborator link.

| Link | Role | Can |
|---|---|---|
| Share link `/l/<code>` | viewer (giver) | See items, mark as purchased. No session needed. |
| Collaborator link `/join/<collaborator token>` | `editor` member | Also add items, and remove the items they added. |
| Edit link `/edit/<edit token>` | `owner` member | Everything, including removing anyone's items and deleting the list. Only owners see the edit and collaborator links. |

- Opening a link adds the current anonymous session as a member with that role. Opening the edit link later upgrades an editor to owner, never the other way.
- Givers never see a sign-up screen.
- Each person can set a name, once for all their lists. A shared list asks for it until it's set. Members see who's on the list in the Share dialog, and "Added … by Sam" on items. Givers never see names.
- Owners can remove collaborators, not other owners. Items they added stay, still marked with their name. A removed collaborator can rejoin with the collaborator link until the owner resets it.
- Owners can reset the share, collaborator or edit link. The old link stops working, and members stay. Resetting the share link also changes the list's address.

Each list has its own share link. It uses a random slug (for example `pouch.app/l/k3x9Qa`), never the database ID. The slug is already short, so there's no need for a URL shortener.

## Buying and the surprise rule

- A buyer can tell the owner who they are, or stay anonymous.
- A buyer can choose not to notify the owner at all, so the surprise isn't ruined.
- Other givers always see that an item is already purchased, so nobody buys it twice.
- The recipient never sees purchases unless the buyer chose to tell them. Other members can see them (for example, the other parent on the baby's list).

The MVP leaves this out on purpose (see "MVP: books"). When it comes back, it replaces the simple purchased mark with `claim` rows.

- A giver can undo their claim. The item becomes available again and the budget goes back up.
- **Quantity:** an item can ask for more than one (for example, diapers ×10). Several claims can add up to the quantity.
- **Group gifts:** several givers can each pay part of an expensive item. Their claim amounts add up to the price.
- **Bad claims:** anyone with the link can mark items as purchased, so a troll or a confused relative could ruin a list.
  - Members who aren't the recipient can see and undo any claim.
  - Claims are rate limited per giver.
- **Claimed items:** if the owner deletes or edits an item that was already purchased, the item is hidden instead of deleted. The buyer is notified.
- **Giver signs up later:** their anonymous claims move to their new account. Supabase supports linking an anonymous user to a real account.

**Known limit:** the owner can open their own share link in a private window and see what's been purchased. Amazon lists have the same weakness. We accept it.

## Profile and shipping address

- A profile is private by default.
- **Private:** only accounts the user invites can see it.
- **Public:** anyone who can see one of the recipient's lists can see it. It is never listed or searchable.
- The profile has no share link of its own. People reach it through a list.
- The shipping address is only visible to people who can see the profile.

## Notifications

- In-app and email.
- Members are notified when a list they're on changes.
- Owners are notified of a purchase only when the buyer chose to tell them.
- Buyers are notified when an item they purchased is changed or removed.
- Members get a reminder before a list's event date.

## Adding items

- **From a URL:** read the page's Open Graph tags and JSON-LD product data for the title, image and price. Fall back to an LLM only when those are missing.
  - Fetching the page while adding the item was tried and dropped: Shopify shops answer server fetches with "429 Too Many Requests", and big stores block them. Now the item is saved with a name read from the link, and a background job fills in the picture, price and shop name a few seconds later when the store allows it ([spec](docs/specs/link-previews.md)). A preview service that fetches through real browsers (for example Microlink) is the likely next step if too many stores block it.
  - Big stores like Amazon often block scrapers. Manual entry must work from day one.
  - Fetching user-submitted URLs lets someone make the server request internal addresses. Block private IP ranges, and limit redirects, response size and timeouts.
- **From free text:** an LLM turns something like "Sony WH-1000XM5 headphones, black" into an item.
- **From Claude or Gemini:** an MCP server exposes tools like "add item to list".

## Data model

- `list` (id, title, description, recipient_id, visibility, share_slug, edit_token, budget, currency, event_date, archived_at, created_at, updated_at)
  - `edit_token` is the private edit link, and `collaborator_token` is the collaborator link. Opening either adds the current session as a member, as `owner` or `editor`.
- `item` (id, list_id, added_by, source, external_id, title, authors, published_year, isbn, image_url, url, notes, price, quantity, hidden_at, created_at, updated_at)
  - `source` is `manual` or `openlibrary` (and `url` later). A Books list takes `openlibrary` books and hand-added (`manual`) books. An Anything list only takes `manual` items.
  - `isbn` is stored without hyphens and must be a valid ISBN-10 or ISBN-13. Books from Open Library get the work's first ISBN-13.
  - `external_id` is the Open Library work, like `OL151798W`. `authors` and `published_year` are book details, kept as real columns so they're typed.
  - `url` is the link on a hand-added item. The API only accepts `http` and `https` links.
  - Prices use the list's currency.
  - `hidden_at` is set when the owner removes an item that has claims.
- `list_member` (list_id, user_id, role)
  - `user_id` can be an anonymous user.
  - `role` is `owner` or `editor`. Viewers aren't members; they just have the share link.
  - Editors can remove items where `item.added_by` is them. Items from before roles have no `added_by`, so only owners can remove them.
- `list_invite` (token, list_id, role, created_by, created_at, revoked_at)
  - Invite links for members. Opening one adds the current session as a member with that role.
  - Phase 3 can move the edit link here as an `owner` invite, so it can be replaced from the "manage links" screen.
- `claim` (id, item_id, buyer_id, buyer_name, anonymous, notify_owner, quantity, amount, created_at)
  - Undoing a claim deletes the row.
- `notification` (id, user_id, list_id, type, payload, read_at, created_at)
- `recipient` (id, user_id, name, shipping_address, visibility, created_by)
  - A user's own profile is a recipient too, with `user_id` set. For someone without an account, like a baby, `user_id` is empty.
  - `visibility` is `private` (invited accounts only) or `public` (anyone who can see one of the recipient's lists).
- `recipient_share` (recipient_id, user_id, created_at)
  - The invited accounts for a private profile.
- `tag` (id, name)
- `item_tag` (item_id, tag_id)

The remaining budget is `list.budget` minus the sum of `claim.amount`, so it isn't stored.

## Tech

- **Web:** TanStack Start, shadcn/ui. Mobile friendly.
  - Server rendering gives share links real preview cards (title, image) in iMessage, WhatsApp, etc.
  - Start only renders pages and calls the Go API. No business logic in its server functions.
- **API:** Go with Chi, kept separate from the web app so a mobile app can use it later. It checks Supabase login tokens (JWTs) and talks to Supabase Postgres.
- **Database and auth:** Supabase.
  - Google and a one-time email code. No passwords.
  - Apple when the iOS app is built. Apple requires a privacy-focused login option if the app offers Google.
  - Anonymous sign-in by default for everyone.
  - Row-level security is on for every table, with no rules. The browser's public Supabase key can't read anything, so only the Go API reaches the data. All permission checks live in Go.
  - The API connects as `pouch_api`, which owns the `pouch` schema and can't touch other apps' schemas in the same database. The README has the one-time setup.
- **Hosting:** Render.
  - Two web services from `render.yaml`: the Go API and the TanStack Start app.
  - Database and auth stay on Supabase's hosted service.
- **CI/CD:** GitHub Actions.
  - Every PR runs format, lint, type check and tests for both apps.
  - Render auto-deploys `main` only after CI passes.
  - Both services run on Render's free plan for now. Free services sleep after 15 minutes idle and take about a minute to wake.
  - Database migrations (goose) run at API start, before the server, because the free plan has no pre-deploy step. A failed migration stops the API from starting. CI runs them up, down to zero and back up against a throwaway Postgres.

## Layout

Mobile first, with a real desktop layout. On a phone it should feel like an app, and later install as one (PWA).

- **Width.** Full width on a phone. On a desktop the content area is up to 1024px (`max-w-5xl`), and the header lines up with it.
- **Slim top bar** with "Pouch", linking home. No bottom tab bar until there's a second section to switch to.
- **Screens:**
  - **Your lists** (`/`): one card per list with its title, type and item count. One column on a phone, two on a tablet, three on a desktop. New visitors, whose browser has no session yet, see a landing page instead: what Pouch is, an example list, how it works, and "Start a list" and "Import a list". Viewing it doesn't create an anonymous session; starting a list does. The server renders the landing page, so search engines and link previews see it, and a tiny script in `<head>` hides it before paint for returning visitors. Returning visitors with no lists see a short empty state.
  - **List** (`/lists/:slug`): the title and the items, in one column on every screen. Purchased items sit in their own "Purchased" section at the bottom. The address uses the list's 10-character share code, not its database ID. Only members can open it, so seeing it in someone's address bar doesn't give access.
  - **Share page** (`/l/:slug`): the read-only list for givers. Anyone with the link can open it without logging in. It's rendered on the server, so chat apps show the title, item count and the newest item's picture in their link preview. The list page's Share button copies this link.
- **Dialogs** for "New list" and "Add item". On a phone they fill the screen like an app sheet, since a small centered popup is cramped there. On a desktop they're a centered dialog up to 512px wide.
- **Ready for PWA now:** `viewport-fit=cover`, padding for the notch and home bar (`env(safe-area-inset-*)`), and a `theme-color` for light and dark.
- **PWA later**, as its own PR: web manifest, icons, Apple meta tags, and an offline fallback page.

## MVP: books

Books come first. They use the same lists, items and sharing as everything else, not a separate system.

The real use is managing my baby's books. Keep everything as simple as that needs.

- **Search Open Library** to add a book with its title, author, cover and ISBN. Manual entry for books it doesn't have.
  - The web app calls Open Library directly. No Go endpoint, no caching.
  - Save the work (the book), not a specific edition. Show an ISBN when there is one. The same work can't be added to a list twice.
- **Purchased mark:** anyone with the share link can mark an item as purchased, or undo it. It's one `bought_at` time on the item. Everyone sees it, the owner too, and purchased items move to a "Purchased" section at the bottom. The app says "purchased"; the code still says `bought`.
- **Export, import and copy:**
  - Any member can export a list as CSV from the ⋯ menu. The columns are Title, Authors, Year, ISBN, Link, Note, Purchased, Open Library work and Cover.
  - "Import" on Your lists makes a new list from a CSV. Only Title is required, columns can be in any order, and the list type is guessed from the columns. The whole import is one transaction, and a bad row rejects it with the row number.
  - "Copy" copies chosen items to another list of the same type that you're a member of. Books already on the target list are skipped, and purchased marks aren't copied.
- **Where to buy:** no store links. Givers buy wherever they like, using the title, author and ISBN shown.
- **No prices for books.** Budgets don't apply to book lists.
- No accounts needed, as with the rest of the app.
- **Not in the MVP, on purpose:**
  - The surprise rule. The owner sees what's been purchased.
  - Claim rate limits. Anyone with the share link can mark or undo any item, so a troll could mess up a list. Sharing the wrong link is low risk for now.
  - Hiding purchased items when they're removed. Removing an item deletes it, purchased or not.

## MVP pull requests

Small PRs, each one working end to end and under a few hundred lines.

1. **Scaffold:** one repo with `apps/api` (Go, Chi, a health check endpoint) and `apps/web` (TanStack Start, shadcn). Format, lint, type check, tests and GitHub Actions CI.
2. **Deploy:** `render.yaml` for both services, auto-deploy on `main` after CI passes.
3. **Database:** connect to the remote Supabase dev project (no local Supabase), a `pouch` schema with `lists` and `items`, row-level security on with no rules, migrations run on deploy.
   - sqlc arrives with the first query, in the create-a-list PR.
4. **Anonymous sessions:** the web app starts a hidden anonymous session, and the Go API checks its token.
5. **Create a list:** create a list, and see your lists.
6. **Edit link:** the private edit link, behind "Open on another device" in the list's ⋯ menu.
7. **Book search:** Open Library search in an "Add item" dialog.
8. **List types:** pick Books or Anything in a "New list" dialog.
9. **Add and remove items:** books from search or by hand, anything else by hand, with the name filled in from a pasted link. Delete a list. An item that's already purchased is hidden, not deleted (once claims exist).
10. **Share page:** the read-only `/l/<slug>` page, with server rendering and preview cards for chat apps.
11. **Purchased mark:** mark an item as purchased and undo it, from the share page.
12. **Roles:** viewer and collaborator links from the Share dialog.
13. **ISBN and hand-added books:** show an ISBN on books, and add books Open Library doesn't have.
14. **Export, import and copy:** CSV export and import, and copying items between lists of the same type.
15. **Rename a list:** owners rename a list from its ⋯ menu.
16. **Email login:** save lists to an account with an emailed code, and move a phone's anonymous lists into it.

## Phases

1. **Books (MVP):** anonymous sessions and the private edit link, login with an emailed code ([spec](docs/specs/email-login.md)), Open Library search, list types, share link, givers mark items as purchased.
2. **Gift lists for anything:** link previews and prices, quantity, budgets, group gifts, claims with the surprise rule, and a claim rate limit.
3. **Sharing:** members and roles with invite links, recipients and shipping addresses, notifications, event dates.
4. **AI:** adding items from free text, MCP server.

## Backlog

- **Scan a book's barcode to add it.** Point the phone camera at the barcode on the back of a book, look it up, and add it to a list.
  - Book barcodes are the ISBN (EAN-13, starting 978 or 979). Open Library looks it up by ISBN and gives the edition, which links to its work.
  - The list already rejects the same work twice, so scanning a book that's on the list says "already on this list" instead of adding it again.
  - The browser's built-in barcode reader (`BarcodeDetector`) isn't in Safari on iPhone, so this needs a small scanning library as a fallback.
  - Typing the ISBN by hand is the fallback when the camera can't read it.

- **Cache Open Library searches.** Open Library often takes 2 to 5 seconds to answer a search, and sometimes much longer. Searching through the Go API with a shared cache would make repeat searches instant for everyone. The browser already keeps results for 5 minutes, but only for that one user.
  - This changes the decision that the web app calls Open Library directly.

- **Collections.** Lists that aren't for gifts, like favorite recipes or albums to listen to. They'd need a list purpose (wishlist or collection) that hides buying: no "Mark as purchased", givers or prices. Later, once wishlists are solid.

- **Album lists.** A list type for albums, added by search like books. Spotify and Apple Music links are recognized, and each album links to both services, so everyone opens it in the app they use. Odesli (song.link) can convert links between services. Albums can be a wishlist (vinyl, gift cards) or a collection (to listen to), so this likely waits for collections.

- **Movie lists.** A list type for movies, added by search (TMDB has a free API). Same question as albums: a wishlist of things to buy, or a list to watch, which is a collection.

- **Import from notes.** Paste a list from the Notes app or anywhere else, one item per line, and each line becomes an item. Lines that are links get a name from the link and a preview, like adding them by hand.

- **Privacy, terms and contact.** A short privacy page and terms, and a footer with a contact link. People expect these before they share family lists.

- **Undo instead of confirm.** Removing an item or unmarking it as purchased shows a short "Undo" message instead of a confirm dialog. It's faster, and mistakes are easy to take back.

- **Error tracking and uptime alerts.** Sentry (or similar) on the web app and the API, plus an alert when `/health` stops answering. We hear about problems before users do.

- **A better share page for givers.** Show who the list is for and an optional note from the owner. Let givers add their name when they mark something purchased, so the family knows who's getting what.

- **Sizes and favorite colors.** Save sizes (shoes, shirts, pants and so on) and favorite colors, and show them to givers on the share page, so they can buy clothes without asking.
  - Save them on the account for the owner's own lists. Many lists are for someone else, like a child, so each list chooses: show the owner's saved sizes, or its own sizes for the person it's for. Never show the owner's sizes on a list unless they pick that, or a child's list would show a parent's shoe size.
  - Kids outgrow sizes fast, so show when the sizes were last updated.
  - Sizes are free text ("10 toddler", "M", "32x30"). Size systems differ too much by country and brand to make them dropdowns.

## Decided

- Every list is a wishlist. No bookshelves or collections.
- Each list has a type: Books (Open Library) or Anything (by hand).
- Login is Google and email code. No passwords.
- Accounts are never required until a feature can't work without one.
- Each list has one currency.
