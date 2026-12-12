"""Fetch one stock's detail data for the stock page.

Embedded in the Go backend and run with this file on stdin. Uses only the
standard library. Two commands:

    python3 -I - detail CODE
        {"found": bool, "code", "name", "market", "industry",
         "daily": [...], "valuation": {...} | null, "profile": {...} | null}
        Daily bars cover about the last four months, from TWSE (listed) or
        TPEx (OTC). Valuation and profile come from their open data.

    python3 -I - intraday CODE MARKET
        {"date", "series": [{"time": "HH:MM", "value"}]}
        One-minute closes of the latest session from Yahoo Finance, the only
        free source of per-stock intraday data. MARKET is tse or otc.

On failure the reason goes to stderr and the exit code is non-zero.
"""

import datetime
import json
import sys
import time
import urllib.parse
import urllib.request

TIMEOUT_SECONDS = 10
MONTHS_OF_DAILY = 4
TAIPEI = datetime.timezone(datetime.timedelta(hours=8))

# TWSE / TPEx industry codes (產業別)
INDUSTRIES = {
    "01": "水泥工業", "02": "食品工業", "03": "塑膠工業", "04": "紡織纖維", "05": "電機機械",
    "06": "電器電纜", "08": "玻璃陶瓷", "09": "造紙工業", "10": "鋼鐵工業", "11": "橡膠工業",
    "12": "汽車工業", "14": "建材營造", "15": "航運業", "16": "觀光餐旅", "17": "金融保險",
    "18": "貿易百貨", "19": "綜合", "20": "其他", "21": "化學工業", "22": "生技醫療業",
    "23": "油電燃氣業", "24": "半導體業", "25": "電腦及週邊設備業", "26": "光電業",
    "27": "通信網路業", "28": "電子零組件業", "29": "電子通路業", "30": "資訊服務業",
    "31": "其他電子業", "32": "文化創意業", "33": "農業科技業", "34": "電子商務",
    "35": "綠能環保", "36": "數位雲端", "37": "運動休閒", "38": "居家生活", "91": "存託憑證",
}


def get_json(url, params=None):
    if params:
        url += "?" + urllib.parse.urlencode(params)
    req = urllib.request.Request(url, headers={"User-Agent": "Mozilla/5.0", "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT_SECONDS) as resp:
        return json.load(resp)


def num(value):
    if value is None:
        return None
    value = str(value).replace(",", "").strip()
    if value in ("", "-", "--", "---", "X0.00"):
        return None
    try:
        return float(value)
    except ValueError:
        return None


def roc_date(text):
    """ROC dates: "115/12/01", "115年12月01日" or "1151208" -> "2026-12-01"."""
    digits = "".join(c if c.isdigit() else " " for c in text).split()
    if len(digits) == 1 and len(digits[0]) == 7:
        digits = [digits[0][:3], digits[0][3:5], digits[0][5:]]
    y, m, d = (int(x) for x in digits[:3])
    return f"{y + 1911:04d}-{m:02d}-{d:02d}"


def month_starts(n):
    today = datetime.datetime.now(TAIPEI).date().replace(day=1)
    out = []
    for _ in range(n):
        out.append(today)
        today = (today - datetime.timedelta(days=1)).replace(day=1)
    return list(reversed(out))


def lookup(code):
    """Name and board (tse / otc) from the live quote system."""
    body = get_json("https://mis.twse.com.tw/stock/api/getStockInfo.jsp",
                    {"ex_ch": f"tse_{code}.tw|otc_{code}.tw", "json": "1", "delay": "0"})
    for row in body.get("msgArray", []):
        if row.get("c") == code:
            return row.get("n", code), row.get("ex", "tse")
    return None, None


def daily_tse(code):
    bars = []
    for i, month in enumerate(month_starts(MONTHS_OF_DAILY)):
        if i:
            time.sleep(0.3)  # TWSE blocks clients that fire requests back to back
        body = get_json("https://www.twse.com.tw/exchangeReport/STOCK_DAY",
                        {"response": "json", "date": month.strftime("%Y%m01"), "stockNo": code})
        for r in body.get("data") or []:
            o, h, l, c = num(r[3]), num(r[4]), num(r[5]), num(r[6])
            if None in (o, h, l, c):
                continue  # no trade that day
            bars.append({"date": roc_date(r[0]), "open": o, "high": h, "low": l, "close": c,
                         "volume": round((num(r[1]) or 0) / 1000)})  # shares -> 張
    return bars


def daily_otc(code):
    bars = []
    for i, month in enumerate(month_starts(MONTHS_OF_DAILY)):
        if i:
            time.sleep(0.3)
        body = get_json("https://www.tpex.org.tw/www/zh-tw/afterTrading/tradingStock",
                        {"code": code, "date": month.strftime("%Y/%m/01"), "response": "json"})
        for table in body.get("tables") or []:
            for r in table.get("data") or []:
                o, h, l, c = num(r[3]), num(r[4]), num(r[5]), num(r[6])
                if None in (o, h, l, c):
                    continue
                bars.append({"date": roc_date(r[0]), "open": o, "high": h, "low": l, "close": c,
                             "volume": round(num(r[1]) or 0)})  # already 張
    return bars


def valuation(code, market):
    if market == "tse":
        rows = get_json("https://openapi.twse.com.tw/v1/exchangeReport/BWIBBU_ALL")
        row = next((r for r in rows if r.get("Code") == code), None)
        if row is None:
            return None
        return {"date": roc_date(row["Date"]), "pe": num(row.get("PEratio")),
                "dividendYield": num(row.get("DividendYield")), "pb": num(row.get("PBratio"))}
    rows = get_json("https://www.tpex.org.tw/openapi/v1/tpex_mainboard_peratio_analysis")
    row = next((r for r in rows if r.get("SecuritiesCompanyCode") == code), None)
    if row is None:
        return None
    return {"date": roc_date(row["Date"]), "pe": num(row.get("PriceEarningRatio")),
            "dividendYield": num(row.get("YieldRatio")), "pb": num(row.get("PriceBookRatio"))}


def ymd(text):
    text = (text or "").strip()
    return f"{text[:4]}-{text[4:6]}-{text[6:]}" if len(text) == 8 and text.isdigit() else None


def profile(code, market):
    """Company facts; ETFs and other funds have none."""
    if market == "tse":
        rows = get_json("https://openapi.twse.com.tw/v1/opendata/t187ap03_L")
        r = next((x for x in rows if x.get("公司代號") == code), None)
        if r is None:
            return None
        return {"fullName": r.get("公司名稱", "").strip(), "industryCode": r.get("產業別", "").strip(),
                "chairman": r.get("董事長", "").strip(), "listedOn": ymd(r.get("上市日期")),
                "foundedOn": ymd(r.get("成立日期")), "capital": num(r.get("實收資本額")),
                "website": (r.get("網址") or "").strip(), "address": r.get("住址", "").strip()}
    rows = get_json("https://www.tpex.org.tw/openapi/v1/mopsfin_t187ap03_O")
    r = next((x for x in rows if x.get("SecuritiesCompanyCode") == code), None)
    if r is None:
        return None
    return {"fullName": r.get("CompanyName", "").strip(), "industryCode": r.get("SecuritiesIndustryCode", "").strip(),
            "chairman": r.get("Chairman", "").strip(), "listedOn": ymd(r.get("DateOfListing")),
            "foundedOn": ymd(r.get("DateOfIncorporation")), "capital": num(r.get("Paidin.Capital.NTDollars")),
            "website": (r.get("WebAddress") or "").strip(), "address": r.get("Address", "").strip()}


def optional(fn, *args):
    try:
        return fn(*args)
    except Exception as exc:  # a missing extra must not hide the rest of the page
        print(f"{fn.__name__} skipped: {exc}", file=sys.stderr)
        return None


def detail(code):
    name, market = lookup(code)
    if name is None:
        return {"found": False, "code": code}
    daily = daily_tse(code) if market == "tse" else daily_otc(code)
    prof = optional(profile, code, market)
    industry = INDUSTRIES.get(prof["industryCode"], "") if prof else ""
    if prof:
        del prof["industryCode"]
    return {"found": True, "code": code, "name": name, "market": market, "industry": industry,
            "daily": daily, "valuation": optional(valuation, code, market), "profile": prof}


def intraday(code, market):
    symbol = f"{code}.{'TWO' if market == 'otc' else 'TW'}"
    body = get_json(f"https://query1.finance.yahoo.com/v8/finance/chart/{urllib.parse.quote(symbol)}",
                    {"interval": "1m", "range": "1d"})
    result = (body.get("chart", {}).get("result") or [None])[0]
    if not result:
        return {"date": "", "series": []}
    closes = result["indicators"]["quote"][0].get("close") or []
    series, date = [], ""
    for ts, close in zip(result.get("timestamp") or [], closes):
        if close is None:
            continue
        t = datetime.datetime.fromtimestamp(ts, TAIPEI)
        if not (9 * 60 <= t.hour * 60 + t.minute <= 13 * 60 + 30):
            continue
        date = t.strftime("%Y-%m-%d")
        series.append({"time": t.strftime("%H:%M"), "value": round(close, 4)})
    return {"date": date, "series": series}


def main(argv):
    if len(argv) == 2 and argv[0] == "detail":
        result = detail(argv[1])
    elif len(argv) == 3 and argv[0] == "intraday":
        result = intraday(argv[1], argv[2])
    else:
        raise SystemExit("usage: detail CODE | intraday CODE MARKET")
    json.dump(result, sys.stdout, ensure_ascii=False)


if __name__ == "__main__":
    try:
        main(sys.argv[1:])
    except Exception as exc:
        print(f"{type(exc).__name__}: {exc}", file=sys.stderr)
        sys.exit(1)
