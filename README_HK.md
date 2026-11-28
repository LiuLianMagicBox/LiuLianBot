# LiuLianBot

[English](README.md)

LiuLianBot 係為《彩虹六號：圍攻》社群而設嘅 Discord 機械人，支援活動報名同候補、隊長輪流禁圖、臨時語音頻道、自助身份組同伺服器事件記錄。Bot 用 Go 同 [DiscordGo](https://github.com/bwmarrin/discordgo/tree/v0.29.0) 開發。

Bot 同配套網站 `LiuLianWEB` 共用 MySQL 8 資料庫。原生 Android App 由 `LiuLianApps` 儲存庫維護，透過 HTTPS 連去網站。

## 喺 Linux 啟動 Bot

1. 安裝 Go 1.26 或以上版本。喺新 checkout 嘅根目錄，從範本建立兩份私人設定檔。

   ```sh
   (
     umask 077
     cp -n discord-part/default_config.json discord-part/config.json
     cp -n shared/database/config.example.json shared/database/config.json
   )
   ```

2. 喺 `discord-part/config.json` 填入 `token`，再將你嘅 Discord 用戶 ID 加入預設留空嘅 `bot_owner` 陣列。喺 Discord Developer Portal 開啟 **Server Members Intent** 同 **Message Content Intent**，再將 Bot 加入你嘅伺服器。
3. 喺 `shared/database/config.json` 填入網站所用嘅 MySQL 連線資料。先啟動 `LiuLianWEB`，等網站完成資料庫遷移 `029`，再啟動 Bot。
4. 編譯並啟動 Bot，然後檢查狀態。

   ```sh
   bash start.sh start
   bash start.sh status
   ```

喺 Discord 輸入 `/help` 就可以查指令。伺服器管理員可以用 `/setupcheck` 檢查記錄頻道、語音權限同自助身份組排序。

要連結 Windows 電腦，喺 Discord 揀官方 **LiuLian** 機器人嘅 `/toolbox link`，再將只有你睇到嘅五分鐘連結碼填入 LiuLianToolBox。桌面程式會自動連到官方服務。[ToolBox 設定同指令](docs/discord_HK.md#liuliantoolbox)

## 使用指南

| 想做嘅事 | 文件 |
| --- | --- |
| 喺 Linux、macOS 或 Windows 用原始碼執行、驗證更新同測試 | [原始碼安裝同更新](docs/source-install_HK.md) |
| 喺路由器或 Debian 主機安裝服務 | [OpenWrt 部署](deploy/openwrt/README_HK.md) · [Debian / systemd 部署（英文）](deploy/systemd/README.md) |
| 設定伺服器日誌、舉辦活動或更新 R6 資料 | [Discord 操作](docs/discord_HK.md) · [按權限查閱指令參數](discord-part/tools/interaction_args.md) |
| 設定 Bot 同網站共用嘅 MySQL 資料庫 | [共用資料庫設定](shared/database/README.md) |
| 連接或編譯 Android App | [Android 設定](https://github.com/LiuLianMagicBox/LiuLianApps) |

[更新紀錄](patch-note.md) · [私隱政策](PRIVACY_POLICY.md) · [服務條款](TERMS_OF_SERVICE.md)

## 授權

本專案供個人同社群使用。保留所有權利。
