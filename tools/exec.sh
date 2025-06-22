#!/usr/bin/env bash
# batch_srt2text.sh  –  Convert every .srt in a folder to .txt

set -euo pipefail

if [[ $# -lt 2 ]]; then
    echo "Usage: $0 <srt_folder> <output_folder>"
    exit 1
fi

SRT_DIR=$1 # folder that holds the .srt files
OUT_DIR=$2 # folder that will receive the .txt files

mkdir -p "$OUT_DIR" # create output folder if it does not exist

# ▶ Loop over every *.srt (non‑recursive – change below for recursion)
for FILE in "$SRT_DIR"/*.srt; do
    [[ -e "$FILE" ]] || continue # skip if no match

    NAME=$(basename -- "$FILE") # e.g. "movie.srt"
    STEM="${NAME%.*}"           # -> "movie"
    echo "Processing $FILE..., outputting to $OUT_DIR/${STEM}.txt"

    python tools/srt2text_v2.py \
        "$FILE" \
        "$OUT_DIR/${STEM}.txt"
done
