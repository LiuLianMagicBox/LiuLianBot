# Bot 同網站嘅共用 MySQL 設定

[專案首頁](../../README_HK.md) · [English project guide](../../README.md)

Discord Bot 同 `LiuLianWEB` 各自讀取部署目錄嘅 `shared/database/config.json`。兩份設定要指向同一個 MySQL 8 資料庫。Android App 透過網站 API 存取資料。

## 建立連線設定

喺新 checkout 嘅根目錄，從範本建立私人設定檔。[設定範本](config.example.json)

```sh
(umask 077 && cp -n shared/database/config.example.json shared/database/config.json)
```

Windows PowerShell 可以用 `Copy-Item shared\database\config.example.json shared\database\config.json` 建立檔案。

範本使用 `mysql_config`，Bot 亦接受 `mysql`。填入服務帳戶嘅 `user` 同 `password`，再核對以下設定。真實設定檔只應存放喺部署環境。

| 欄位 | Bot 預設值 | 用途 |
| --- | --- | --- |
| `host`、`port` | `localhost`、`3306` | 填入 Bot 主機連到嘅 MySQL 位址。如果 Bot 喺路由器、MySQL 喺另一部機，請填資料庫主機嘅位址。 |
| `database` | `discordbot` | Bot 同網站共用嘅資料庫名稱。 |
| `charset` | `utf8mb4` | MySQL 連線字元集。 |

## 首次啟動同遷移

1. 啟動 `LiuLianWEB`，等 `website_schema_migrations` 出現版本 `029`。網站負責帳戶、連線、活動同公告等資料表。
2. 啟動 Bot。佢會檢查 `029`，再按 `schema_migrations` 套用 `001` 至 `012` 入面未完成嘅遷移，包括伺服器記錄、抽選、私人語音、自助身份組、活動統計同公告發送狀態。初始化帳戶需要有權建表、改表同建立外鍵，如果由服務建立資料庫亦要有建庫權限。
3. 遷移完成後，兩個服務會沿用各自嘅版本記錄。若 Bot 啟動時提示先完成 `029`，先核對兩邊嘅主機同資料庫名稱，再檢查網站嘅遷移記錄。

Bot 將伺服器、頻道同活動統計寫入 `discord_guild_metadata`、`discord_guild_channels` 同 `guild_activity_stats`。網站同 Bot 共用 `website_events` 嘅報名資料。資料庫連線使用 UTC。Discord ID 喺 MySQL 以 `BIGINT` 保存，網站以字串讀取，避免數字精度流失。

網站遷移 `022` 將 Clash VPN 用戶同網站帳戶分開。`website_clash_users` 持有訂閱同授權。刪除 VPN 用戶會移除訂閱及授權，並保留 `website_clash_accounts` 畀背景 SSH 撤銷程序使用。

## 執行整合測試

喺儲存庫根目錄執行 `go test ./...`。要一併測試遷移、交易、公告同 Discord Gateway，將 `LIULIANBOT_TEST_MYSQL` 設為測試專用 MySQL 8 DSN，再執行 `go test -race ./...`。測試帳戶需要有權建立同刪除獨立資料庫。[CI 嘅 MySQL 測試步驟](../../.github/workflows/ci.yml)
