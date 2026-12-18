# plunk-go

[![Build](https://github.com/NdoleStudio/plunk-go/actions/workflows/main.yml/badge.svg)](https://github.com/NdoleStudio/plunk-go/actions/workflows/main.yml)
[![codecov](https://codecov.io/gh/NdoleStudio/plunk-go/branch/main/graph/badge.svg)](https://codecov.io/gh/NdoleStudio/plunk-go)
[![Scrutinizer Code Quality](https://scrutinizer-ci.com/g/NdoleStudio/plunk-go/badges/quality-score.png?b=main)](https://scrutinizer-ci.com/g/NdoleStudio/plunk-go/?branch=main)
[![Go Report Card](https://goreportcard.com/badge/github.com/NdoleStudio/plunk-go)](https://goreportcard.com/report/github.com/NdoleStudio/plunk-go)
[![GitHub contributors](https://img.shields.io/github/contributors/NdoleStudio/plunk-go)](https://github.com/NdoleStudio/plunk-go/graphs/contributors)
[![GitHub license](https://img.shields.io/github/license/NdoleStudio/plunk-go?color=brightgreen)](https://github.com/NdoleStudio/plunk-go/blob/master/LICENSE)
[![PkgGoDev](https://pkg.go.dev/badge/github.com/NdoleStudio/plunk-go)](https://pkg.go.dev/github.com/NdoleStudio/plunk-go)


This is an unofficial client library for interacting with the [Plunk API](https://next-wiki.useplunk.com/) using Go.

![Card](https://www.useplunk.com/assets/card.png)


## Installation

Make sure your project is using Go Modules (it will have a `go.mod` file in its root if it already is):

```sh
go mod init
```

Then, reference plunk-go in a Go program with `import`:

```go
import (
	plunk "github.com/NdoleStudio/plunk-go"
)
```

Run any of the normal `go` commands (`build`/`install`). The Go toolchain will resolve and fetch the plunk-go module automatically. Alternatively, you can also explicitly `go get` the package into a project:

```bash
go get github.com/NdoleStudio/plunk-go
```


## Implemented

- **Contacts**
    - [x] `POST /contacts`: Create a new contact or update existing (upsert by email)
    - [x] `DELETE /contacts/{id}`: Permanently delete a contact
    - [x] `GET /contacts`: Get a paginated list of contacts with cursor-based pagination
    - [x] `PATCH /contacts/{id}`: Update selected fields of an existing contact
- **Track**
    - [x] `POST /v1/track`: Track an event for a contact

## Usage

Use `Contacts.List` to search for contacts. Plunk's `search` filter matches
substrings, so check the full email address before using a contact ID.
`Contacts.Update` sends only the fields supplied. Set `Subscribed` to a pointer
to `false` to opt out, or omit it to leave the subscription unchanged.

```go
package main

import (
	"context"
	"log"
	"os"

	plunk "github.com/NdoleStudio/plunk-go"
)

func main() {
	client := plunk.New(plunk.WithSecretKey(os.Getenv("PLUNK_SECRET_KEY")))
	subscribed := false
	_, _, err := client.Contacts.Update(context.Background(), "contact-id", &plunk.ContactUpdateRequest{
		Subscribed: &subscribed,
	})
	if err != nil {
		log.Fatal(err)
	}
}
```

## Testing

You can run the unit tests for this client from the root directory using the command below:

```bash
go test -v
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details
