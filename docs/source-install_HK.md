# 用原始碼執行同更新 Bot

[專案首頁](../README_HK.md) · [English](source-install.md)

以下指令喺儲存庫根目錄執行。編譯需要 Go 1.26 或以上版本，原始碼更新器另外需要 Git 同 OpenSSH。兩份私人設定檔同網站遷移 `029` 嘅準備步驟見 [Linux 快速入門](../README_HK.md#喺-linux-啟動-bot)。

## Discord 設定

編輯 `discord-part/config.json`。如要透過網站管理伺服器設定，喺兩邊將 `DISCORD_CONFIG_PATH` 指向同一份可寫入嘅檔案。更新會以新檔取代舊檔，兩個服務都需要存取上層目錄。[Discord 設定範本](../discord-part/default_config.json)

| 設定 | 用途 |
| --- | --- |
| `token`、`bot_owner` | 填入 Bot Token 同你嘅 Discord 用戶 ID。擁有人名單預設留空，接受數字或十進制字串。 |
| `prefix`、`activity` | 文字指令預設以 `>` 開頭。`activity` 決定 Bot 喺 Discord 顯示嘅活動。 |
| `bot_admin`、`guild_admins` | `bot_admin` 指定跨伺服器管理員，`guild_admins` 按個別伺服器指定管理員。 |
| `logging_level` | 預設 `WARNING` 會記錄權限被拒等警告同錯誤。設為 `INFO` 亦會記錄 Discord 登入、指令請求同執行結果。改動後要重啟 Bot。 |
| `updater` | `github_repo` 同 `branch` 指定來源，範本指向 `LiuLianMagicBox/LiuLianBot` 嘅 `master`。私人儲存庫可填 `github_token`，開啟 `auto_restart` 就會喺更新通過驗證後即時重啟。 |

## 從工作目錄啟動

Linux 用 `bash start.sh build` 可以單獨編譯。用 `bash start.sh start` 啟動背景程序，同一個指令亦支援 `status`、`stop` 同 `restart`。日誌喺 `logs/bot_YYYYMMDD.log`。呢個管理工具需要 Bash 同 `flock`。

Linux 或 macOS 如要喺前景執行，先填好設定，再編譯同啟動監督程序。

```sh
mkdir -p build
GOTMPDIR="$PWD/build" go build -mod=readonly -trimpath -o build/liulianbot ./discord-part/cmd/liulianbot
chmod 755 build/liulianbot
./build/liulianbot run
```

Windows 可以喺新 checkout 用 PowerShell 建立設定檔。

```powershell
Copy-Item discord-part\default_config.json discord-part\config.json
Copy-Item shared\database\config.example.json shared\database\config.json
```

填好 Discord 同 MySQL 設定，等網站完成遷移 `029`，再編譯同啟動監督程序。

```powershell
New-Item -ItemType Directory -Force build | Out-Null
go build -mod=readonly -trimpath -o build/liulianbot.exe ./discord-part/cmd/liulianbot
.\build\liulianbot.exe run
```

## 驗證同套用已簽署嘅更新

儲存庫附有發佈公鑰。請經獨立渠道向維護者取得 ED25519 指紋，再同檔案嘅指紋核對。已發佈嘅指紋係 `SHA256:IspRLrnUuooCabLGz2zRJAvrcMDZ5axfJjtkIC7OLEY`。[發佈公鑰檔案](release-allowed-signers)

```sh
awk '{print $3, $4}' docs/release-allowed-signers | ssh-keygen -lf -
```

核對後，用執行 Bot 嘅帳戶設定 Git。Windows 可將已驗證嘅檔案複製到 checkout 以外，再將同一個 Git 設定指向佢嘅絕對路徑。

```sh
install -d -m 700 "$HOME/.config/liulianbot"
install -m 600 docs/release-allowed-signers "$HOME/.config/liulianbot/allowed_signers"
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/liulianbot/allowed_signers"
git fetch origin master
git verify-commit FETCH_HEAD
```

Bot 擁有人可以喺乾淨、可寫入嘅 checkout 執行 `>update`。更新器先驗證提交，再喺獨立工作目錄編譯，成功後以快進方式更新目前版本。監督程序下次啟動會載入 `build/releases/` 入面嘅執行檔。預設 `auto_restart: false`，發起更新嘅擁有人可以即時重啟或延後。驗證或編譯失敗時，現有 Bot 會繼續運作。維護者用 `git commit -S` 簽署發佈提交。

公開儲存庫有獨立嘅 Git 歷史。如果舊安裝來自另一段 Git 歷史，請將公開儲存庫複製到新目錄，帶返私人設定同 `shared/r6/runtime/`，並喺啟動新 Bot 之前停止舊實例。要回復舊版本，先停止 Bot，切換到已驗證嘅舊提交，重新編譯再啟動。[公開儲存庫](https://github.com/LiuLianMagicBox/LiuLianBot)

## 開發測試

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./...
```

Linux 同 Windows CI 會編譯、執行 vet 同單元測試。Linux 嘅競態檢查會設定 `LIULIANBOT_TEST_MYSQL`，用 MySQL 8.4 執行整合測試。測試帳戶需要有權建立同刪除獨立測試資料庫。[資料庫設定](../shared/database/README.md) · [Go CI 工作流程](../.github/workflows/ci.yml)
