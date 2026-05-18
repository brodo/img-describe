package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

func main() {
	imgType := flag.String("img-type", "", "image type (jpeg, png, gif, webp) — required when reading from stdin")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: img-describe [--img-type TYPE] QUERY [FILE]")
		os.Exit(1)
	}

	query := args[0]
	var filePath string
	if len(args) > 1 {
		filePath = args[1]
	}

	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		fmt.Fprintln(os.Stderr, "error: ANTHROPIC_API_KEY is not set")
		os.Exit(1)
	}

	stdinStat, err := os.Stdin.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to stat stdin: %v\n", err)
		os.Exit(1)
	}
	stdinHasData := (stdinStat.Mode() & os.ModeCharDevice) == 0

	switch {
	case stdinHasData && filePath != "":
		fmt.Fprintln(os.Stderr, "error: cannot use both stdin and a file path")
		os.Exit(1)
	case stdinHasData && *imgType == "":
		fmt.Fprintln(os.Stderr, "error: --img-type is required when reading from stdin")
		os.Exit(1)
	case !stdinHasData && filePath == "":
		fmt.Fprintln(os.Stderr, "error: no image source; pipe an image to stdin or pass a file path")
		os.Exit(1)
	case filePath != "" && *imgType != "":
		fmt.Fprintln(os.Stderr, "error: --img-type cannot be used with a file path")
		os.Exit(1)
	}

	var typeKey string
	if stdinHasData {
		typeKey = *imgType
	} else {
		typeKey = strings.TrimPrefix(strings.ToLower(filepath.Ext(filePath)), ".")
	}

	var imageBytes []byte
	if stdinHasData {
		imageBytes, err = io.ReadAll(os.Stdin)
	} else {
		imageBytes, err = os.ReadFile(filePath)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading image: %v\n", err)
		os.Exit(1)
	}

	if typeKey == "svg" {
		imageBytes, err = svgToPNG(imageBytes)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error rasterizing SVG: %v\n", err)
			os.Exit(1)
		}
		typeKey = "png"
	}

	mimeType := mimeForType(typeKey)
	if mimeType == "" {
		fmt.Fprintln(os.Stderr, "error: unsupported image type; must be one of: jpeg, png, gif, webp, svg")
		os.Exit(1)
	}

	b64 := base64.StdEncoding.EncodeToString(imageBytes)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		cancel()
	}()

	client := anthropic.NewClient()
	stream := client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_6,
		MaxTokens: 8192,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewImageBlockBase64(mimeType, b64),
				anthropic.NewTextBlock(query),
			),
		},
	})

	for stream.Next() {
		event := stream.Current()
		if delta, ok := event.AsAny().(anthropic.ContentBlockDeltaEvent); ok {
			if text, ok := delta.Delta.AsAny().(anthropic.TextDelta); ok {
				fmt.Print(text.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "\nerror: %v\n", err)
		os.Exit(1)
	}
	fmt.Println()
}

func mimeForType(t string) string {
	switch t {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	default:
		return ""
	}
}

func svgToPNG(svgBytes []byte) ([]byte, error) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		return nil, errors.New("rsvg-convert not found; install librsvg (e.g. brew install librsvg or apt install librsvg2-bin)")
	}
	cmd := exec.Command("rsvg-convert", "-f", "png")
	cmd.Stdin = bytes.NewReader(svgBytes)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("rsvg-convert: %s", exitErr.Stderr)
		}
		return nil, err
	}
	return out, nil
}
