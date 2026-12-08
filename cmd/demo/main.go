package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-government-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "process-step", Priority: 5},
		{ID: "secondary", Action: "process-step", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Public administration: %v\n", result.Accepted)
}
