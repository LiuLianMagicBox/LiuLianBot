# Shared Database Config

此資料夾提供 `discord-part`（Discord Bot）同配套網站 LiuLianWEB 共用嘅 MySQL
連線設定。

## 建立設定

Linux/macOS：

```bash
cp shared/database/config.example.json shared/database/config.json
```

Windows PowerShell：

```powershell
Copy-Item shared\database\config.example.json shared\database\config.json
```

編輯 `config.json` 入面嘅 `mysql` 或 `mysql_config` 物件。`config.json` 包含真實密碼，唔應該
提交到 Git；`config.example.json` 只放安全範例值。

## Discord Bot 同網站

Go 版 Bot 透過 `database/sql` 同 `go-sql-driver/mysql` 建立連線池，啟動時檢查網站 migration `029` 並套用尚未完成嘅 Bot 遷移。兩個服務要指向同一個 MySQL 8 資料庫，各自喺部署目錄提供 `shared/database/config.json`。配套 `LiuLianWEB` 網站啟動時會自行套用網站遷移。

## Schema 同 migration 邊界

兩個 runtime 共用同一個 database，但使用不同 migration ledger：

- Discord Bot 使用 `schema_migrations`，啟動時按原有 `001` 至 `012` 版本記錄建立 guild log、roller、
  private voice、self-role、活動統計、guild metadata 同 channel metadata，並將
  `website_announcements` 的 status 欄位擴充至可由 dispatcher claim。
- Website 使用 `website_schema_migrations`，啟動時建立 website users、roles、sessions、
  connections、events、Discord link、公告、remote profile 同 page visibility 表。
- `guild_activity_stats`、`discord_guild_metadata`、`discord_guild_channels` 同
  `website_events` 係跨 runtime 共用資料；Bot 寫入 Discord 狀態，Website 讀取及管理
  對應網站功能。

首次部署時，先確保 MySQL 帳戶有建立 database、建立表、加欄位及建立 foreign key
所需權限。全新 database 必須先啟動 Website 一次，再啟動 Bot，因為 Bot 嘅公告
migration 會更新由 Website migration 建立嘅 `website_announcements`。已有兩套
migration ledger 嘅資料庫就可以按任意次序啟動。兩邊 migration 都係 idempotent；
唔需要手動執行 SQL 或共用同一個 migration version table。

## 設定格式

loader 同時接受以下兩種 root key，現有範本使用 `mysql_config`：

```json
{
  "mysql_config": {
    "host": "localhost",
    "port": 3306,
    "user": "liulianbot",
    "password": "replace-me",
    "database": "discordbot",
    "charset": "utf8mb4"
  }
}
```

網站 Node.js pool 會將 timezone 固定為 UTC；網站活動及公告嘅時間輸入由前端轉成
ISO timestamp 後儲存。Discord ID 使用 MySQL `BIGINT`，Node.js 以字串處理大數字，
避免 JavaScript number 精度問題。

## 驗證

普通測試可用 `go test ./...`。要驗證遷移、交易、公告同 Discord Gateway 流程，請將環境變數 `LIULIANBOT_TEST_MYSQL` 設為測試專用 MySQL 8 連線字串。測試帳戶需要權限建立同移除隔離資料庫。

```bash
go test -race ./...
```

`config.json` 只可以喺本機或部署環境建立，唔好提交；Bot token、Website
`SESSION_SECRET` 同 database password 都應該使用獨立嘅秘密管理方式保存。

Clash VPN 使用獨立 `website_clash_users`（migration `022`），同 `website_users` 登入帳號分開。遷移保留舊 ID／訂閱／授權／憑證，將訂閱外鍵改指 VPN 用戶；網站帳號刪除不影響 VPN。VPN 用戶刪除會清除訂閱及授權，但保留 `website_clash_accounts` 供背景 SSH 撤銷。
