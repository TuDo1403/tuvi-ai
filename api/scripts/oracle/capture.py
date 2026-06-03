#!/usr/bin/env python3
"""Capture cohoc.net charts as committed golden fixtures for the differential oracle.

Polite: 0.8s between calls, skips fixtures that already exist. Each fixture stores
both the input subject and cohoc's raw response, so the differential can replay the
same subject through our own engine and diff.

Usage:  python3 capture.py            # capture the default sweep
"""
import json, os, time, urllib.parse, urllib.request

OUT = os.path.join(os.path.dirname(__file__), "..", "..", "test", "fixtures", "oracle")
UA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 Chrome/137.0.0.0 Safari/537.36"
NAM_HAN = 2026

# (solarOrLunarYear, month, day, hour, minute, male, solar)
SUBJECTS = [
    (1984, 3, 10, 0, 0, True, True),
    (1985, 5, 22, 3, 0, False, True),
    (1986, 7, 5, 6, 0, True, True),
    (1987, 9, 18, 9, 0, False, True),
    (1988, 11, 30, 12, 0, True, True),
    (1989, 1, 12, 15, 0, False, True),
    (1990, 8, 15, 18, 0, True, True),
    (1991, 2, 25, 21, 0, False, True),
    (1992, 4, 8, 23, 0, True, True),
    (1993, 6, 20, 2, 0, False, True),
    (1995, 10, 1, 7, 0, True, True),
    (2000, 1, 1, 0, 30, False, True),
    (2004, 12, 15, 11, 0, True, True),
    (2010, 6, 6, 14, 0, False, True),
    (1975, 5, 5, 5, 0, False, False),  # lunar input
    (1968, 8, 20, 20, 0, True, True),
]

# Broaden coverage for the M1d differentials (nạp-âm/Cục, Tử-Vi-by-day, star
# placement by year-stem/branch/month/hour) — deterministic spread, solar input.
for _y in range(1994, 2014):
    SUBJECTS.append((_y, (_y % 12) + 1, ((_y * 7) % 28) + 1, (_y * 5) % 24, 0, _y % 2 == 0, True))


def hour_branch(hour):  # canon Tý=0 indexing; matches calendar.HourBranch
    return ((hour + 1) // 2) % 12


def fetch(year, month, day, hour, minute, male, solar):
    params = {
        "version": "20211215", "hoten": "X",
        "isDuong": 1 if solar else 0, "isNam": 1 if male else 0,
        # cohoc reads `gio` in its internal indexing where canon = (gio+8)%12,
        # and for lunar input it uses `gio` (not gioDH); so encode accordingly.
        "gio": (hour_branch(hour) + 4) % 12, "ngay": day, "thang": month, "nam": year,
        "mau": 1, "luuthaitue": 0, "gioDH": hour, "gioDM": minute,
        "kieuls": 0, "namHan": NAM_HAN, "anTuHoa": 1, "check4Hoa": 1, "checkLuuKhac": 1,
    }
    url = "https://tuvi.cohoc.net/Core.html?" + urllib.parse.urlencode(params)
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "*/*"})
    with urllib.request.urlopen(req, timeout=20) as r:
        return json.loads(r.read().decode("utf-8"))


def main():
    os.makedirs(OUT, exist_ok=True)
    done = 0
    for i, s in enumerate(SUBJECTS):
        year, month, day, hour, minute, male, solar = s
        name = f"{i:02d}-{year}-{month:02d}-{day:02d}-{'M' if male else 'F'}-{'S' if solar else 'L'}.json"
        path = os.path.join(OUT, name)
        if os.path.exists(path):
            print("skip", name); continue
        resp = fetch(*s)
        fixture = {
            "input": {
                "year": year, "month": month, "day": day, "hour": hour,
                "minute": minute, "male": male, "solar": solar, "namHan": NAM_HAN,
            },
            "cohoc": resp,
        }
        with open(path, "w", encoding="utf-8") as f:
            json.dump(fixture, f, ensure_ascii=False, indent=1)
        menh = resp.get("Info", {}).get("VTMenh")
        cuc = resp.get("Info", {}).get("Cuc")
        print(f"ok  {name}  VTMenh={menh} Cuc={cuc!r}")
        done += 1
        time.sleep(0.8)
    print(f"\ncaptured {done} new fixtures into {os.path.relpath(OUT)}")


if __name__ == "__main__":
    main()
