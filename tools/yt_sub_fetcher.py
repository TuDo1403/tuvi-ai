#!/usr/bin/env python3
"""youtube_subs_fetcher.py – download auto‑generated subtitles (default 🇻🇳) and
convert to SRT, *resumable* by keeping an archive of processed video IDs.

Highlights
----------
• Skips videos that are private/deleted by using `--ignore-errors`.
• Maintains `subs/.archive.txt` (or custom path) so reruns only touch *new*
  uploads. Add `--refresh` to ignore the archive and redownload everything.
• Uses `--ffmpeg` to point yt-dlp at your binary if PATH is funky.

Usage
-----
    python youtube_subs_fetcher.py CHANNEL_URL [options]

Options
~~~~~~~
    -o, --output DIR          Where .srt files go (default: ./subs)
    -l, --langs vi,en         Comma-separated ISO‑639‑1 codes (default: vi)
    -a, --archive FILE        Video‑ID archive (default: <output>/.archive.txt)
    -r, --refresh             Force redownload even if ID is in archive
    --ffmpeg /path/ffmpeg     Override ffmpeg location

Example – first run (grabs everything):
    python youtube_subs_fetcher.py https://youtube.com/@SomeChannel

Example – later: only pulls new videos 👇
    python youtube_subs_fetcher.py https://youtube.com/@SomeChannel

Example – redownload everything:
    python youtube_subs_fetcher.py https://youtube.com/@SomeChannel --refresh

Dependencies
------------
    pip install yt-dlp
    brew install ffmpeg    # or your OS’s package manager

"""

import argparse
import sys
from pathlib import Path
import yt_dlp as ytdlp


def parse_args():
    ap = argparse.ArgumentParser(description="Fetch auto subtitles from a channel")
    ap.add_argument("channel", help="YouTube channel/playlist/url/@handle/ID")
    ap.add_argument("-o", "--output", default="subs", help="Output directory")
    ap.add_argument("-l", "--langs", default="vi", help="Comma list of ISO639-1 codes")
    ap.add_argument("-a", "--archive", default=None, help="Path to archive file (default: OUTPUT/.archive.txt)")
    ap.add_argument("-r", "--refresh", action="store_true", help="Redownload even if in archive")
    ap.add_argument("--ffmpeg", help="Path to ffmpeg binary if not in PATH")
    return ap.parse_args()


def main():
    args = parse_args()
    out_dir = Path(args.output)
    out_dir.mkdir(parents=True, exist_ok=True)

    archive_path = Path(args.archive) if args.archive else out_dir / ".archive.txt"

    ytdlp_opts = {
        "ignoreerrors": True,  # keep going on unavailable videos
        "skip_download": True,
        "writesubtitles": True,
        "writeautomaticsub": True,
        "subtitleslangs": args.langs.split(","),
        "subtitlesformat": "srt",
        "outtmpl": {
            "subtitle": f"{out_dir}/%(uploader)s/%(upload_date)s-%(title)s [%(id)s].%(ext)s",
        },
        "ffmpeg_location": args.ffmpeg,
    }

    # Archive: only add if the user doesn’t want refresh
    if not args.refresh:
        ytdlp_opts["download_archive"] = str(archive_path)

    with ytdlp.YoutubeDL(ytdlp_opts) as ydl:
        ydl.download([args.channel])

    print("Done ✔️")


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        sys.exit(1)
