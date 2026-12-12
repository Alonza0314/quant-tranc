"""Fetch a snapshot of the whole Taiwan market from the TWSE market information system.

Embedded in the Go backend and run as `python3 -I -` with this file on stdin.
Uses only the standard library. Prints one JSON object to stdout:

    {"indexes": [...], "futures": {...} | null}

Each index carries today's one-minute series so the page can draw it. On
failure the reason goes to stderr and the exit code is non-zero.
"""

import json
import sys
import urllib.parse
import urllib.request

MIS = "https://mis.twse.com.tw/stock"
TIMEOUT_SECONDS = 8

# (exchange, channel, short name); the first two also get an intraday series
INDEXES = [
    ("tse", "t00", "加權指數"),
    ("otc", "o00", "櫃買指數"),
    ("tse", "t13", "電子類指數"),
    ("tse", "t17", "金融保險類指數"),
]
CHARTED = {"t00", "o00"}


def get(path, params=None):
    url = f"{MIS}/{path}"
    if params:
        url += "?" + urllib.parse.urlencode(params)
    req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0", "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
        body = json.load(resp)
    if body.get("rtcode", "0000") != "0000":
        raise RuntimeError(f"MIS {path} answered rtcode={body.get('rtcode')} {body.get('rtmessage')}")
    return body


def num(value):
    if value in (None, "", "-"):
        return None
    try:
        return float(value)
    except ValueError:
        return None


def iso_date(d):
    return f"{d[:4]}-{d[4:6]}-{d[6:]}" if d and len(d) == 8 else (d or "")


def with_change(item):
    value, prev = item["value"], item["prevClose"]
    item["change"] = round(value - prev, 2) if value is not None and prev else None
    item["changePercent"] = round((value - prev) / prev * 100, 2) if value is not None and prev else None
    return item


def intraday(ex, ch):
    """One-minute index series and today's turnover (NT$) for t00 / o00."""
    body = get("api/getChartOhlcStatis.jsp", {"ex": ex, "ch": f"{ch}.tw", "fqy": "1"})
    series = []
    for p in body.get("ohlcArray", []):
        value, ts = num(p.get("c")), p.get("ts", "")
        if value is not None and len(ts) >= 4:
            series.append({"time": f"{ts[:2]}:{ts[2:4]}", "value": value})
    turnover = num((body.get("staticObj") or {}).get("tz"))
    return series, turnover


def indexes():
    channels = "|".join(f"{ex}_{ch}.tw" for ex, ch, _ in INDEXES)
    rows = {r.get("c"): r for r in get("api/getStockInfo.jsp", {"ex_ch": channels, "json": "1", "delay": "0"}).get("msgArray", [])}

    out = []
    for ex, ch, name in INDEXES:
        row = rows.get(ch)
        if row is None:
            continue
        item = with_change({
            "code": ch,
            "name": name,
            "market": ex,
            "value": num(row.get("z")),
            "prevClose": num(row.get("y")),
            "open": num(row.get("o")),
            "high": num(row.get("h")),
            "low": num(row.get("l")),
            "turnover": None,
            "series": [],
            "date": iso_date(row.get("d")),
            "time": row.get("t", row.get("%", "")),
        })
        if ch in CHARTED:
            item["series"], item["turnover"] = intraday(ex, ch)
        if item["value"] is None and item["series"]:
            item["value"] = item["series"][-1]["value"]
            with_change(item)
        out.append(item)
    return out


def futures():
    """Near-month TAIEX futures (台指期), day session."""
    rows = get("data/futures_side.txt").get("msgArray", [])
    if not rows:
        return None
    row = rows[0]
    return with_change({
        "code": row.get("c", ""),
        "name": "台指期近月",
        "market": "taifex",
        "value": num(row.get("z")),
        "prevClose": num(row.get("y")),
        "open": None,
        "high": num(row.get("h")),
        "low": num(row.get("l")),
        "turnover": None,
        "series": [],
        "date": iso_date(row.get("d")),
        "time": row.get("t", ""),
    })


def main():
    result = {"indexes": indexes(), "futures": None}
    try:
        result["futures"] = futures()
    except Exception as exc:  # futures are optional: keep the index snapshot
        print(f"futures skipped: {exc}", file=sys.stderr)
    json.dump(result, sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(f"{type(exc).__name__}: {exc}", file=sys.stderr)
        sys.exit(1)
