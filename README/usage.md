```sh
go get github.com/MarkRosemaker/openapi
```

This checks a specification, lists its operations, and writes it sorted and indented:

```go
package main

import (
	"fmt"
	"log"

	"github.com/MarkRosemaker/openapi"
)

func main() {
	if err := tidy("openapi.yaml", "openapi.json"); err != nil {
		log.Fatal(err)
	}
}

func tidy(from, to string) error {
	doc, err := openapi.LoadFromFile(from) // .json, .yaml or .yml
	if err != nil {
		return fmt.Errorf("reading the specification: %w", err)
	}

	if err := doc.Validate(); err != nil {
		return fmt.Errorf("checking the specification: %w", err)
	}

	for path, item := range doc.Paths.ByIndex() {
		for method, op := range item.Operations {
			fmt.Println(method, path, op.Summary)
		}
	}

	doc.SortMaps() // the paths, the webhooks and the components, by key

	return doc.WriteToFile(to)
}
```
