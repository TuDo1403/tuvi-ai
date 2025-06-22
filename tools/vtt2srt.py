#!/usr/bin/env python3
"""
convert_vtt_to_srt.py  –  VTT ➜ SRT for one file *or* a whole folder.

Usage examples
--------------
# one file
python convert_vtt_to_srt.py captions.vtt

# every .vtt inside a folder (non-recursive)
python convert_vtt_to_srt.py path/to/folder

# same, but also walk sub-folders
python convert_vtt_to_srt.py path/to/folder --recursive
"""
import re, sys, argparse
from pathlib import Path

TIME_RE = re.compile(r"(\d{2}:\d{2}:\d{2})\.(\d{3})")


def convert_block(block: str, idx: int) -> str:
    block = TIME_RE.sub(r"\1,\2", block)
    return f"{idx}\n{block.strip()}\n\n"


def convert_file(src: Path, overwrite: bool = False):
    dst = src.with_suffix(".srt")
    if dst.exists() and not overwrite:
        print(f"⚠  {dst.name} exists – skipping (use --overwrite to replace)")
        return
    with src.open(encoding="utf-8") as f:
        lines = f.readlines()

    cues, buf = [], []
    for ln in lines:
        if ln.startswith(("WEBVTT", "NOTE", "STYLE", "REGION")):
            continue
        if ln.strip() == "":
            if buf:
                cues.append("".join(buf))
                buf.clear()
        else:
            buf.append(ln)
    if buf:
        cues.append("".join(buf))  # last cue

    with dst.open("w", encoding="utf-8") as out:
        for i, cue in enumerate(cues, 1):
            out.write(convert_block(cue, i))
    print(f"✔  {src.name}  →  {dst.name}   ({len(cues)} cues)")


def iter_vtt(path: Path, recursive: bool):
    if path.is_file() and path.suffix.lower() == ".vtt":
        yield path
    elif path.is_dir():
        pattern = "**/*.vtt" if recursive else "*.vtt"
        for p in path.glob(pattern):
            if p.is_file():
                yield p


def main():
    parser = argparse.ArgumentParser(
        description="Convert .vtt to .srt (single file or directory)."
    )
    parser.add_argument(
        "path", type=Path, help="Path to a .vtt file or a directory containing them"
    )
    parser.add_argument(
        "--recursive", "-r", action="store_true", help="Walk sub-directories too"
    )
    parser.add_argument(
        "--overwrite", "-f", action="store_true", help="Overwrite existing .srt files"
    )
    args = parser.parse_args()

    targets = list(iter_vtt(args.path, args.recursive))
    if not targets:
        sys.exit("No .vtt files found.")

    for src in targets:
        try:
            convert_file(src, overwrite=args.overwrite)
        except Exception as e:
            print(f"✖  {src.name}: {e}")


if __name__ == "__main__":
    main()
