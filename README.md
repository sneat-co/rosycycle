# RosyCycle

RosyCycle owns its backend domain model and persistence. The published Go
module is `github.com/sneat-co/rosycycle/backend`; bot delivery lives in
`sneat-bots/extensions/rosycycle`; the Sneat-Go application is composition only.

Historical Firestore paths are deliberately unchanged:

- `users/{userID}/ext/rosycycle`
- `users/{userID}/ext/rosycycle/dates/{YYYY-MM-DD}`

The backend exchanges DALgo typed key and record envelopes at persistence
boundaries. Bot ports expose application operations only and never expose a DB,
session, or transaction capability.

Run backend checks from its module root:

```shell
cd backend
go test ./...
```
