# quant-tranc

量化回測實驗室：給個人用的台股量化交易工具。抓取證交所行情、回測交易規則，每天收盤後產生買賣訊號，再由使用者在券商 App 手動下單。

本專案僅供個人學習與紀錄，不構成投資建議，也不會替你自動下單。

## 功能

| 頁面 | 狀態 | 說明 |
| - | - | - |
| 總覽 | 已完成 | 加權、櫃買指數即時值與今日分鐘走勢、成交金額、類股指數、台指期與價差 |
| 個股 | 已完成 | 側邊欄輸入代號查詢：即時價格、五檔掛單、盤中走勢、近四個月日 K 與均線、本益比／殖利率／股價淨值比、公司資料 |
| 策略與模擬 | 已完成 | 設定總資金與零股；策略庫（趨勢、動能、價值與高股息、均值回歸共 6 個，各附規則、適合市場、風險與出處）；調整參數後用近 3 年全市場資料模擬，與買進持有 0050 比較；套用到每日推薦並分配資金比例 |
| 今日推薦 | 已完成 | 每天收盤後掃描全部上市櫃股票，列出每個套用策略要買的股票、原因、建議股數，以及持股中觸發出場條件要賣的 |
| 我的持股 | 已完成 | 記錄實際成交，盤中即時損益；每筆持股依自己所屬策略的規則（停損、停利、最長持有天數、策略出場條件）判斷何時賣 |

營收成長策略需要月營收的歷史資料，證交所開放資料只有最新一期，尚未加入。

本專案只產生建議，下單由使用者自己在券商 App 完成。

## 架構

- 後端：Go（gin），同時提供 `/api` 與前端靜態檔案
- 前端：React + Vite + TypeScript，API client 由 `web/openapi.yaml` 產生
- 行情：`web/backend/internal/market/` 下的 Python 腳本（個股報價 `twse_quote.py`、大盤總覽 `twse_market.py`、個股詳細資料 `twse_stock.py`）以 `//go:embed` 內嵌在執行檔中，由後端呼叫 `python3` 執行，只用標準函式庫，不需安裝套件。即時報價來自臺灣證券交易所基本市況報導（MIS，約延遲 5 秒），日 K、估值與公司資料來自證交所與櫃買中心開放資料，個股盤中走勢來自 Yahoo Finance（約延遲 20 分鐘）。後端會快取，避免重複請求被限流
- 歷史資料：`twse_daily.py` 每次抓一天全市場的收盤行情與本益比／殖利率／股價淨值比（證交所與櫃買中心）。後端啟動後在背景補齊近 3 年（第一次約 1.5 小時，可先使用已下載的部分），之後每 30 分鐘檢查是否有新交易日。漲跌用交易所的參考價計算，除權息與分割不會被當成漲跌
- 策略與模擬：`web/backend/internal/quant/`。收盤後判斷、隔天開盤成交；扣手續費 0.1425%（整股最低 20 元）與賣出證交稅 0.3%；股利再投入
- 資料庫：bbolt（歷史資料以 gzip 壓縮存放，約 70 MB）

## 開發環境

| 工具 | 版本 |
| - | - |
| OS | Ubuntu 25.04 |
| go | 1.26.2 |
| python | 3.10 以上 |
| nodejs | v22.23.3 |
| yarn | 1.22.22 |

## Make

| 用途 | 指令 |
| - | - |
| 建置後端與前端 | `make` |
| 只建置後端 | `make backend` |
| 只建置前端 | `make frontend` |
| 執行 | `make run` |
| 整理 Go 依賴 | `make tidy` |
| Lint | `make lint` |
| 產生前端 API client | `make openapi` |
| Docker 映像檔 | `make docker` |
| 清除（build 與資料庫） | `make clean` |

`make` 會把後端執行檔 `build/quant-tranc` 與前端資源放在 `build` 目錄。

## 執行

設定檔：[config.yaml](./config.yaml)。對外開放前請修改登入帳密與 `jwt.secret`。`history.days` 決定保留多少天的歷史資料。

```bash
make run
```

預設在 <http://localhost:8888>，帳號 `admin`、密碼 `0000`。

## Docker Compose

1. 檢查設定 `./docker/config.yaml`，例如登入帳密：

    ```yaml
    username: "admin"
    password: "0000"
    ```

    其他設定若有更動，也要同步修改 `docker-compose.yaml`。

2. 啟動：

    ```bash
    cd docker
    docker compose up -d
    ```

    資料庫預設存放在 `/var/lib/quant-tranc/db`，由 compose 掛載。映像檔已包含執行行情腳本所需的 `python3`。
