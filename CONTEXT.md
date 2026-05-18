---
context: img-describe
---

## Glossary

**query** — the natural-language question passed as the first positional argument, sent to the model alongside the image.

**image source** — the image or images supplied to the tool: either a single image via stdin, or one or more file paths as positional arguments after the query. Stdin and file paths are mutually exclusive. At least one image source must be provided.

**image type** — the format of an image, expressed as a short extension (`jpeg`, `png`, `gif`, `webp`, `svg`). Required when the image source is stdin; must not be provided when images are given as file paths (the extension is used instead). SVG images are rasterized to PNG before being sent to the model.
