"""Fetch near-real-time quotes from the TWSE market information system (MIS).

Embedded in the Go backend and run as `python3 -I - CODE [CODE ...]` with this
file on stdin. Uses only the standard library. Each code is queried on both the
listed (tse) and OTC (otc) boards; MIS answers only for the board it trades on.

Prints one JSON object to stdout:
    {"quotes": [{...}, ...]}
On failure it writes the reason to stderr and exits non-zero.
"""

import json
import sys
import urllib.parse
import urllib.request

MIS_URL = "https://mis.twse.com.tw/stock/api/getStockInfo.jsp"
# MIS rejects very long queries; each code takes two channels (tse + otc)
CHANNELS_PER_REQUEST = 60
TIMEOUT_SECONDS = 8


def num(value):
    """MIS sends prices as strings such as "2115.0000"; "-" or "" means none."""
    if value in (None, "", "-"):
        return None
    try:
        return float(value)
    except ValueError:
        return None


def first_level(levels):
    """Best bid or ask from a "p1_p2_p3_" list."""
    if not levels:
        return None
    return num(levels.split("_")[0])


def book(prices, volumes):
    """Five order-book levels from MIS's "p1_p2_" prices and "v1_v2_" volumes (張)."""
    out = []
    for p, v in zip((prices or "").split("_"), (volumes or "").split("_")):
        price = num(p)
        if price:
            out.append({"price": price, "volume": int(v) if v.isdigit() else 0})
    return out


def fetch(channels):
    query = urllib.parse.urlencode({"ex_ch": "|".join(channels), "json": "1", "delay": "0"})
    req = urllib.request.Request(
        f"{MIS_URL}?{query}",
        headers={"User-Agent": "Mozilla/5.0", "Accept": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
        body = json.load(resp)
    if body.get("rtcode") != "0000":
        raise RuntimeError(f"MIS answered rtcode={body.get('rtcode')} {body.get('rtmessage')}")
    return body.get("msgArray", [])


def normalise(row):
    prev_close = num(row.get("y"))
    bid = first_level(row.get("b"))
    ask = first_level(row.get("a"))
    # "z" is the last trade price, but MIS leaves it "-" between snapshots;
    # fall back to the latest trade record, then the order book
    price = num(row.get("z"))
    if price is None:
        price = num((row.get("trade") or {}).get("z"))
    traded = price is not None
    if price is None and bid and ask:
        price = round((bid + ask) / 2, 4)
    if price is None:
        price = prev_close

    change = None
    change_pct = None
    if price is not None and prev_close:
        change = round(price - prev_close, 4)
        change_pct = round(change / prev_close * 100, 2)

    date = row.get("d", "")
    if len(date) == 8:
        date = f"{date[:4]}-{date[4:6]}-{date[6:]}"

    volume = row.get("v")
    return {
        "code": row.get("c", ""),
        "name": row.get("n", ""),
        "market": row.get("ex", ""),
        "price": price,
        "traded": traded,
        "prevClose": prev_close,
        "open": num(row.get("o")),
        "high": num(row.get("h")),
        "low": num(row.get("l")),
        "change": change,
        "changePercent": change_pct,
        "volume": int(volume) if volume and volume.isdigit() else 0,
        "bid": bid,
        "ask": ask,
        "bids": book(row.get("b"), row.get("g")),
        "asks": book(row.get("a"), row.get("f")),
        "limitUp": num(row.get("u")),
        "limitDown": num(row.get("w")),
        "date": date,
        "time": row.get("t", row.get("%", "")),
    }


def main(codes):
    channels = []
    for code in codes:
        channels += [f"tse_{code}.tw", f"otc_{code}.tw"]

    quotes = {}
    for i in range(0, len(channels), CHANNELS_PER_REQUEST):
        for row in fetch(channels[i:i + CHANNELS_PER_REQUEST]):
            quote = normalise(row)
            if quote["code"]:
                quotes[quote["code"]] = quote

    json.dump({"quotes": [quotes[c] for c in codes if c in quotes]}, sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    try:
        main(sys.argv[1:])
    except Exception as exc:  # report every failure to Go the same way
        print(f"{type(exc).__name__}: {exc}", file=sys.stderr)
        sys.exit(1)
