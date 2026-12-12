"""Fetch one trading day of the whole Taiwan stock market.

Embedded in the Go backend and run as `python3 -I - YYYY-MM-DD` with this
file on stdin. Uses only the standard library. Prints one JSON object:

    {"date": "2026-12-08", "trading": true, "taiex": 38976.81,
     "rows": [[code, name, market, open, high, low, close, ref, volume,
               turnover, pe, yield, pb], ...]}

ref is the exchange's reference price for the day (the previous close,
adjusted for dividends and splits), so close / ref - 1 is the day's true
return. volume is in board lots (張), turnover in NT$. pe, yield (%) and pb
are null when the exchange has none. Rows cover common stocks and ETFs on
both boards; warrants and other derivatives are left out.

"trading" is false when neither exchange has data for the date (a holiday,
or a day not published yet). "complete" is true only when both exchanges'
quotes and valuations are in: TPEx and the P/E tables publish later in the
afternoon, so a recent day that is not complete should be fetched again.
Failures go to stderr with a non-zero exit.
"""

import json
import re
import sys
import time
import urllib.parse
import urllib.request

TIMEOUT_SECONDS = 20
PAUSE_SECONDS = 1.0  # TWSE blocks clients that send requests back to back
CODE = re.compile(r"^(\d{4}|00\d{2,4}[A-Z]?)$")


def get_json(url, params):
    req = urllib.request.Request(
        url + "?" + urllib.parse.urlencode(params),
        headers={"User-Agent": "Mozilla/5.0", "Accept": "application/json"},
    )
    with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
        return json.load(resp)


def num(value):
    if value is None:
        return None
    text = re.sub(r"<[^>]*>", "", str(value)).replace(",", "").strip()
    if text in ("", "-", "--", "---", "N/A"):
        return None
    try:
        return float(text)
    except ValueError:
        return None


def positive(value):
    v = num(value)
    return v if v and v > 0 else None


def clean_sign(sign):
    return re.sub(r"<[^>]*>", "", sign or "").strip()


def ex_marker(sign):
    """True on an ex-rights or ex-dividend day: TWSE prints "X" (with a
    change of 0.00), TPEx prints 除息, 除權 or 除權息 (with no number)."""
    sign = clean_sign(sign)
    return "X" in sign or "除" in sign


def reference(close, sign, diff, ex_ref=None):
    """Reference price from the close and the exchange's signed change.

    On an ex-rights day the change is not given, so the exchange's own
    ex-rights reference price (ex_ref) is used; None when it is missing."""
    if close is None:
        return None
    if ex_marker(sign):
        return ex_ref
    if diff is None:
        return None
    sign = clean_sign(sign)
    if "+" in sign:
        return round(close - diff, 4)
    if "-" in sign:
        return round(close + diff, 4)
    return close


def ex_rights(url, params, code_field, ref_field):
    """Reference prices of the stocks going ex-rights on one date, by code."""
    time.sleep(PAUSE_SECONDS)
    body = get_json(url, params)
    out = {}
    # TPEx wraps its table in "tables", TWSE does not
    for table in body.get("tables") or [body]:
        fields = table.get("fields") or []
        if code_field not in fields or ref_field not in fields:
            continue
        ci, ri = fields.index(code_field), fields.index(ref_field)
        for r in table.get("data") or []:
            ref = positive(r[ri])
            if ref:
                out[r[ci].strip()] = ref
    return out


def twse(date):
    ymd = date.replace("-", "")
    body = get_json("https://www.twse.com.tw/rwd/zh/afterTrading/MI_INDEX",
                    {"date": ymd, "type": "ALLBUT0999", "response": "json"})
    if body.get("stat") != "OK":
        return None, None, []
    taiex = None
    quotes = None
    for table in body.get("tables", []):
        title = table.get("title", "")
        if taiex is None and "價格指數" in title:
            for r in table.get("data", []):
                if r[0].strip() == "發行量加權股價指數":
                    taiex = num(r[1])
        if "每日收盤行情" in title:
            quotes = table
    if quotes is None:
        return None, None, []

    time.sleep(PAUSE_SECONDS)
    val = get_json("https://www.twse.com.tw/rwd/zh/afterTrading/BWIBBU_d",
                   {"date": ymd, "selectType": "ALL", "response": "json"})
    ratios = {}
    if val.get("stat") == "OK":
        idx = {f: i for i, f in enumerate(val.get("fields", []))}
        for r in val.get("data", []):
            ratios[r[0].strip()] = (positive(r[idx["本益比"]]), num(r[idx["殖利率(%)"]]), positive(r[idx["股價淨值比"]]))

    data = [r for r in quotes.get("data", []) if CODE.match(r[0].strip()) and positive(r[8]) is not None]
    ex_refs = {}
    if any(ex_marker(r[9]) for r in data):
        ex_refs = ex_rights("https://www.twse.com.tw/rwd/zh/exRight/TWT49U",
                            {"startDate": ymd, "endDate": ymd, "response": "json"}, "股票代號", "除權息參考價")

    rows = []
    for r in data:
        code = r[0].strip()
        o, h, l, c = positive(r[5]), positive(r[6]), positive(r[7]), positive(r[8])
        pe, dy, pb = ratios.get(code, (positive(r[15]) if len(r) > 15 else None, None, None))
        rows.append([code, r[1].strip(), "tse", o, h, l, c, reference(c, r[9], num(r[10]), ex_refs.get(code)),
                     round((num(r[2]) or 0) / 1000), num(r[4]) or 0, pe, dy, pb])
    return True, taiex, rows


def tpex(date):
    roc = date.replace("-", "/")
    body = get_json("https://www.tpex.org.tw/www/zh-tw/afterTrading/dailyQuotes", {"date": roc, "response": "json"})
    tables = body.get("tables") or []
    if not tables or not tables[0].get("data"):
        return None, []
    quotes = tables[0]

    time.sleep(PAUSE_SECONDS)
    pe_body = get_json("https://www.tpex.org.tw/www/zh-tw/afterTrading/peQryDate", {"date": roc, "response": "json"})
    ratios = {}
    for table in pe_body.get("tables") or []:
        idx = {f: i for i, f in enumerate(table.get("fields", []))}
        if "本益比" not in idx:
            continue
        for r in table.get("data", []):
            ratios[r[0].strip()] = (positive(r[idx["本益比"]]), num(r[idx["殖利率(%)"]]), positive(r[idx["股價淨值比"]]))

    def change(r):
        text = (r[3] or "").strip()
        sign = "+" if text.startswith("+") else "-" if text.startswith("-") else text
        return sign, num(text.lstrip("+-"))

    data = [r for r in quotes["data"] if CODE.match(r[0].strip()) and positive(r[2]) is not None and positive(r[4]) is not None]
    ex_refs = {}
    if any(ex_marker(change(r)[0]) for r in data):
        ex_refs = ex_rights("https://www.tpex.org.tw/www/zh-tw/bulletin/exDailyQ",
                            {"startDate": roc, "endDate": roc, "response": "json"}, "代號", "除權息參考價")

    rows = []
    for r in data:
        code = r[0].strip()
        o, h, l, c = positive(r[4]), positive(r[5]), positive(r[6]), positive(r[2])
        sign, diff = change(r)
        pe, dy, pb = ratios.get(code, (None, None, None))
        rows.append([code, r[1].strip(), "otc", o, h, l, c, reference(c, sign, diff, ex_refs.get(code)),
                     round((num(r[8]) or 0) / 1000), num(r[9]) or 0, pe, dy, pb])
    return True, rows


def main(date):
    tse_ok, taiex, tse_rows = twse(date)
    time.sleep(PAUSE_SECONDS)
    otc_ok, otc_rows = tpex(date)
    rows = tse_rows + otc_rows
    valued = {r[2] for r in rows if r[10] is not None or r[11] is not None}
    json.dump({
        "date": date,
        "trading": bool(tse_ok or otc_ok),
        "complete": bool(tse_ok and otc_ok and valued == {"tse", "otc"}),
        "taiex": taiex,
        "rows": rows,
    }, sys.stdout, ensure_ascii=False, separators=(",", ":"))


if __name__ == "__main__":
    try:
        if len(sys.argv) != 2 or not re.match(r"^\d{4}-\d{2}-\d{2}$", sys.argv[1]):
            raise SystemExit("usage: YYYY-MM-DD")
        main(sys.argv[1])
    except Exception as exc:
        print(f"{type(exc).__name__}: {exc}", file=sys.stderr)
        sys.exit(1)
