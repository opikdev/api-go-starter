# 009. Delete accounts at once, with the password

- **Status**: accepted
- **Context**: The App Store and Google Play require apps with accounts to offer deletion, and privacy laws such as the GDPR give people the same right. A stolen session must not be enough to destroy an account.
- **Decision**: `DELETE /v1/users/me` takes the password in its body and deletes the user row at once. Every foreign key to `users` cascades or sets null. Wrong passwords share the login limit, so this route gives no extra guesses.
- **Consequences**:
  - Nothing is left to clean up later, but a deletion can't be undone, except from a backup.
  - A new table with a foreign key to `users` must say what happens on deletion, which a test checks.
  - HTTP gives a `DELETE` body no general meaning, so a proxy may drop it. The request then fails with 400 and deletes nothing.
  - Accounts without a password, such as ones from social login, need another way to confirm.
