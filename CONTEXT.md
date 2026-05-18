---
context: img-describe
---

## Glossary

**query** — the natural-language question passed as the first positional argument, sent to the model alongside the image.

**image source** — the image supplied to the tool, either via stdin or as a file path (the second positional argument). Exactly one must be provided; supplying both is an error.

**image type** — the format of the image, expressed as a short extension (`jpeg`, `png`, `gif`, `webp`, `svg`). Required when the image source is stdin; must not be provided when the image source is a file path (the extension is used instead). SVG images are rasterized in-process (no external processes) to PNG before being sent to the model.
