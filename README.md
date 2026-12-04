![Laravel Go Mention Me](banners/laravel-go-mention-me.png)

# Laravel Go Mention Me

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-mention-me?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mention-me/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-mention-me/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-mention-me/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-mention-me?style=flat-square)](LICENSE.md)

[Mention Me](https://www.mention-me.com) referral API client for [Laravel for Go](https://laravel.com/go). It covers:

- referrer offers
- referrals
- share links
- rewards
- referees

The client is built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-mention-me](https://github.com/jeffersongoncalves/laravel-mention-me).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-mention-me
```

```go
import mentionme "github.com/jeffersongoncalves/laravel-go-mention-me"

laravel.Options{
	Packages: []laravel.Package{mentionme.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `MENTIONME_API_KEY` | none (sent as a bearer token) |
| `MENTIONME_BASE_URL` | `https://api.mention-me.com/api/v2` |

## Usage

```go
func referral(r *web.Request) *web.Response {
	mm := mentionme.From(r)

	mm.CreateReferrerOffer(r, mentionme.Object{"customer": mentionme.Object{"emailAddress": "ada@acme.com"}})
	mm.GetReferral(r, "ref-1")
	mm.ListReferrals(r, "cust-1")
	mm.GetShareLinks(r, "cust-1")
	mm.GetRewards(r, "cust-1")
	mm.RedeemReward(r, "cust-1", "reward-1", "ORD-42") // empty ids are left out
	mm.CreateReferee(r, mentionme.Object{"customer": mentionme.Object{"emailAddress": "bob@acme.com"}})
	// ...
}
```

`mentionme.WithConfig(cfg)` builds a client without the package's env reading.

## Errors

Every call returns the decoded JSON (`any`). The PHP package throws `MentionMeException`. Here you get an error instead:

- `*mentionme.APIError{Status, Message}` for a non-2xx answer. `Message` is the body's `message`, else the raw body.
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
