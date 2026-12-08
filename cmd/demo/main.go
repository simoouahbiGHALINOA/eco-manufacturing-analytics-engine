package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-manufacturing-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "job", Priority: 5},
		{ID: "secondary", Action: "job", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Manufacturing operations: %v\n", result.Accepted)
}
