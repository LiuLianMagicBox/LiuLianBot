# 喺 OpenWrt 執行 LiuLianBot

[專案首頁](../../README_HK.md) · [English](README.md)

喺有 Go 1.26 或以上版本嘅主機編譯安裝包。路由器由 `procd` 用 `liulianbot` 帳戶執行 Bot。路由器需要 CA 憑證、可以連去 Discord，同埋可以連到共用 MySQL 8 資料庫。先啟動 `LiuLianWEB`，等網站完成遷移 `029`。[共用資料庫設定](../../shared/database/README.md)

## 為路由器編譯

喺路由器讀取架構名稱。

```sh
grep '^DISTRIB_ARCH=' /etc/openwrt_release
```

喺編譯主機，切換到已驗證版本嘅儲存庫根目錄。用路由器嘅 `DISTRIB_ARCH` 值取代以下 ARM64 例子。指令會顯示 `build/openwrt/` 入面產生嘅安裝包路徑。[驗證發佈簽署](../../docs/source-install_HK.md#驗證同套用已簽署嘅更新)

```sh
sh deploy/openwrt/build.sh aarch64_cortex-a53
```

## 安裝同啟動

1. 將安裝包傳送到路由器嘅 `/tmp/liulianbot.tar.gz`。準備兩份私人 JSON 設定，填入 Bot Token、擁有人 ID 同資料庫連線資料。MySQL `host` 要填路由器連到嘅位址。[Discord 範本](../../discord-part/default_config.json) · [資料庫範本](../../shared/database/config.example.json)
2. 預設安裝目錄係 `/opt/liulianbot`。如果要改用其他持久儲存位置，安裝前將以下區段加入 `/etc/config/liulianbot`。服務帳戶需要有權經過上層目錄。

   ```uci
   config service 'main'
       option root '/srv/liulianbot'
   ```

3. 喺路由器用 root 身分解壓同安裝。將以下兩個範例路徑換成實際私人設定檔嘅位置。

   ```sh
   stage=$(mktemp -d)
   tar -xzf /tmp/liulianbot.tar.gz -C "$stage"
   sh "$stage/liulianbot-openwrt/install.sh" /path/to/discord-config.json /path/to/database-config.json
   /etc/init.d/liulianbot enable
   /etc/init.d/liulianbot restart
   /etc/init.d/liulianbot status
   logread -e liulianbot
   ```

如果由網站管理伺服器設定，可將安裝目錄嘅 `discord-part/config.json` 連結到共用磁碟上同一份可寫入嘅檔案。兩個服務都要有權存取上層目錄，先可以完整取代設定檔。

## 升級已安裝嘅版本

重新編譯所需版本，喺路由器按上面步驟將新包解壓到新暫存目錄。執行 `sh "$stage/liulianbot-openwrt/install.sh"`，毋須傳入參數，然後執行 `/etc/init.d/liulianbot restart`。安裝器會保留正式設定同 `shared/r6/runtime/`。用 `logread -e liulianbot` 可以檢查啟動記錄。如果路由器用原始碼安裝，並已備妥 Git 同 Go，請參閱[已簽署更新步驟](../../docs/source-install_HK.md#驗證同套用已簽署嘅更新)。
