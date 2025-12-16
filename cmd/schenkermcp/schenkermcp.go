package main

import (
	"flag"
	"fmt"
	"os"

	"adoe.dev/schenker-mcp/internal"
	"adoe.dev/schenker-mcp/internal/api"
	"adoe.dev/schenker-mcp/internal/official"
	"adoe.dev/schenker-mcp/internal/unofficial"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var impl api.SchenkerApi
	switch os.Args[1] {
	case "official":
		impl = runOfficial(os.Args[2:])

	case "unofficial":
		impl = runUnofficial(os.Args[2:])

	default:
		fmt.Printf("Unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(1)
	}

	if impl == nil {
		os.Exit(1)
	}

	server := internal.NewServer(impl)
	server.Run()
}

func runOfficial(args []string) api.SchenkerApi {
	officialCmd := flag.NewFlagSet("official", flag.ExitOnError)
	apiKey := officialCmd.String("api-key", "", "API key for official mode")

	err := officialCmd.Parse(args)
	if err != nil {
		return nil
	}

	if *apiKey == "" {
		fmt.Println("Error: --api-key is required for official mode")
		officialCmd.Usage()
		os.Exit(1)
	}

	return official.NewOfficialApi(*apiKey)
}

func runUnofficial(args []string) api.SchenkerApi {
	unofficialCmd := flag.NewFlagSet("unofficial", flag.ExitOnError)
	err := unofficialCmd.Parse(args)
	if err != nil {
		return nil
	}

	return unofficial.NewUnofficialApi()
}

func usage() {
	fmt.Println(`Usage:
  schenker-mcp official --api-key=YOUR_KEY 
  schenker-mcp unofficial
`)
}
