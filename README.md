# img-describe

A CLI tool that answers questions about images using the Claude vision API.

## Prerequisites

- Go 1.26+
- An Anthropic API key set as `ANTHROPIC_API_KEY`

## Build

```sh
task build
```

## Usage

```
img-describe [--img-type TYPE] QUERY [FILE]
```

The image can be supplied in two ways:

**From a file:**
```sh
img-describe "What is in this image?" photo.jpg
```

**From stdin** (requires `--img-type`):
```sh
cat photo.png | img-describe --img-type png "Describe the colours"
```

Supported image types: `jpeg`, `png`, `gif`, `webp`.

The answer is streamed to stdout. Errors go to stderr.

## Exit codes

| Code | Meaning |
|------|---------|
| 0    | Success |
| 1    | Error (missing key, bad arguments, API failure) |
