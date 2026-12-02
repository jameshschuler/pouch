# Pouch

A wishlist app: lists of things you want, shared by link so people can buy them for you. Use it for birthdays, Christmas and baby showers. It starts with books.

## Core ideas

- Every user gets a generic wishlist by default. They can also create event lists (Christmas, baby shower, etc.).
- Event lists can have a date. Lists are archived after the date, and members get a reminder before it.
- A list can be for someone else, like a baby. The recipient has their own name and shipping address, separate from the owner.
- The shipping address lets people buy for the recipient directly.
- Adding an item from a URL shows a product preview and the price when possible.
- Lists can be shared with other users, who get notifications when the list changes.
- Lists can have a budget. The amount left goes down as items are marked bought.
- Each list has one currency. Item prices and the budget all use it.

## Accounts last

Nobody has to make an account until a feature can't work without one.

- Everyone starts with a Supabase anonymous session, created in the background. It has a real user ID, so anonymous users can own lists, be members and buy items like anyone else.
- Their lists are saved on the server like anyone else's. Pouch never deletes them on its own. Only someone who can edit a list can delete it.
- Access is tied to the anonymous session in their browser. If they clear it or switch devices, a private edit link is how they get back in. A link icon on the list page shows it.
- The share link and the edit link must be hard to mix up. Security isn't a big concern for now, so this is just about avoiding mistakes:
  - The main "Share" button only ever copies the share link (`/l/k3x9Qa`).
  - The edit link lives behind its own link icon, and looks different (`/edit/<8 characters>`).
- Offer an email or Google sign-in at moments where it helps, never as a wall.
- Signing up later keeps everything. Supabase links the anonymous user to the new account.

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
| Share link `/l/<code>` | viewer (giver) | See items, mark as bought. No session needed. |
| Collaborator link `/join/<collaborator token>` | `editor` member | Also add items, and remove the items they added. |
| Edit link `/edit/<edit token>` | `owner` member | Everything, including removing anyone's items and deleting the list. Only owners see the edit and collaborator links. |

- Opening a link adds the current anonymous session as a member with that role. Opening the edit link later upgrades an editor to owner, never the other way.
- Givers never see a sign-up screen.

Each list has its own share link. It uses a random slug (for example `pouch.app/l/k3x9Qa`), never the database ID. The slug is already short, so there's no need for a URL shortener.

## Buying and the surprise rule

- A buyer can tell the owner who they are, or stay anonymous.
- A buyer can choose not to notify the owner at all, so the surprise isn't ruined.
- Other givers always see that an item is already bought, so nobody buys it twice.
- The recipient never sees purchases unless the buyer chose to tell them. Other members can see them (for example, the other parent on the baby's list).

The MVP leaves this out on purpose (see "MVP: books"). When it comes back, it replaces the simple bought mark with `claim` rows.

- A giver can undo their claim. The item becomes available again and the budget goes back up.
- **Quantity:** an item can ask for more than one (for example, diapers ×10). Several claims can add up to the quantity.
- **Group gifts:** several givers can each pay part of an expensive item. Their claim amounts add up to the price.
- **Bad claims:** anyone with the link can mark items as bought, so a troll or a confused relative could ruin a list.
  - Members who aren't the recipient can see and undo any claim.
  - Claims are rate limited per giver.
- **Claimed items:** if the owner deletes or edits an item that was already bought, the item is hidden instead of deleted. The buyer is notified.
- **Giver signs up later:** their anonymous claims move to their new account. Supabase supports linking an anonymous user to a real account.

**Known limit:** the owner can open their own share link in a private window and see what's been bought. Amazon lists have the same weakness. We accept it.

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
- Buyers are notified when an item they bought is changed or removed.
- Members get a reminder before a list's event date.

## Adding items

- **From a URL:** read the page's Open Graph tags and JSON-LD product data for the title, image and price. Fall back to an LLM only when those are missing.
  - Tried and dropped for now: Shopify shops (a lot of baby brands) answer server fetches with "429 Too Many Requests", and big stores block them too. Reading the name from the link works everywhere, so that's what ships. A preview service that fetches through real browsers (for example Microlink) is the likely way back in.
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
  - Apple when the iOS app is built. Apple requires a privacy-focused sign-in option if the app offers Google.
  - Anonymous sign-in by default for everyone.
  - Row-level security is on for every table, with no rules. The browser's public Supabase key can't read anything, so only the Go API reaches the data. All permission checks live in Go.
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
  - **Your lists** (`/`): one card per list with its title, type and item count. One column on a phone, two on a tablet, three on a desktop. An empty state that explains what a list is for.
  - **List** (`/lists/:slug`): the title and the items, in one column on every screen. Bought items sit in their own "Bought" section at the bottom. The address uses the list's 10-character share code, not its database ID. Only members can open it, so seeing it in someone's address bar doesn't give access.
  - **Share page** (`/l/:slug`): the read-only list for givers. Anyone with the link can open it without signing in. It's rendered on the server, so chat apps show the title, item count and the newest item's picture in their link preview. The list page's Share button copies this link.
- **Dialogs** for "New list" and "Add item". On a phone they fill the screen like an app sheet, since a small centered popup is cramped there. On a desktop they're a centered dialog up to 512px wide.
- **Ready for PWA now:** `viewport-fit=cover`, padding for the notch and home bar (`env(safe-area-inset-*)`), and a `theme-color` for light and dark.
- **PWA later**, as its own PR: web manifest, icons, Apple meta tags, and an offline fallback page.

## MVP: books

Books come first. They use the same lists, items and sharing as everything else, not a separate system.

The real use is managing my baby's books. Keep everything as simple as that needs.

- **Search Open Library** to add a book with its title, author, cover and ISBN. Manual entry for books it doesn't have.
  - The web app calls Open Library directly. No Go endpoint, no caching.
  - Save the work (the book), not a specific edition. Show an ISBN when there is one. The same work can't be added to a list twice.
- **Bought mark:** anyone with the share link can mark an item as bought, or undo it. It's one `bought_at` time on the item. Everyone sees it, the owner too, and bought items move to a "Bought" section at the bottom.
- **Export, import and copy:**
  - Any member can export a list as CSV from the ⋯ menu. The columns are Title, Authors, Year, ISBN, Link, Note, Bought, Open Library work and Cover.
  - "Import" on Your lists makes a new list from a CSV. Only Title is required, columns can be in any order, and the list type is guessed from the columns. The whole import is one transaction, and a bad row rejects it with the row number.
  - "Copy" copies chosen items to another list of the same type that you're a member of. Books already on the target list are skipped, and bought marks aren't copied.
- **Where to buy:** no store links. Givers buy wherever they like, using the title, author and ISBN shown.
- **No prices for books.** Budgets don't apply to book lists.
- No accounts needed, as with the rest of the app.
- **Not in the MVP, on purpose:**
  - The surprise rule. The owner sees what's been bought.
  - Claim rate limits. Anyone with the share link can mark or undo any item, so a troll could mess up a list. Sharing the wrong link is low risk for now.
  - Hiding bought items when they're removed. Removing an item deletes it, bought or not.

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
9. **Add and remove items:** books from search or by hand, anything else by hand, with the name filled in from a pasted link. Delete a list. An item that's already bought is hidden, not deleted (once claims exist).
10. **Share page:** the read-only `/l/<slug>` page, with server rendering and preview cards for chat apps.
11. **Bought mark:** mark an item as bought and undo it, from the share page.
12. **Roles:** viewer and collaborator links from the Share dialog.
13. **ISBN and hand-added books:** show an ISBN on books, and add books Open Library doesn't have.
14. **Export, import and copy:** CSV export and import, and copying items between lists of the same type.
15. **Rename a list:** owners rename a list from its ⋯ menu.

## Phases

1. **Books (MVP):** anonymous sessions and the private edit link, Open Library search, list types, share link, givers mark items as bought.
2. **Gift lists for anything:** link previews and prices, quantity, budgets, group gifts, claims with the surprise rule, and a claim rate limit.
3. **Sharing:** members and roles with invite links, signing up from an anonymous session, recipients and shipping addresses, notifications, event dates.
4. **AI:** adding items from free text, MCP server.

## Backlog

- **Give the API its own database login.** The API connects as `postgres`, which can read and change every schema in the shared Supabase database, including `swol` and `cubby`. A `pouch_api` login that owns the `pouch` schema and nothing else keeps a bug or leaked password in Pouch away from the other apps' data. A new login can't touch other schemas unless someone grants it access, and Supabase's defaults only go to its own roles (`anon`, `authenticated`, `service_role`).
  - One-time setup, run as `postgres` in the Supabase SQL editor:

    ```sql
    create role pouch_api login password '<strong password>';

    -- Pouch owns its schema and everything in it.
    alter schema pouch owner to pouch_api;
    do $$
    declare r record;
    begin
      for r in select c.relname, c.relkind from pg_class c
               join pg_namespace n on n.oid = c.relnamespace
               where n.nspname = 'pouch' and c.relkind in ('r', 'S') loop
        execute format('alter %s pouch.%I owner to pouch_api',
          case r.relkind when 'S' then 'sequence' else 'table' end, r.relname);
      end loop;
      for r in select t.typname from pg_type t
               join pg_namespace n on n.oid = t.typnamespace
               where n.nspname = 'pouch' and t.typtype = 'e' loop
        execute format('alter type pouch.%I owner to pouch_api', r.typname);
      end loop;
      for r in select p.oid::regprocedure as fn from pg_proc p
               join pg_namespace n on n.oid = p.pronamespace
               where n.nspname = 'pouch' loop
        execute format('alter function %s owner to pouch_api', r.fn);
      end loop;
    end $$;

    -- The only thing it needs outside pouch: linking rows to Supabase users.
    grant usage on schema auth to pouch_api;
    grant references (id) on auth.users to pouch_api;
    ```

  - Then point `DATABASE_URL` (in `apps/api/.env` and on Render) at `pouch_api`. Through Supabase's connection pooler the username is `pouch_api.<project-ref>`.
  - Lists, members and items reference `auth.users`, so the login needs that one grant. Supabase owns `auth.users`, and newer projects may refuse the grant ("must be owner"). If so, drop those foreign keys in a migration. The only loss is that deleting a Supabase user no longer deletes their lists automatically.
  - Commit the setup script with a short README section, and have CI run migrations as a `pouch_api`-style login instead of `postgres`, so a migration that reaches outside `pouch` fails in CI instead of in production.
  - Do the same for `swol` and `cubby`, each with a login that owns only its own schema.

- **Scan a book's barcode to add it.** Point the phone camera at the barcode on the back of a book, look it up, and add it to a list.
  - Book barcodes are the ISBN (EAN-13, starting 978 or 979). Open Library looks it up by ISBN and gives the edition, which links to its work.
  - The list already rejects the same work twice, so scanning a book that's on the list says "already on this list" instead of adding it again.
  - The browser's built-in barcode reader (`BarcodeDetector`) isn't in Safari on iPhone, so this needs a small scanning library as a fallback.
  - Typing the ISBN by hand is the fallback when the camera can't read it.

- **Read product details from pasted links with a job queue.** Fetching a shop page during the request was dropped, because Shopify and big stores answer server fetches with 429 or block them. A background job could fetch the page later, retry with backoff, and fill in the item's picture, price and description when it succeeds. The name from the link shows right away. Fetching needs the same safety rules as before: block private addresses, and limit redirects, size and time.

- **Cache Open Library searches.** Open Library often takes 2 to 5 seconds to answer a search, and sometimes much longer. Searching through the Go API with a shared cache would make repeat searches instant for everyone. The browser already keeps results for 5 minutes, but only for that one user.
  - This changes the decision that the web app calls Open Library directly.

- **Manage links.** A screen where owners see their invite and edit links and replace a leaked one with a new one. Low priority, since sharing the wrong link is low risk for now.

## Decided

- Every list is a wishlist. No bookshelves or collections.
- Each list has a type: Books (Open Library) or Anything (by hand).
- Login is Google and email code. No passwords.
- Accounts are never required until a feature can't work without one.
- Each list has one currency.
