# LiuLianBot

Debian 可以用專用 systemd 帳戶執行 Bot。[部署說明](deploy/systemd/README.md)

此儲存庫包含 Discord 機械人同 Android App。Bot 使用 Go 1.26 同 MySQL 8。網站部署、前端同 API 文件由配套 `LiuLianWEB` 儲存庫維護。 [DiscordGo v0.29.0](https://github.com/bwmarrin/discordgo/tree/v0.29.0)

### Discord 機械人

- 《彩虹六號：圍攻》地圖、幹員同地圖資訊指令
- 可設定抽選頻道，支援根據身份組隨機揀選
- 臨時私人語音頻道，支援轉移擁有權同自動清理空頻道
- 記錄訊息、語音、成員、頻道、身份組同伺服器事件，並從 Audit Log 查閱管理操作及強制轉移語音頻道嘅執行者

- 每個伺服器可獨立揀英文或繁體中文（`zh_TW`）
- Bot 擁有者、Bot 管理員、伺服器擁有者、伺服器管理員同一般用戶嘅分層權限
- 前綴指令同自動註冊嘅 slash 指令共用同一套處理器
- 驗證 Git 提交簽署後，喺部署主機編譯同更新 Bot

## 活動報名同選圖

用 `/events` 加頁碼瀏覽活動。`/eventjoin` 會確認名額或顯示候補位置。`/eventleave` 可退出正選或候補。有人退出正選時，排最前嘅候補會自動補位，已連結網站帳戶嘅會員會收到 Discord 私訊。三個客戶端都可以查看結果。

`/mapveto` 接受兩名隊長同一個模式。先手隊長開始，雙方輪流喺五張地圖之中禁用一張，直至剩低最終地圖。五分鐘無操作就會逾時。伺服器管理員可以用 `/setupcheck` 檢查記錄頻道、私人語音權限同自助身份組排序。

### 升級同驗證發佈簽署

先停止舊 Bot，啟動配套網站並等候共用資料庫完成遷移 `029`，然後啟動新版 Bot。管理員可喺網站或 Android 管理台查看 `review` 公告，先去 Discord 核對，再確認送達或重新排程。

更新器安裝前會驗證遠端提交。從維護者取得 `release-allowed-signers`，透過可信渠道核對 ED25519 指紋，再用執行 Bot 嘅帳戶喺儲存庫根目錄設定 Git。

```bash
awk '{print $3, $4}' release-allowed-signers | ssh-keygen -lf -
# SHA256:IspRLrnUuooCabLGz2zRJAvrcMDZ5axfJjtkIC7OLEY
install -d -m 700 "$HOME/.config/liulianbot"
install -m 600 release-allowed-signers "$HOME/.config/liulianbot/allowed_signers"
git config --local gpg.ssh.allowedSignersFile "$HOME/.config/liulianbot/allowed_signers"
git fetch origin master
git verify-commit FETCH_HEAD
```

公開金鑰收錄喺 `docs/release-allowed-signers`。Windows 用戶可以將已核對嘅檔案複製到儲存庫以外，再將 `gpg.ssh.allowedSignersFile` 設為佢嘅絕對路徑。部署主機只需要公鑰。之後嘅發佈提交請用受信金鑰執行 `git commit -S`。

### 1. 設定 Discord 機械人

從範本建立 `discord-part/config.json`。將 `token` 設為 Bot Token，並將範例 Discord 用戶 ID 換成真實 ID。如需同網站共用設定，喺兩邊將 `DISCORD_CONFIG_PATH` 設為同一檔案嘅絕對路徑。喺 Discord Developer Portal 為 Bot 開啟 **Server Members** 同 **Message Content** intents。

```bash
cp discord-part/default_config.json discord-part/config.json
```

Windows PowerShell：

```powershell
Copy-Item discord-part\default_config.json discord-part\config.json
```

重要 Bot 設定：

| 設定 | 用途 |
|---|---|
| `token` | Discord Bot Token |
| `prefix` | 文字指令前綴；預設係 `>` |
| `bot_owner` | 填入你自己有完整 Bot 存取權嘅 Discord 用戶 ID，範本預設留空 |
| `bot_admin` | 有跨伺服器管理權嘅 Discord 用戶 ID |
| `guild_admins` | 可選嘅個別伺服器管理員 ID |
| `activity` | Discord 顯示嘅活動 |
| `logging_level` | `INFO` 會記錄 Discord 登入、邊個執行指令同執行結果。預設嘅 `WARNING` 會記錄權限被拒等警告同錯誤。改動級別後要重啟 Bot。 |
| `updater` | `github_repo`、`branch`、私人儲存庫適用嘅 `github_token`，以及 `auto_restart` |

#### 管理事件 Audit Log 記錄

用 `>setlogchannel all #channel` 指定共用記錄頻道，亦可以用 `channelaction` 等分類分開記錄。Bot 會查閱近期 Audit Log，包括頻道權限變更同強制移動成員嘅記錄。請將 **View Audit Log** 權限授予 Bot 嘅身份組。如果 Discord 仲未提供相應記錄，Bot 會重試約五秒，再將未能識別嘅操作者標為「未知」。

編輯訊息嘅記錄有連結跳返原訊息，刪除訊息嘅記錄會顯示附件檔名同網址。批量刪除會顯示最多 20 條快取訊息預覽，以及其餘未顯示嘅數目。成員加入或離開時會記錄當時嘅伺服器總人數。

### 2. 設定共用資料庫

Bot 同網站都會讀取 `shared/database/config.json` 入面嘅 MySQL 設定。由已追蹤嘅範本建立檔案，再換掉範例帳密。

```bash
cp shared/database/config.example.json shared/database/config.json
```

Windows PowerShell：

```powershell
Copy-Item shared\database\config.example.json shared\database\config.json
```

Bot 支援 `mysql_config` 同 `mysql` 兩種鍵名，範本使用以下格式。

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

兩個儲存庫要連去同一個 MySQL 資料庫。首次部署時先啟動 LiuLianWEB，等網站完成遷移 `029`。Bot 會檢查呢個版本，再套用 `001` 至 `012` 當中尚未完成嘅 Bot 遷移，沿用已有記錄同資料。

### 3. 編譯及執行 Discord 機械人

部署主機需要 Go 1.26 或以上、Git 同 OpenSSH。Linux 可以喺儲存庫根目錄用管理指令編譯同啟動 Bot，用 `bash start.sh build` 可單獨編譯。管理指令亦支援 `status`、`stop` 同 `restart`。日誌會寫入 `logs/bot_YYYYMMDD.log`。

```bash
bash start.sh start
```

Linux 或 macOS 可以用以下指令編譯，並喺前景執行。

```bash
mkdir -p build
GOTMPDIR="$PWD/build" go build -mod=readonly -trimpath -o build/liulianbot ./discord-part/cmd/liulianbot
chmod 755 build/liulianbot
./build/liulianbot run
```

Windows PowerShell 可以喺儲存庫根目錄執行以下指令。

```powershell
New-Item -ItemType Directory -Force build | Out-Null
go build -mod=readonly -trimpath -o build/liulianbot.exe ./discord-part/cmd/liulianbot
.\build\liulianbot.exe run
```

`>update` 需要乾淨嘅 Git 工作目錄。Bot 擁有者執行後，更新器會驗證遠端提交，再用獨立 Git 工作目錄編譯。成功後先快進目前分支，並將可執行檔記錄喺 `build/releases/`。驗證或編譯失敗時，現有 Bot 會繼續運作。關閉 `auto_restart` 時，發起更新嘅擁有者可選擇即時重啟，或者下次啟動先套用。要回復舊版本，先停止 Bot，切換到已驗證嘅舊提交，再按該版本嘅說明重新建置及啟動。

### 喺 OpenWrt 執行

預設安裝目錄係 `/opt/liulianbot`。如要改用其他持久儲存位置，可喺安裝前將以下區段加入 `/etc/config/liulianbot`。服務帳戶需要有權經過上層目錄。

```uci
config service 'main'
    option root '/srv/liulianbot'
```

路由器需要 CA 憑證、可連去 Discord，亦要連到已完成網站遷移 `029` 嘅共用 MySQL 資料庫。資料庫設定嘅 `host` 要填路由器可連到嘅位址。

先喺路由器嘅 `/etc/openwrt_release` 查看 `DISTRIB_ARCH`，再用呢個值喺編譯主機執行以下指令。例子會建立 ARM64 安裝包。

```sh
sh deploy/openwrt/build.sh aarch64_cortex-a53
```

將 `build/openwrt/` 產生嘅壓縮檔複製到路由器嘅 `/tmp/liulianbot.tar.gz`。首次安裝時提供兩份私人設定檔喺路由器上嘅路徑。安裝包內附 JSON 範本。

```sh
stage=$(mktemp -d)
tar -xzf /tmp/liulianbot.tar.gz -C "$stage"
sh "$stage/liulianbot-openwrt/install.sh" /path/to/discord-config.json /path/to/database-config.json
/etc/init.d/liulianbot enable
/etc/init.d/liulianbot restart
/etc/init.d/liulianbot status
logread -e liulianbot
```

服務以 `liulianbot` 帳戶執行。安裝器會保留兩份正式設定同 `shared/r6/runtime/`。如透過網站管理 Bot 設定，可將安裝目錄入面嘅 `discord-part/config.json` 連結到共用磁碟上同一份可寫入嘅檔案。升級時重新編譯所需版本，執行新安裝包嘅 `install.sh`，然後重啟服務。Discord 內嘅原始碼更新指令需要裝置有 Git、可寫入嘅工作目錄、受信任嘅發佈簽署者同 Go 工具鏈。

### 《彩虹六號》資料

Bot 會優先讀取 `shared/r6/runtime/` 嘅 `maplist.json` 同 `operatorlist.json`。個別資料集遺失或無效時，會讀取 `shared/r6/` 嘅隨附版本。`>r6update` 可以從 Ubisoft 更新兩份資料。命令列可用 `./build/liulianbot r6 all`，亦可以用 `r6 maps` 或 `r6 operators` 單獨更新。下載並通過驗證後先會取代現有資料。Discord 指令會即時套用更新。經獨立命令列程序更新嘅檔案，會喺 Bot 下次啟動時載入。

如果舊 Bot 曾經改寫 Git 追蹤嘅兩份 JSON，升級前先將要保留嘅版本複製去 `shared/r6/runtime/`。備份並處理本機改動後，就可以使用 `>update`。

## Discord 指令

預設前綴係 `>`。前綴指令同 slash 指令共用處理器。Slash 註冊會讀取 `discord-part/tools/interaction_args.json`。修改選項後，用 `go run ./discord-part/cmd/liulianbot commands > discord-part/tools/interaction_args.md` 更新參數文件。可用 `>help` 或 Discord 指令選單查閱個別用法。

| 存取級別 | 指令 |
|---|---|
| 一般用戶 | `>help`, `>getlang`, `>r6maproll`, `>r6opsroll`, `>getr6mapinfo`, `>roller`, `>roles`, `>role`, `>mypermissions`, `>listguildadmins`, `>transfervoice`, `>link`, `>events`, `>eventjoin`, `>eventleave`, `>eventteams`, `>mapveto` |
| 伺服器管理員 | `>setlang`, `>setlogchannel`, `>setprivatevoice`, `>setupvoice`, `>removeprivatevoice`, `>setrollerchannel`, `>setrollermode`, `>setselfrole`, `>removeselfrole`, `>announce`, `>setupcheck` |
| 伺服器擁有者 | `>addguildadmin`, `>removeguildadmin`, `>guildpermissions` |
| Bot 擁有者 | `>addadmin`, `>removeadmin`, `>getinfo`, `>getserverlist`, `>r6update`, `>update` |


## 整合測試

喺儲存庫根目錄執行以下指令。設定 `LIULIANBOT_TEST_MYSQL` 後，測試會喺指定嘅測試伺服器建立獨立資料庫，並喺完成後刪除。

```bash
go build ./...
go vet ./...
go test ./...
go test -race ./...
```

CI 會喺 Linux 同 Windows 編譯並測試 Bot，另喺 Linux 配合 MySQL 8.4 執行競態檢查。[Android 設定](android-part/README.md) · [共用資料庫設定](shared/database/README.md)

## License

This project is for personal and community use. All rights reserved.
