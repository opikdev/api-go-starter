# Call the API

`api/openapi.yaml` is the contract, and the running API also serves it at `/openapi.json` when `DOCS_ENABLED` is `true`. Generate a client from it in any language.

## From Go

`oapi-codegen` already generates a typed client in `internal/apiclient`, which the tests use. It's internal to this module, so in another Go project, generate your own with the same config:

```sh
go get -tool github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2
curl -o openapi.yaml http://localhost:3000/openapi.json
go tool oapi-codegen -generate client,models -package apiclient -o client.gen.go openapi.yaml
```

Then call it with a token:

```go
client, err := apiclient.NewClientWithResponses("http://localhost:3000",
	apiclient.WithRequestEditorFn(func(_ context.Context, r *http.Request) error {
		r.Header.Set("Authorization", "Bearer "+token)
		return nil
	}))
if err != nil {
	return err
}
res, err := client.CreateNoteWithResponse(ctx, nil, apiclient.CreateNote{Title: "Typed"})
if err != nil {
	return err
}
if res.JSON201 != nil {
	fmt.Println(res.JSON201.Id)
} else {
	fmt.Println(res.StatusCode(), string(res.Body))
}
```

Each response has a typed field per status in the spec, such as `JSON201` or `ApplicationproblemJSON404`, so error bodies are typed as Problem Details too.

## From a browser

A browser app on the API's own origin can keep the token out of JavaScript. Serve the app and the API from one origin, with a reverse proxy that sends a path such as `/api` to the API, because CORS doesn't allow credentials. Then log in with `delivery` set to `cookie`:

```js
await fetch('/api/v1/sessions', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ email, password, delivery: 'cookie' }),
});
const me = await fetch('/api/v1/users/me');
```

The response sets an `HttpOnly`, `Secure`, `SameSite=Strict` cookie named `__Host-session`, and the body has `expiresAt` but no `token`. The browser sends the cookie on every same-origin request. Don't send an `Authorization` header as well, because the API then ignores the cookie. `DELETE /v1/sessions/current` logs out and clears the cookie.

`DELETE /v1/users/me` with `{ "password": "..." }` deletes the account and clears the cookie. It has a body, which some proxies drop from a `DELETE`, so try it through yours.

Requests that change data from another origin get 403 `forbidden`, unless that origin is in `CORS_ORIGINS`. Browsers treat `http://localhost` as secure, so the cookie works there in local development. Any other host needs HTTPS.

## From other languages

Point a generator at the spec, such as [openapi-typescript](https://openapi-ts.dev/) for TypeScript or [openapi-python-client](https://github.com/openapi-generators/openapi-python-client) for Python. Regenerate the client whenever `api/openapi.yaml` changes.
