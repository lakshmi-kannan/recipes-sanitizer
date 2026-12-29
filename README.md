# recipes-sanitizer

Deterministic sanitizer for raw recipe CSVs. No LLM, no translation.

## What it does

- Reads a raw `cuisines.csv`.
- Normalizes metadata columns.
- Parses ingredient blobs into structured `name | quantity | unit` lines.
- Translates common Indian ingredient aliases to English (`aloo → potato`, `jeera → cumin seeds`, etc.).
- Strips preparation descriptors (`chopped`, `shredded`, `cubed`, etc.) and section headers (`Ingredients for the seasoning`).
- Splits instructions into numbered steps.
- Skips clearly non-Indian recipes.
- Writes a sanitized CSV ready for `recipes-translator` and the thindi curator.

## Usage

```bash
./recipes-sanitizer -input cuisines.csv -output cuisines.sanitized.csv
```

## Pipeline

```
cuisines.csv
  → recipes-sanitizer → cuisines.sanitized.csv
  → recipes-translator → cuisines.translated.csv
  → thindi curator → recipes.json
```
