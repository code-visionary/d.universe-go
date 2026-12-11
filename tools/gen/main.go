package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "tools/gen: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	mode := fs.String("mode", "all", "generation mode: openapi, webhooks, or all")
	openapiPath := fs.String("openapi", "../../spec/dapp-api-universe.yml", "path to OpenAPI 3.1 YAML spec")
	webhooksPath := fs.String("webhooks", "../../spec/dapp-api-universe-webhooks.json", "path to webhooks contract JSON")
	outPath := fs.String("out", "", "output file path (used when mode is openapi or webhooks)")
	apiOutPath := fs.String("api-out", "../../api/types_gen.go", "output path for generated OpenAPI types (mode=all)")
	webhooksOutPath := fs.String("webhooks-out", "../../webhooks/events_gen.go", "output path for generated webhook events (mode=all)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	switch *mode {
	case "openapi":
		target := *outPath
		if target == "" {
			target = *apiOutPath
		}
		src, err := generateOpenAPITypes(*openapiPath)
		if err != nil {
			return fmt.Errorf("generate openapi types: %w", err)
		}
		return writeFileAtomic(target, src)
	case "webhooks":
		target := *outPath
		if target == "" {
			target = *webhooksOutPath
		}
		src, err := generateWebhookEvents(*webhooksPath)
		if err != nil {
			return fmt.Errorf("generate webhook events: %w", err)
		}
		return writeFileAtomic(target, src)
	case "all":
		apiSrc, err := generateOpenAPITypes(*openapiPath)
		if err != nil {
			return fmt.Errorf("generate openapi types: %w", err)
		}
		if err := writeFileAtomic(*apiOutPath, apiSrc); err != nil {
			return err
		}
		whSrc, err := generateWebhookEvents(*webhooksPath)
		if err != nil {
			return fmt.Errorf("generate webhook events: %w", err)
		}
		return writeFileAtomic(*webhooksOutPath, whSrc)
	default:
		return fmt.Errorf("unsupported mode %q (want openapi, webhooks, or all)", *mode)
	}
}

func writeFileAtomic(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
