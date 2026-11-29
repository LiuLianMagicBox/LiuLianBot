# 喺 Discord 使用 LiuLianBot

[專案首頁](../README_HK.md) · [English](discord.md)

用 `/help` 或 `>help` 可以查指令。文字指令預設以 `>` 開頭，同 slash 指令共用處理器。伺服器管理員可以用 `/setlang` 揀英文（`en`）或繁體中文（`zh_TW`）。指令參考按所需權限分組，列出每個選項。[按權限查閱指令參數](../discord-part/tools/interaction_args.md)

## LiuLianToolBox

喺 Discord 揀官方 **LiuLian** 機器人嘅 `/toolbox link`，取得只有你睇到嘅一次性連結碼。五分鐘內將代碼填入桌面程式嘅「Discord 機器人設定」就可以，程式只會連到官方服務。`/toolbox unlink` 可以撤銷自己一部裝置。`/toolbox alarm` 設定電腦鬧鐘，`contact`、`message` 同 `receipt` 分別用嚟查詢閒置回覆、留言及查看回條。喺 `/help` 嘅 `command` 選項填入 `toolbox`，可以查到每項指令嘅參數。

啟用閒置回覆後，有人加入或移入閒置使用者所在嘅語音頻道，Bot 就會私訊入頻成員，送出已設定嘅回覆。Bot 只須喺同一個伺服器，唔需要加入語音。同一段閒置期間，離開再加入唔會重收同一位使用者嘅通知。

如果閒置使用者已驗證並啟用留言箱，入頻通知同 `/toolbox contact` 回覆都會開放五分鐘留言時段。只要對方仍然閒置，每則私訊即時轉送，計時唔會延長。有幾個可能收件人時，直接回覆原來嘅入頻通知，或者用 `/toolbox message` 選人；伺服器訊息唔會轉送。附件會以原檔送達（最多 10 個，每個 10 MiB、合計 16 MiB）。超出大小上限會改為傳送原文、檔名同可能過期嘅 Discord 下載連結，並提示寄件人。

標準 Bot 會喺登入 Discord 後註冊指令，桌面 API 預設監聽 `127.0.0.1:48750`。官方入口會將 `https://www.liulian.dev/toolbox/v1/` 嘅桌面請求轉發到 Bot。ToolBox 沿用 Bot 嘅 MySQL 連線，將資料儲存在 `toolbox_state`。升級前請先備份資料庫同舊 JSON 檔。首次啟動會匯入現有嘅 `discord-part/toolbox-state.json`（或設定指定嘅 `stateFile`），之後只會用 MySQL。要更改監聽埠或啟用個別帳戶嘅閒置回覆及留言箱，可以將範本複製為 `discord-part/toolbox.json`，亦可以用 `LIULIAN_TOOLBOX_CONFIG` 指定私人設定檔。新增設定檔或更改監聽埠後請重啟 Bot。[設定範本](../discord-part/toolbox.example.json) · [桌面、權限及 MailServer 設定](https://github.com/LiuLianMagicBox/LiuLianToolBox/blob/main/integrations/liulianbot/README.md)

留言箱收件人需要有 [LiuLian 郵件服務](https://mail.ttvliulian.com/)帳戶。喺桌面「留言箱設定」輸入自己嘅 `@liulian.dev` 地址，要求驗證碼，然後填入信箱收到嘅驗證碼並儲存。電郵同 Discord 私訊都要驗證，升級前由管理員設定嘅地址亦唔例外。管理員要先設好 SMTP；桌面程式唔需要用戶嘅信箱密碼。

## 設定伺服器

- 用 `/setrollerchannel` 指定抽地圖同幹員嘅頻道，再用 `/setrollermode` 揀喺頻道定私訊發送結果。
- 用 `/setupvoice` 查看目前設定同可選語音頻道，再用 `/setprivatevoice` 指定觸發頻道。成員加入觸發頻道就會開啟臨時語音頻道。擁有人可以用 `/transfervoice` 轉移擁有權，頻道清空後會自動移除。
- 用 `/setselfrole` 加入自助身份組。成員可以用 `/roles` 查閱，再用 `/role` 選擇。`/setupcheck` 會檢查記錄頻道、語音權限同身份組排序。

## 將伺服器事件送到記錄頻道

伺服器管理員可以用 `>setlogchannel all #mod-log` 指定記錄頻道，將 `#mod-log` 換成實際頻道。亦可以為 `channelaction` 等分類指定獨立頻道。將 **View Audit Log** 權限授予 Bot，就可以查出邊位管理員改過身份組、頻道、權限或伺服器設定，以及邊個執行過成員管理或強制移動語音成員。如果 Discord 嘅 Audit Log 有延遲，Bot 會重試約五秒，到時仍然配對唔到先記錄為未知操作者。

編輯訊息嘅記錄有連結可以返去原文。刪除記錄會列出快取入面嘅附件檔名同網址，批量刪除會顯示最多 20 條快取預覽同略去嘅數目。加入同離開記錄會顯示事件後嘅伺服器人數。如果想喺服務日誌睇埋 Bot 登入同指令結果，就將 `logging_level` 設為 `INFO`。[Bot 設定](source-install_HK.md#discord-設定)

## 活動報名同選圖

1. 先用 `/link` 輸入網站帳戶提供嘅八位連結碼。用 `/events` 查伺服器即將舉行嘅活動，需要時可加入頁碼。
2. 用活動 ID 執行 `/eventjoin`、`/eventleave` 或 `/eventteams`。活動額滿後，新報名者會加入候補。有人退出正選時，排頭位嘅成員會自動補上，已連結 Discord 帳戶嘅成員會收到補位私訊。網站、Android App 同 Bot 都會顯示同一份報名結果。
3. 用 `/mapveto` 指定兩名隊長同一個模式。由第一名隊長開始，雙方輪流喺五張地圖入面禁用一張，直至剩低最後一張。五分鐘無操作就會逾時。

如果排程公告標示為 `review`，先喺 Discord 目的頻道核對，再喺網站或 Android 管理台確認送達或重新排程。

## 更新《彩虹六號：圍攻》資料

Bot 會優先讀取 `shared/r6/runtime/` 入面通過驗證嘅資料。如果其中一份遺失或無效，就會改用 `shared/r6/` 隨附嘅 `maplist.json` 或 `operatorlist.json`。如果舊安裝曾經改寫受 Git 追蹤嘅版本，可以將想保留嘅檔案複製去 `shared/r6/runtime/`。

Bot 擁有人可以用 `>r6update` 從 Ubisoft 更新兩份資料，有效嘅下載會即時生效。喺原始碼目錄可用 `./build/liulianbot r6 all`，完成後要重啟 Bot 載入結果。如果只想更新其中一份，就將 `all` 換成 `maps` 或 `operators`。

## 重新產生指令參考

修改 slash 指令選項後，喺儲存庫根目錄重新產生參考文件。[指令定義](../discord-part/tools/interaction_args.json)

```sh
go run ./discord-part/cmd/liulianbot commands > discord-part/tools/interaction_args.md
```
