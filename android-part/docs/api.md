# Android 原生功能同後端 API

[Android 安裝同首次連接](../README.md) · [專案首頁](../../README_HK.md)

App 以 OkHttp 4.12.0 同 Socket.IO Java 2.1.1 連去用戶喺「網站設定」儲存嘅 `LiuLianWEB`。網站處理登入、群組、檔案權限、遠端主機清單同功能開關。

## 功能對照

| 功能 | App 操作 | 網站端點 |
| --- | --- | --- |
| 帳戶 | 登入、註冊、登出、改名、改密碼、條款、Discord 帳戶連結同解除 | `/api/auth/*` |
| R6 | 抽地圖、幹員同裝備，查幹員資料 | `/api/roller/*` |
| 活動 | 建立活動、揀日期及通知頻道、報名、取消同查候補 | `/api/events`, `/api/events/*` |
| 檔案 | 瀏覽、串流上下載、建立資料夾、改名、刪除、多選 ZIP | `/api/files/*` |
| 分享 | 建立或撤銷分享、用分享碼瀏覽、下載單檔或打包 | `/api/files/shares`, `/api/files/shared/*` |
| 檔案權限 | 申請權限，擁有人授權讀取、寫入或分享 | `/api/files/access`, `/api/files/access/request`, `/api/files/permissions` |
| Discord | 管理獲授權伺服器嘅語言、記錄頻道同私人語音觸發頻道 | `/api/guild-manager/guilds`, `/api/guild-manager/guilds/*` |
| 管理台 | 用戶、群組、連線、頁面同活動可見度、排程公告、伺服器同統計 | `/api/admin/*` |
| SSH | 連線、指令、控制鍵、輸出同設定 | `/api/ssh`（WebSocket）、`/api/remote-profile` |
| RDP | 原生畫布、觸控、鍵盤、捲動、全螢幕、命名設定同匯出 `.rdp` | `/socket.io/`、`/api/rdp/*` |
| Chromium | 啟動、導覽、串流畫面、點擊、拖曳、捲動、文字同鍵盤輸入 | `/api/chromium/ws`（WebSocket） |
| VLESS | 產生 VLESS／Clash 設定，再複製或儲存畀相應客戶端使用 | `/api/vless-tunnel/generate` |
| 網站連線 | 查看獲授權服務嘅連線資料，管理員可新增或編輯 | `/api/connections`, `/api/mobile/connections/:slug`, `/api/admin/connections` |

「網站連線」顯示第三方服務嘅資料。要喺 App 內操作其中一項服務，該服務需要有 API 同對應嘅原生介面。網站提供 SFTP、SSH／RDP、Chromium 同 VLESS 後端。

## 部署相容嘅網站版本

部署 `LiuLianWEB` 時，使用該儲存庫嘅建置說明、`docs/API.md` 同 `docs/openapi.json`。保留現有網站環境設定，建置及重啟網站，並一併部署 `shared/website/terms.json` 同 `website-part/frontend/src/lib/rdp/rdpBitmap.mjs`。App 會使用以下合約。

- `GET /api/auth/terms-document` 提供網站同 App 共用嘅條款 JSON。
- `GET /api/mobile/capabilities` 列出 HTTP、WebSocket 同 Socket.IO 功能。`GET /api/mobile/openapi` 提供 OpenAPI 3.0.3 文件。
- `GET /api/mobile/connections/:slug` 提供帳戶獲授權查閱嘅連線資料。
- 原生 RDP 連線以 `infos.bitmapFormat = "rgba"` 要求 RGBA 點陣圖。瀏覽器客戶端可沿用原有事件格式。Chromium 鍵盤輸入接受 `modifiers`（0 至 15）。

喺 App「網站設定」按「檢查完整原生 API」可以核對已連接嘅後端。亦可將 `SITE_URL` 設為自己部署嘅 HTTPS 根網址，用以下指令查閱功能清單。

```sh
curl -fsS "$SITE_URL/api/mobile/capabilities"
```
