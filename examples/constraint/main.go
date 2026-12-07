package main

import (
	"fmt"
	"log"

	composer "github.com/aquasecurity/go-composer-version/pkg"
)

func main() {
	v, err := composer.NewVersion("2.1.0")
	if err != nil {
		log.Fatal(err)
	}

	c, err := composer.NewConstraints(">= 1.0, < 1.4 || > 2.0")
	if err != nil {
		log.Fatal(err)
	}

	if c.Check(v) {
		fmt.Printf("%s satisfies constraints '%s'", v, c)
	}
}
