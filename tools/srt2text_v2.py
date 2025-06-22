#!/usr/bin/env python3
"""
srt2text.py – clean transcript extractor (v2)
Usage: python srt2text.py input.srt [output.txt]
"""
import re, sys
from pathlib import Path

TIMECODE = re.compile(r"\d{2}:\d{2}:\d{2},\d{3}\s+-->\s+\d{2}:\d{2}:\d{2},\d{3}")
TAG      = re.compile(r"<[^>]+>")                 # anything between < … >

def srt_to_text(src: Path) -> str:
    out, prev = [], None
    skip = ("Kind:", "Language:")
    with src.open(encoding="utf-8", errors="ignore") as f:
        for raw in f:
            line = raw.strip()

            # --- NEW: skip header lines
            if line.startswith(skip):
                continue

            if (not line or line.isdigit()
                or TIMECODE.match(line)):
                continue

            clean = TAG.sub("", line).strip()
            if not clean or clean == prev:
                continue
            out.append(clean)
            prev = clean

    # --- NEW: join with a single space instead of '\n'
    return " ".join(out)

def main():
    if len(sys.argv) < 2:
        sys.exit("Usage: srt2text.py input.srt [output.txt]")
    src = Path(sys.argv[1])
    if src.suffix.lower() != ".srt" or not src.is_file():
        sys.exit("Error: first argument must be a .srt file")

    text = srt_to_text(src)

    if len(sys.argv) > 2:
        dst = Path(sys.argv[2])
        dst.parent.mkdir(parents=True, exist_ok=True)
        dst.write_text(text, encoding="utf-8")
        print(f"✔  Wrote transcript → {dst}")
    else:
        print(text)

if __name__ == "__main__":
    main()
