#!/usr/bin/env python3
import argparse
import json
import re
import sys
from pathlib import Path

APP = Path(__file__).resolve().parent.parent
PAGES = (
    "mobile-app-copy.md",
    "mobile-app-copy-resume.md",
    "mobile-app-copy-content.md",
    "mobile-app-copy-publish.md",
    "mobile-app-copy-library.md",
)
AWAITING = APP / "scripts/copy-awaiting-spec.md"
LOCALES = ("vi", "en")
COUNTS = {
    "a", "c", "cap", "count", "days", "filtered", "index", "length", "limit",
    "maximum", "n", "number", "page", "position", "r", "real", "seconds",
    "total",
}
RESERVED = {"new": "next"}
ROW = re.compile(r"^\| `([a-z][A-Za-z0-9]*)(?:\(([^)]*)\))?`\s*\|(.*)\|\s*$")


def message(text, names):
    text = text.strip().replace("\\|", "|").replace("'", "''")
    for name in names:
        if name in RESERVED:
            text = text.replace(f"{{{name}}}", f"{{{RESERVED[name]}}}")
    return text


def read_tables(pages):
    found = {locale: {"@@locale": locale} for locale in LOCALES}
    for page in pages:
        for number, line in enumerate(page.read_text("utf-8").splitlines(), 1):
            row = ROW.match(line)
            if row is None:
                continue
            key = row[1]
            names = [name.strip() for name in (row[2] or "").split(",") if name]
            cells = re.split(r"(?<!\\)\|", row[3])
            if len(cells) != len(LOCALES) or not all(c.strip() for c in cells):
                raise ValueError(f"{page.name}:{number}: expected two strings")
            if key in found["vi"]:
                raise ValueError(f"{page.name}:{number}: {key} is repeated")
            for locale, cell in zip(LOCALES, cells):
                found[locale][key] = message(cell, names)
            if not names:
                continue
            placeholders = {}
            for name in names:
                counted = name in COUNTS or any(
                    f"{{{name}, plural" in cell for cell in cells
                )
                kind = {"type": "int" if counted else "String"}
                if counted and any(f"{{{name}}}" in cell for cell in cells):
                    kind["format"] = "decimalPattern"
                placeholders[RESERVED.get(name, name)] = kind
            found["vi"][f"@{key}"] = {"placeholders": placeholders}
    return found


def main():
    parser = argparse.ArgumentParser()
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--write", action="store_true")
    mode.add_argument("--check", action="store_true")
    parser.add_argument(
        "--copy-dir", type=Path, default=APP.parent.parent / "docs/design/ui"
    )
    options = parser.parse_args()
    tables = read_tables(
        [*(options.copy_dir / page for page in PAGES), AWAITING]
    )
    stale = False
    for locale in LOCALES:
        path = APP / "lib/l10n" / f"app_{locale}.arb"
        wanted = json.dumps(tables[locale], ensure_ascii=False, indent=2) + "\n"
        if options.write:
            path.write_text(wanted, "utf-8")
        elif not path.exists() or path.read_text("utf-8") != wanted:
            print(f"{path.name} differs from the copy tables", file=sys.stderr)
            stale = True
    count = sum(not key.startswith("@") for key in tables["en"])
    print(f"{count} messages in {len(LOCALES)} languages")
    return 1 if stale else 0


if __name__ == "__main__":
    sys.exit(main())
