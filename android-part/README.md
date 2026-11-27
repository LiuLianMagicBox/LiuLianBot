# LiuLianBot Android

[專案首頁](../README_HK.md) · [English project guide](../README.md) · [原生功能同後端 API](docs/api.md)

`0.2.0-beta.2` 係用 Java 同 Android Views 開發嘅原生 App，支援 Android 8.0（API 26）或以上。你可以用同一個 `LiuLianWEB` 帳戶參加社群活動、抽 R6 幹員、管理檔案同使用已授權嘅遠端服務。

## 首次連接

1. 準備已套用資料庫遷移 `029` 嘅 `LiuLianWEB` 網站，同一個手機信任其 TLS 憑證嘅 HTTPS 根網址。
2. 開啟 App，喺「網站設定」輸入自己嘅網址，例如 `https://community.example`。只填網站根網址，可包含連接埠。按「儲存並連接」。升級用戶會繼續使用之前儲存嘅有效網址。
3. 用網站帳戶登入。預設登入狀態保留喺記憶體，旋轉螢幕時會保留。勾選「記住登入」後，App 會用 Android Keystore 同 AES-GCM 加密保存該網站嘅持久 cookie，最長 30 日。登出、收到 `401` 或成功切換網站時會清除舊登入狀態。

## 常用操作

- **活動**　喺活動頁報名、取消或查候補名次。已獲授權嘅管理員可喺排程公告核對 Discord 送達狀態。
- **檔案傳輸**　用 Android 系統文件選擇器揀上傳來源或下載目的地。側欄嘅「檔案傳輸」可以睇進度、取消或由頭重試。轉頁同旋轉會保留佇列。下載先串流至快取，完成先複製到目的地。轉帳戶、轉網站或登出會清除佇列。程序被系統終止後需要重新選檔。
- **遠端連線**　SSH、RDP 同 Chromium 離開畫面或進入背景時會斷線，返嚟後可手動重連。握手逾 35 秒會中止。裝置上嘅 SSH 私鑰同 RDP 設定會按網站同帳戶分開加密，本機設定只保存非密碼欄位。舊版未按帳戶分開嘅設定需要重新輸入。伺服器上嘅命名 RDP 設定可以另外勾選保存密碼。

## 編譯同測試

安裝 JDK 17、Android SDK Platform 35 同 Build Tools 35.0.0。用 `ANDROID_HOME` 或 `android-part/local.properties` 指定 SDK 位置。Android Studio 可以直接開啟 `android-part/`。專案附有 Gradle 8.11.1 wrapper，使用 AGP 8.9.2。

```sh
cd android-part
./gradlew testDebugUnitTest lintDebug assembleDebug
```

Windows PowerShell 可喺 `android-part` 執行 `./gradlew.bat testDebugUnitTest lintDebug assembleDebug`。APK 喺 `app/build/outputs/apk/debug/app-debug.apk`。如要下載 CI 編譯嘅 Beta 版，開啟成功嘅 Android 工作流程，下載 `LiuLianBot-debug-apk`。同一頁嘅 `Android-verification` 包含測試報告、Lint 結果同模擬畫面截圖。[Android 工作流程](https://github.com/LiuLianMagicBox/LiuLianBot/actions/workflows/android.yml)

單元測試使用 MockWebServer 同 Robolectric，涵蓋首次設定、登入、檔案串流、原生畫面、WebSocket、RDP 影像同鍵盤。截圖輸出到 `app/build/reports/screenshots/`。測試部署時可用實機驗收記住登入、大檔案傳輸、群組權限同實際 SSH、Windows RDP 及 Chromium 連線。

Debug APK 供 Beta 測試。安裝另一個簽署者編譯嘅版本前，要先移除舊版。
