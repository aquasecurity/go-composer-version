package main

import (
	"fmt"
	"log"

	composer "github.com/aquasecurity/go-composer-version/pkg"
)

func main() {
	v1, err := composer.NewVersion("2.4.6")
	if err != nil {
		log.Fatal(err)
	}

	v2, err := composer.NewVersion("2.4.6-p1")
	if err != nil {
		log.Fatal(err)
	}

	// Comparison example. There is also GreaterThan, Equal, and just
	// a simple Compare that returns an int allowing easy >=, <=, etc.
	if v1.LessThan(v2) {
		fmt.Printf("%s is less than %s", v1, v2)
	}
}
