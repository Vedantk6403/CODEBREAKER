package main

import (
	"flag"
	"fmt"
	"os"

	"codebreaker/internal/engine"
	"codebreaker/internal/utils"
)

func main() {
	// Setup command-line flags
	target := flag.String("target", "", "Target hash or file to break")
	threads := flag.Int("threads", 4, "Number of concurrent workers")
	verbose := flag.Bool("v", false, "Enable verbose output")
	flag.Parse()

	if *target == "" {
		fmt.Println("Error: Target is required.")
		flag.Usage()
		os.Exit(1)
	}

	utils.LogInfo(fmt.Sprintf("Starting codebreaker against target: %s", *target), *verbose)
	utils.LogInfo(fmt.Sprintf("Spinning up %d workers...", *threads), *verbose)

	// Initialize and run the core engine
	runner := engine.NewEngine(*target, *threads)
	err := runner.Start()
	if err != nil {
		fmt.Printf("Execution failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Execution completed.")
}