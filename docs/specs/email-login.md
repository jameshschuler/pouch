# Email login

## Why

Everyone starts with an anonymous session in their browser. If they clear it or get a new phone, the edit link is the only way back to their lists, and most people won't have saved it. Logging in with an emailed code fixes that without forcing anyone to make an account.

Email codes work on every device, including the app added to an iPhone home screen, and don't depend on anyone having a Google account. The sending setup lives in Supabase and Resend rather than in Pouch, so `swol` and `cubby` reuse it.

## Goal

- Anyone can save their lists by adding their email and typing a 6-digit code. Their lists, links and roles stay exactly as they were.
- On a new phone, logging in with that email brings their lists back.
- Logging in on a phone that already has anonymous lists moves those lists into the account.
- Nobody is ever asked to log in to use Pouch. Givers on the share page never see it.

## One-time setup (shared by every app in the Supabase project)

`pouch`, `swol` and `cubby` share one Supabase project, so they share login: one account per person across all three, one email template, and one rate limit. This setup is done once for the project.

### Resend

1. Create a Resend account and add a sending domain you own. Add the DNS records Resend shows (SPF and DKIM) and wait for it to verify.
2. Create an API key with sending access only.

The free plan covers 3,000 emails a month and 100 a day, from one domain. Every app sends from the same address, like `login@<your domain>`.

### Supabase

1. **Authentication → Emails → SMTP settings:** turn on custom SMTP with host `smtp.resend.com`, port `465`, username `resend`, the API key as the password, sender `login@<your domain>`, and a sender name that isn't app-specific.
2. **Email templates:** change "Magic link or OTP" and "Change email address" to send the code instead of a link. Both are used: the first logs into an existing account, the second adds an email to an anonymous one. Keep the text neutral, since every app sends it:

   ```html
   <p>Your login code is <strong>{{ .Token }}</strong>.</p>
   <p>It expires in 10 minutes. If you didn't ask for it, ignore this email.</p>
   ```

3. **Sign In / Providers:** under **User Signups**, turn on **Confirm email**. Then open **Email**: keep magic links and email OTP on, turn on **Secure email change**, and set the code length to 6 and the expiry to 600 seconds.

   "Confirm email" is required. With it off, Supabase attaches an email to an anonymous account the moment it's asked, with no code. Anyone could then attach someone else's email to their own account, and when the real owner logs in with that email they land in the other person's account, which the other person can still use.
4. **Rate limits:** custom SMTP raises the email limit. Set it to about 30 an hour to start, which is shared by all three apps.

## How logging in works

The login page asks for an email and then a code. Which Supabase call sends the code depends on whether the email already has an account. The person never sees the difference.

1. **Send the code.** Try `supabase.auth.updateUser({ email })` on the current anonymous session. This adds the email to the anonymous account, keeping its user ID and so everything it owns, and Supabase emails a code.
   - If Supabase answers `email_exists`, the email already belongs to an account. Call `supabase.auth.signInWithOtp({ email, options: { shouldCreateUser: false } })`, which emails a code for that account.
2. **Check the code.** For an existing account, first read the anonymous session's access token, refreshing it if it has expired, since checking the code replaces the session. Then call `supabase.auth.verifyOtp({ email, token, type })`, with `type: "email_change"` for a new email and `type: "email"` for an existing account.
3. **Move anonymous lists (existing account only).** The session is now the existing account. Call `POST /api/v1/me/merge` with that anonymous token so the lists made on this phone join the account. Then refetch everything. If the move fails, the person is already logged in, so the page says the lists weren't moved and offers "Try again" or "Skip".

New accounts are only ever made by adding an email to an anonymous session, never by `signInWithOtp`, so there's one path to an account and no orphaned empty users.

### Moving lists into an account

`POST /api/v1/me/merge` with `{"anonymousToken": "<access token>"}`, logged in as the account.

- The API checks the anonymous token with Supabase, the same way it checks every request. It must belong to an anonymous user. The logged-in account never is one, so the two can't be the same. Holding a live session token is the proof that this person controls the anonymous account, so nobody can pull in someone else's lists by guessing an ID. Supabase tokens last an hour, and the merge runs right after login.
- In one transaction, for every list the anonymous user is a member of:
  - add the account as a member with the same role;
  - if the account is already a member, keep the higher role (owner over collaborator);
  - remove the anonymous membership;
  - set `added_by` to the account on items the anonymous user added, so collaborators can still remove their own items.
- Answer `204`. A merge with nothing to move is fine.
- The anonymous user is left in Supabase with nothing attached. Clearing out those users is a project-wide chore, not part of this.

`internal/auth` gains a method that checks a token and returns the user, which the middleware already does internally.

## Logging out

Logging out ends the session right away, with no confirm step, and starts a fresh anonymous one, so the phone shows no lists until the person logs in again.

## Web app

- **Header:** a small "Log in" link to `/login` while anonymous. Once logged in, a menu with the email and "Log out".
- **Login page (`/login`):** "Email" with "Send code", then "Code" (`autocomplete="one-time-code"`, numeric keyboard) with "Log in", plus "Send again" after 60 seconds and "Use a different email". Errors show under the field in plain words: wrong or expired code, too many tries, email couldn't be sent.
- **Nudge:** the edit link dialog ("Open on another device") gets one line: "Or log in with your email to get your lists on any device," with a button that goes to the login page. Logging in returns to your lists, and a signed-in visit to `/login` goes there too.
- **Share page:** unchanged. Givers never see login.
- Copy stays short and plain, and the page follows the existing form patterns.

## Testing

- **Go:** handler tests for the merge with a fake token checker and store: success, a token that isn't anonymous, a bad or expired token, and a missing body.
- **Database:** tests in `internal/db` for the merge query: memberships move, an existing membership keeps the higher role, `added_by` moves, and the anonymous user is left with nothing.
- **Web:** unit tests for choosing the path from Supabase's answer (`email_exists` or not) and for the page's steps.
- **By hand, on real email:**
  1. Anonymous with lists, add a new email: same lists, now logged in.
  2. Log out, log in again: lists come back.
  3. New browser with its own anonymous list, log in to the existing account: both sets of lists are there.
  4. The same three on an iPhone from the home-screen app, with the code filled in from the keyboard suggestion.
  5. A wrong code, an expired code, and "Send again".

## Not doing now

- Google login. It reuses all of this when it comes.
- Changing the email on an account.
- Deleting an account.
- Cleaning up leftover anonymous users.
- Per-app email templates. The shared project has one.
