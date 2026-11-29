# 完整更新紀錄

## ToolBox 入頻閒置通知（2026-11-29）

- 成員加入閒置使用者所在嘅語音頻道時，Bot 會私訊對方已設定嘅閒置回覆；同一段閒置期間唔會向同一位成員重發。
- 已開啟留言箱嘅閒置回覆會開放五分鐘即時轉送私訊同附件；過大嘅附件會改用可能過期嘅 Discord 連結並提示寄件人，有幾位可能收件人時要指明對象。

## ToolBox 語音跟隨（2026-11-29）

- 已認證嘅桌面同步回應會提供連結帳戶自己嘅 Discord ID。ToolBox 選擇語音頻道前可以核對本機 Discord 帳戶，避免移錯人。

## ToolBox 留言箱驗證（2026-11-29）

- 留言箱收件人須喺桌面設定驗證自己嘅 `@liulian.dev` 信箱，先可以透過電郵或 Discord 私訊收留言。現有授權不變；舊設定嘅電郵地址唔當作已驗證。

## Android 儲存庫拆分（2026-11-29）

- 原生 Android App、Gradle wrapper、測試同 Android CI 已搬到獨立專案。喺 Android Studio 開啟新儲存庫根目錄就可以編譯。[LiuLianApps](https://github.com/LiuLianMagicBox/LiuLianApps)

## LiuLianToolBox（2026-11-28）

- 更新官方 HTTPS 入口嘅桌面連結說明，Windows 用戶只需輸入官方 LiuLian 機器人發出嘅代碼。
- 標準 Bot 會註冊 `/toolbox` 的六個子指令，支援裝置連結、鬧鐘、閒置聯絡及留言回條。`/help` 同指令參考共用同一份定義。
- 裝置連結碼只有發出指令嘅人睇到，限用一次，五分鐘有效。桌面 API 預設只監聽回環位址，可另行設定帳戶權限及 MailServer。[ToolBox 設定](docs/discord_HK.md#liuliantoolbox)

## 文件整理（2026-11-28）

- 精簡英文同香港繁中快速入門，將原始碼安裝、Discord 操作同 OpenWrt 部署拆成獨立指南。Android 設定亦加入獨立嘅 API 對照表。[專案指南](README_HK.md)

## 儲存庫發佈（2026-11-28）

- 移除安裝環境嘅位址、儲存路徑同帳戶識別資料。Android App 首次啟動時會要求輸入 HTTPS 伺服器。

## Discord 日誌（2026-11-23）

- 補回編輯訊息嘅原文連結、刪除附件嘅檔名同網址、最多 20 條批量刪除預覽，以及成員加入或離開後嘅伺服器總人數。
- 補回 Discord 登入、指令請求、執行同完成記錄。權限被拒會留下警告，指令失敗會保留錯誤參考編號。

## OpenWrt 部署（2026-11-22）

- 新增可跨架構編譯嘅靜態安裝包，並以專用帳戶執行 procd 服務。日誌可用 `logread` 查看，升級會保留正式設定同已下載嘅 R6 資料。
- 安裝器同服務會讀取 UCI 設定 `liulianbot.main.root` 決定安裝目錄，預設為 `/opt/liulianbot`。

## Discord 機械人改用 Go 同 DiscordGo（2026-11-22）

- 全部 37 個前綴同 slash 指令、互動按鈕、私人語音頻道、Audit Log 同公告派送已移植到 DiscordGo v0.29.0。沿用現有 JSON 設定同 MySQL 遷移記錄。
- 部署主機會喺獨立 Git 工作目錄編譯通過簽署驗證嘅版本。Linux 同 Windows 都可以喺重啟時切換到新版，Linux 繼續支援 `bash start.sh`。
- Ubisoft 地圖同幹員資料通過驗證後會寫入 `shared/r6/runtime/`，個別資料集可回退到隨附版本。Bot 同一個 Go 執行檔亦可更新 R6 資料同產生 slash 參數文件。
- CI 會喺 Linux 同 Windows 編譯、執行 `go vet` 同測試，並喺 Linux 用 MySQL 8.4 做整合測試同競態檢查。測試覆蓋 Gateway 續連、候補補位、公告收據同更新失敗復原。

## 社群活動、Discord 選圖同 Android 傳輸（2026-11-22）

- 額滿後可以跨 Discord、網站同 Android 輪候。正選退出時會喺同一筆交易補上第一位候補，並記錄補位通知。
- 新增雙隊長 `/mapveto` 同管理員 `/setupcheck`。活動可以分頁，直接輸入活動 ID 亦會檢查伺服器、可見度同開始時間。
- 修正公告、語言同記錄頻道嘅 slash 選項。排程公告保存 Discord 訊息 ID，送達結果有疑問時可喺管理台核對。
- R6 地圖同兩邊幹員資料通過驗證後先會取代舊資料。Android 加密設定按網站帳戶隔離，檔案傳輸支援轉頁、旋轉、取消同重試。
- 加入發佈公鑰同驗證步驟。升級時先等配套網站完成共用資料庫遷移 `029`，再啟動 Bot。

## Website repository split (since c5cd9cd, 2026-10-06)

- The companion `LiuLianWEB` repository maintains the website, API documentation and website CI.
- Remove website code and Node CI from LiuLianBot; retain Discord/Android and shared contracts. Update both READMEs and Android documentation links.
- Configure external Bot settings using DISCORD_CONFIG_PATH; ignore local integration config and Vite caches. Exclude secrets and installed dependencies; exclude integration credentials from Docker context.
- Validation: standalone JavaScript checks, production build and all 406 tests pass (402 existing plus 4 integration-path tests). Generated frontend/API contents match the extracted source. Bot code is unchanged; Python checks and live MySQL/Discord deployment were not run.

## Clash 訂閱公開路徑（基準：`95c9955`，2026-10-06）

- 新訂閱網址同主要下載路由改用 `/clash-sub-public/<代碼>.yaml`；同步更新後台介面、繁簡中文詞條、API／OpenAPI 同部署文件。
- 保留 `/clash-sub/` 相容路由，沿用相同到期、節點授權同停用快取檢查；訂閱代碼、憑證同資料庫結構保留。設定繼續由網站服務動態產生。
- 更新兩份 README 同編譯後前端資產；無需新忽略規則。
- 驗證：JavaScript 檢查、production build 同全部 402 個測試通過。既有 app factory 測試覆蓋兩個路徑免登入下載、標頭同撤銷；訂閱／前端測試改用新路徑。未修改實機反向代理部署。

## 網站簡體中文（基準：`930880d`，2026-10-06）

- 每頁語言選單新增簡體中文（`zh-CN`，兼容 `zh_cn`），翻譯字典涵蓋現有繁體中文所有介面文字。
- 支援瀏覽器 `zh-CN`、`zh-SG`、`zh-Hans` 偏好，並保留繁體中文選項；日期格式、頁面標題、無障礙標籤與已儲存偏好同步更新。
- 更新兩份 README 與編譯後前端資產；無需新增相依套件或忽略規則。
- 驗證：JavaScript 檢查、正式版建置與全部 402 個測試通過，涵蓋字典完整性／插值、語系偵測、切換後登入欄位與活動篩選保留，以及簡體中文日期格式。

## Clash 路由規則集選擇器同自訂 YAML（基準：`366152b`，2026-10-06）

- VPN 用戶新增／編輯表單加入規則集選擇器，列表顯示目前選擇：全部 VPN、區域網路直連、中國直連、中國直連＋廣告封鎖、自訂 YAML；提供中英文說明及管理員專用規則集目錄。
- Migration `023` 儲存 `ruleset_id`，既有訂閱維持全部 VPN。規則選擇同授權喺同一 transaction 儲存；未提供選擇嘅舊 API 更新保留原選擇，不支援嘅 ID 回傳 400。
- 訂閱 YAML 按選擇產生有序規則及固定 Loyalsoldier providers。LAN 規則包含 IPv4／IPv6；遠端網域／IP 規則由相容客戶端每 24 小時更新。預設規則集保留最後 VPN 規則、授權節點、網址代碼同憑證。
- 自訂 YAML 支援 rules 同可選 HTTPS HTTP providers、有序 VPN／DIRECT／REJECT 策略；未填最後 MATCH 時補上 VPN。驗證 provider 參照、IP／port、大小、禁止 aliases 同完整配置覆寫；快取路徑按來源自動產生。Migration `024` 喺同一 transaction 儲存草稿，切換預設規則集亦保留。
- 更新兩份 README、API 文件／目錄／OpenAPI 同編譯後前端資產；唔需要新忽略規則。
- 驗證：完整 JavaScript 檢查、production build 同全部 402 個測試通過（新增 15 個），涵蓋路由順序、provider 參照、儲存／相容性、migration 重試、管理員權限、訂閱下載同前端選擇；schema 更新後 native API 檢查亦通過，最後大小驗證同介面提示更新後亦重新驗證自訂／前端測試同 build。未進行實機資料庫遷移或客戶端規則下載驗證。

## 獨立 VPN 用戶系統（基準：`69dc421`，2026-10-06）

- VPN 用戶改用獨立 `website_clash_users`，同網站登入帳號分開。Migration `022` 複製既有 VPN 身分並轉換訂閱外鍵，保留 ID、訂閱代碼、節點授權同加密憑證；網站帳號刪除不再影響 VPN 權限。
- 管理員可以直接輸入名稱新增 VPN 用戶、修改名稱／到期時間／節點，或移除用戶。新增 API 產生獨立 UUID，身分／訂閱／授權喺同一 transaction 寫入；移除後保留帳戶紀錄供 SSH 撤銷。介面不再讀取網站用戶，客戶端使用訂閱代碼同節點憑證認證。
- 更新 README、部署／資料庫文件、API 目錄／OpenAPI 同編譯後前端資產；無需新增忽略規則。
- 驗證：JavaScript 檢查、production build 同全部 387 個測試通過（新增 5 個），涵蓋獨立新增／改名／回滾、外鍵遷移／重試、管理員權限、名稱驗證、前端新增同獨立 VPN 同步。資料庫遷移使用 fixture 驗證，未喺實機 MySQL／VPS 部署。

## Clash 伺服器同 VPN 用戶列表（基準：`aae9567`，2026-10-06）

- Clash 後台改成上方伺服器列表／狀態，下方 VPN 用戶列表；「新增」放右上，每列提供「編輯／移除」。新增／編輯表單按需展開，可取消；重設訂閱網址放喺編輯表單。加入空列表提示同中英文介面。
- 新增管理員專用訂閱刪除 API：立即停用訂閱網址並移除授權，保留網站帳號同受管理帳戶紀錄，供背景 SSH 撤銷。刪除同編輯使用同一用戶鎖，訂閱不存在時回滾。
- 更新 README、API 文件／目錄、OpenAPI 同編譯後前端資產；唔需要新增忽略規則。
- 驗證：完整 JavaScript 檢查、production build 同全部 382 個測試通過（新增 5 個）；調整 API discovery 同樣式後亦重新驗證 native API 同 build。未修改實機 VPS 部署。

## Mihomo 帳戶管理同 OpenWrt 到期清理（基準：`cde348d`，2026-10-06）

- 新增 Mihomo Hysteria2 同 VLESS／Reality 個別帳戶同步與到期撤銷；保留其他命名空間帳戶，先驗證 YAML，啟動失敗會回滾。Mihomo Hysteria2 使用個別密碼；SS2022 共用密碼 listener 仍唔支援個別撤銷。
- 新增 OpenWrt／procd 服務管理同到期 daemon，啟動即清理、每分鐘重試、避免重疊，錯誤唔包含憑證。網站背景同步本身唔需要 systemd。
- 更新安裝文件、target 範例同兩份 README。已用 SSH 唯讀確認 Digi Pro 2 使用 Ubuntu 20.04.6／Mihomo v1.19.32；timer 運行但 target 數為 0。冇修改 VPS 或重啟服務，另外 7 台未檢查。
- 驗證：完整網站 JavaScript 檢查、production build 同全部 377 個測試通過（新增 5 個），procd shell 語法同 `git diff --check` 通過。未進行實機帳戶同步、VPN 連線或到期撤銷驗證。

## 管理員 Clash 訂閱與 SSH 自動撤銷（基準：`108ac79`，2026-10-06）

- 新增管理員專用 Clash 訂閱分頁與受保護 API，支援新增／編輯／停用／刪除 VPN 節點、個別用戶到期時間與可用節點授權、重設網址、選擇 SSH 管理設定、查看同步狀態及手動重試。介面支援英文／繁體中文，到期時間使用 UTC+8。
- 新增 migration `020`／`021`，建立節點、隨機訂閱代碼、交易式授權及 AES-256-GCM 加密個別帳戶。刪除保留撤銷目標紀錄；SSH 確認帳戶套用成功後才會發布個別憑證。
- 自動喺 `/clash-sub/<代碼>.yaml` 提供最新個別用戶 Clash 設定，檢查到期並停用快取。未管理節點只限制訂閱下載；管理節點會喺到期、停用、移除授權、刪除用戶或刪除節點時撤銷帳戶。
- 新增每 30 秒啟動嘅 SSH 同步，包含固定 host key 驗證、固定指令／stdin 資料傳輸、保密錯誤訊息、重試與資料庫鎖。VPS 工具支援獨立 Hysteria2 userpass、sing-box 多用戶 VLESS／VMess／Trojan／Hysteria2／SS2022 AES 及 Xray VLESS／VMess／Trojan。本機每分鐘到期清理喺網站離線時仍運作；檔案鎖、待套用紀錄、設定驗證、原子取代、備份與重啟失敗回滾保護更新。
- 更新中英文 README、VPS 安裝步驟與範例、API／OpenAPI 及已追蹤前端產物；忽略實際 SSH 設定檔。VPS 工具沿用既有 js-yaml 並提供 lockfile。舊共用憑證須另外輪替；服務重啟會短暫中斷其他連線。啟用前須填入真實 SSH 主機、設定檔路徑與服務名稱。
- 驗證：`npm run check` 全部 372 項測試通過（基準後新增 27 項），涵蓋管理權限、發布與到期、交易回滾、個別憑證、SSH 驗證／逾時／重試、失敗不發布、VPS 到期清理、設定回滾及前端時區轉換；VPS 工具 lockfile 離線驗證及 `git diff --check` 通過。使用模擬資料與暫存檔案，尚未驗證真實 MySQL、VPN 程式、VPS SSH 或部署至正式環境。


## 香港繁體中文介面（基準：`c57699a`，2026-10-05）

- 全站加入英文／香港繁體中文語言選單，包含登入及分享等獨立頁面；使用 `zh-HK` 並兼容 `zh_hk`。首次按瀏覽器支援語言選擇，手動偏好會記住；封鎖 localStorage 時仍可喺當前頁面切換。
- 加入 React 共用翻譯目錄，接駁導覽、首頁、登入／註冊、帳戶、活動、管理員、抽選器及既有中文工具頁。切換語言保留已掛載嘅表單、篩選同連線；用戶內容、檔名、活動資料及協定設定唔會被翻譯。
- 同步更新讀屏器標籤、頁面標題、常見提示、帶變數通知及香港日期格式。法律文件保留原文同 `zh-Hant` 標示；未知伺服器診斷維持原文。
- 新增 6 項語言回歸測試，瀏覽器 smoke test 加入表單保留、重新載入／跨頁記憶、切返英文及手機版面驗證；更新中英文 README 同已追蹤建置產物。無新增依賴，亦無需修改 `.gitignore`。
- 驗證：`npm run check` 全部 345 項測試通過；Chromium 英文／香港繁中桌面及手機 smoke test 喺正式 CSP 下通過。使用本機 API 測試資料，尚未部署至正式環境。

## 網站檢視、操作體驗與資源供應優化（基準：`c57699a`，2026-10-05）

- 重整首頁與登入頁，加入頁面專用樣式、純 CSS 骰子視覺、手機雙欄統計卡及可水平捲動的清晰活動表格；手機登入優先顯示表單。
- 首頁明確區分登入載入、驗證失敗、訪客、空資料及 API 錯誤；失敗不再顯示假的零筆數字。活動／連線可獨立重試，卸載及權限變更會取消請求，無活動頁權限時不顯示活動資料；加入清除篩選與即時筆數公告。
- 登入與條款頁共用安全返回路徑驗證，保留原頁、query 及 hash，拒絕外站與瀏覽器正規化繞過；新增顯示／隱藏密碼、可操作的錯誤提示及重複送出防護，保留既有短密碼帳戶相容性。
- 修正選單鍵盤操作、手機焦點循環、連線清單失敗重試及切換桌面寬度後仍鎖住背景的問題。Modal 同時鎖定頂列；通知改為可關閉的堆疊，避免互相覆蓋；同時發出的頁面可見度請求合併處理。
- 公開 JS／CSS／圖片／vendor 請求提前供應，免除 session 資料庫讀取與更新；整合測試驗證 GET、HEAD、304 均為零次 session get／touch，受保護 HTML 及代理路由仍維持授權流程。HTML 使用 `no-cache`，分享頁保留 `no-store`。
- 新增 `npm run test:website-browser`，以本機 API 測試資料及正式 CSP 驗證桌面／手機操作；同步更新中英文 README 與已追蹤的 `public/` 建置產物。未新增執行依賴；截圖與瀏覽器函式庫放在 repository 外，無需變更 `.gitignore`。
- 驗證：`npm run check` 通過（339 項測試，新增 29 項）、Chromium 桌面／手機 smoke test 通過、首頁／登入頁 axe WCAG A／AA 自動檢查未發現違規、`git diff --check` 通過。瀏覽器使用測試資料，尚未驗證真實 MySQL、正式登入或實際遠端主機，尚未部署至正式環境。

## WebRDP GPU 繪圖（基準：`2a01f31`，2026-09-28）

- WebRDP 桌面優先使用 WebGL 與高效能 GPU 提示繪製局部點陣圖，保留畫面內容；不支援 WebGL 時使用 Canvas 2D。
- 共用清除與繪圖路徑，避免預先取得 2D context 阻止 WebGL；處理 GPU context 遺失與還原後資源重建。
- 更新瀏覽器 smoke test 的像素讀取、中英文 README 與網站建置產物。
- 驗證：`npm run check` 通過（語法、建置、310 項測試）；目前環境未找到 Chromium，未執行瀏覽器 smoke test 或實體 GPU 驗證。

## WebRDP 解碼器 CSP 相容性修正（基準：`3200c13`，2026-09-28）

- 修正舊版 RLE 解碼器初始化使用 `eval`，遭正式環境的 `script-src 'self'` 阻擋，導致顯示「畫面解碼器尚未就緒，請重新整理頁面」的問題。改為直接初始化並保留既有 Module 設定。
- 新增禁止字串程式碼執行的瀏覽器環境回歸測試，驗證預設／自訂 Module 初始化及真實 16／24 位元壓縮畫面解碼；瀏覽器 smoke test 同步套用正式 CSP 並檢查解碼器就緒。
- 更新解碼器來源聲明、中英文 README 與 `public/vendor/webrdp` 建置產物。
- 驗證：`npm run check`（語法、建置、308 項測試）與 Chromium 瀏覽器 smoke test 均通過；已確認正式 CSP 下的解碼、設定儲存、輸入及重連流程，解碼器原始檔與建置產物逐位元相同。尚未部署或連線真實 RDP 主機。

## Android 0.2.0-beta.2 建置與遠端穩定性修正（基準：`56e8b09`，2026-09-27）

- 修正 session cookie 的生命週期判斷，登入 cookie 在 App 程序期間不會被誤當成過期；RDP RGBA 更新改用裁切矩形緩衝並加入尺寸、溢位及待處理資料上限檢查。
- 修正 SSH／Chromium 握手逾時、SSH 終端輸出裁切、RDP 連線逾時計時器清理、RDP 畫面 stride 驗證、公開分享巢狀檔案下載路徑及檔案選擇器取消後的暫存狀態。
- Chromium 畫面更新改用帶連線版本的 UI 合併佇列，避免重連時遺失最新畫面或由舊回呼回收新連線的畫面。
- 登入若需要重新接受條款會直接顯示條款畫面；401 清除 session 時同步清除畫面身份與頁面狀態，避免背景網路執行緒留下過期 UI。
- 以 adaptive launcher icon 取代填滿方形的 PNG，補上 Android 13 單色圖層與 `roundIcon` 設定，清除 Android Lint 圖示警告。
- 新增 RDP dirty tile 目的座標及過大畫面拒絕回歸測試；`testDebugUnitTest`（23 項）、`lintDebug`、`assembleDebug` 與 `assembleRelease` 全部通過。

## 網站控制台介面優化（基準：`56e8b09`，2026-09-27）

- 優化響應式控制台：桌面側欄會記住收合狀態；手機抽屜會鎖定背景捲動、支援 Escape 關閉、關閉後把焦點還原到觸發按鈕，關閉時亦不會讓隱藏連結留在鍵盤巡覽順序。
- 導覽分組項目補上圖示與可及性標籤，收合成圖示列時不再出現空白子項目。
- 新增頁面載入 spinner，統一表單字型、標題換行、卡片／表格 hover 狀態、手機主要操作按鈕寬度，以及活動表格的鍵盤水平捲動提示。
- 管理頁公告控制項補上隱藏標籤，管理及公開分享表格補上欄位語意，改善讀屏器巡覽。
- 訪客儀表板不再顯示私有工具連結；活動統計與列表會清楚提示需要登入。
- 重建已納入版本控制的 `website-part/public` 產物，並同步更新英文及繁體中文 README 功能說明。
- 驗證：`npm run check:js`、`npm test`（306 項）、`npm run build`、`git diff --check` 全部通過。

## Android 0.2.0-beta.1 原生網站功能移植（基準：`da93039`）

- Android 採網站深色配色、側欄與卡片設計，由使用者設定 HTTPS 網站；移除系統瀏覽器連線流程，不使用 WebView。
- 新增原生帳戶／條款／Discord 綁定、活動管理、檔案與公開分享、存取授權、Discord 伺服器管理及管理員操作畫面。
- 新增原生 SSH、RDP、Chromium 遠端畫面與輸入、命名 RDP 設定及 VLESS 設定匯出；切換畫面或進入背景會關閉遠端連線。
- 登入預設保存在記憶體，可選 Android Keystore 加密記住 session；Cookie 綁定來源，401／登出清除。裝置設定不保存遠端密碼。
- 網站新增共用條款文件、功能 API 目錄、OpenAPI 規格、授權連線 JSON；新增 RDP RGBA 協定及 Chromium 修飾鍵。修正 ACL 接受 UUID 使用者 ID。
- 更新 API 文件、中英文 README、Android 建置說明、Docker context 排除及 CI 測試報告附件。
- 驗證：Android 20 項測試通過，Debug APK 建置成功；Lint 無錯誤，1 項圖示外形建議。網站 305 項測試及前端建置通過。
- 限制：需同步部署新版網站後端；尚未完成真實帳號、實機及真實遠端主機驗收。任意第三方代理網站尚無原生適配器，需個別服務 API 才能整合；不會以內嵌網頁替代。

## Android Gradle wrapper 權限修正（基準：`701d853`）

- 在 Git 記錄 `android-part/gradlew` 的執行權限，修正 Linux CI checkout 後出現 Permission denied；本機檔案權限已設定，但先前未寫入 Git 索引。

## Android Beta CI 修正（基準：`5049656`）

- 明確安裝 Platform 35、Build Tools 35.0.0 及 platform-tools，避免 setup-android 預設下載已下架的 `tools` 套件而失敗。
- 此變更只影響 CI SDK 準備，Beta APK 與 App 功能不變。

## Android 0.1.0-beta.1（基準：`62f200a`）

- 新增原生 Android App：HTTPS 網站設定、登入／登出、R6 抽選、活動報名／取消及授權連線清單。
- 沿用網站 JSON API 與 session；cookie 僅保存在記憶體，連線服務由獨立登入的系統瀏覽器開啟。
- 新增 Gradle wrapper、HTTPS 網址單元測試與 GitHub Actions APK 建置流程。
- 更新中英文 README、Android 建置與驗收文件，以及本機 SDK、快取和簽章檔案忽略規則。
- Beta 使用 Debug 簽章 APK，適用 Android 8.0 以上；尚未完成實機與真實後端端到端驗收。
- 驗證：2 項單元測試通過，Android Lint 無問題，Debug APK 建置成功。

## 網站安全強化、前端拆分與建置產物精簡（基準：`32635dc`）

- 新增無依賴的 `src/middleware/security_headers.js`：所有第一方回應帶上 CSP（`default-src 'self'`、`frame-ancestors 'none'`、`script-src 'self'`）、HSTS（僅 HTTPS）、`X-Content-Type-Options`、`X-Frame-Options`、`Referrer-Policy`、`Permissions-Policy` 等；`/connect/<slug>/` 代理的第三方頁面會跳過，避免破壞上游網站。
- 新增 `src/middleware/origin_check.js`，對 `/api` 的非安全方法檢查 `Origin`／`Sec-Fetch-Site`，跨站請求回應 `403`。
- 新增 `src/middleware/login_throttle.js`，按帳號累計 `401` 失敗次數，超限回應 `429` 及 `Retry-After`；成功登入會清除計數。
- 密碼政策由 6 提高至 8 字元並加入常見密碼清單；登入端點仍接受既有較短密碼，前端註冊與改密碼輸入同步更新。
- 前端拆分：`App.jsx` 以 `PAGE_LOADERS` 動態載入各頁並以 `React.lazy`／`Suspense` 呈現，主 bundle 由 287.89 kB（gzip 87.65 kB）降至 166.50 kB（gzip 54.14 kB）；新增 `ErrorBoundary` 避免單頁錯誤造成白屏。
- 新增 `vite-plugins/html-head.mjs` 於建置時注入 favicon、manifest、theme-color、Open Graph 與私有頁 `noindex`；14 份 `frontend/*.html` 精簡為標題、樣式與入口，並修正 `chromium`／`remote`／`vless-tunnel` 的 `lang` 為 `en`。
- 新增 `frontend/static/robots.txt`；manifest `background_color` 改為 `#070b12`、`start_url` 改為 `/login.html`。
- 靜態快取：`/assets` 設 `public, max-age=31536000, immutable`，其餘設 `no-cache`，並移除手動 `?v=` 版本號。
- 新增 `GET /healthz`：資料庫可連線回應 `200 { status: "ok" }`，否則 `503`。
- 文件：更新 `README.md`、`README_HK.md`、`docs/API.md`。
- 驗證：`npm run check`（語法檢查、Vite 建置、274 項測試）全數通過；重複建置 SHA-256 一致（可重現）。

## 檔案列表樣式與 OpenWrt 啟動修正（基準：`68dc757`）

- 檔案頁依參考圖片改為深色緊密列表、藍色資料夾圖示、修改時間／儲存空間／類型／大小／建立時間欄位，操作收進每列「•••」選單；窄螢幕可水平捲動。資料夾顯示真實修改時間，缺少的建立時間顯示「—」。更新 README、檔案功能文件、CSS 版本及 public 建置產物。

- `website-part/start.sh` 新增 `startup` 指令，檢查 root、PM2 路徑與網站初始化狀態，儲存清單、備份既有服務並啟用開機啟動；`init` 在 OpenWrt 顯示適用指令，其他系統保留 PM2 原生流程。
- README／README_HK 補上安裝、驗證、root PM2 清單的作用範圍，以及資料庫與 HTTP 就緒狀態說明。
- 診斷期間發現資料庫 `localhost:33306` 拒絕連線，已由使用者修復；本次未修改資料庫設定或 npm 依賴。

## 控制台式框架

- 版面改為參考的控制台式框架：`App.jsx` 以 `.app-shell`（grid）包住左側導覽列與 `.app-main`（頂列＋頁面內容），已登入頁面全部套用；配色沿用原本品牌藍／青色，未改動色票。
- `frontend/src/components/NavBar.jsx` 由頂部橫向導覽改寫為側邊欄：品牌、`Main` 連結（Home／R6 Roller／Events／Files／Account），再來是可收合的 `Workspaces`（Remote／Chromium／VLESS）、`Connected websites`（`/api/connections`，首次展開才載入）與 `Administration`（Discord servers／Admin panel），底部固定帳號、登出與收合按鈕。
- 側邊欄支援寬螢幕圖示列收合（`data-nav-collapsed`，收合時圖示列仍可點擊，展開區塊會自動還原寬度）；≤1080px 改為覆蓋式抽屜，由頂列 ☰ 開啟，可用背景遮罩或 `Esc` 關閉。
- 新增頂列（`.topbar`）：顯示 `App.jsx` 的 `PAGE_TITLES` 對應頁面名稱，各頁不需重複實作標題列。
- 儀表板（`frontend/src/pages/DashboardPage.jsx`）重做：頁面標題＋主要動作、四張 KPI 卡（即將到來活動、我的報名、已連線網站、可用工具）、雙欄「Priority」事件清單與「Tools」工具清單，以及全寬面板（搜尋／狀態／排序篩選＋事件表格＋分頁）。
- 儀表板改由 `/api/events`（活動與報名狀態）及 `/api/connections`（已連線網站數）取得真實資料；活動狀態分為 Joined／Signup open／Full，支援關鍵字搜尋、狀態篩選、依開始時間或報名人數排序、每頁 5 筆分頁，載入中與無資料皆有空狀態。
- 共用樣式新增 token `--sidebar-width`、`--sidebar-rail`、`--topbar-height`，以及 `.app-shell`／`.sidebar`／`.topbar`／`.stat-card`／`.split-grid`／`.list-row`／`.tool-row`／`.filter-bar`／`.data-table`／`.pager` 等元件樣式；移除已不使用的 `.navbar-inner`、`.nav-toggle`、`.dashboard-hero`、`.feature-cards` 等規則。
- 修正 `.main-content` 在窄螢幕會被內部表格撐寬的問題（改為 `width: 100%` 搭配 `max-width`），14 個頁面在 390／768／1024／1440px 皆無水平溢出。
- `frontend/*.html` 樣式版本參數更新為 `?v=20260917-ui3`；`test/frontend/app_shell.test.mjs` 改為驗證新框架（側邊欄、頂列、KPI 卡、工具清單）並新增表格篩選／排序／分頁測試。
- 驗證：`npm run check`（語法檢查、Vite 建置、252 項測試）全數通過；另以本機 Chromium 對儀表板（390／1024／1440px、收合圖示列、抽屜）及各頁截圖比對。

## 已推送：UI 設計系統重做（`6f6e233` → `e2794df`）

- 重做 website-part 前端 UI：以單一設計系統取代舊紫色主題與 Remote／VLESS 頁各自為政的配色，統一使用品牌藍 `#1c6ba0`（同時是 PWA theme color）搭配青色 `#66d9c5` 作為次要強調色。
- `frontend/static/css/style.css` 改寫為 token 化設計系統：深藍色階表面、`--radius`／`--shadow`／`--ring` 等形狀與層次變數、一致的表單、按鈕（primary／outline／danger／roll）、tabs、表格、badge、modal、toast、empty state 與 focus ring。
- 導覽列重做為 sticky 玻璃質感頂欄：品牌標記、主要連結群組、`Workspaces ▾`（Remote／Chromium／VLESS）、`Websites ▾`（已連線網站）、`Manage ▾`（Discord servers／Admin）、使用者膠囊與登出；≤1080px 改為 `Menu` 收合抽屜，並新增 skip link 與 `#main-content` 頁面錨點。
- 導覽分組後，`page-visibility` 與 `remoteAvailable` 過濾仍套用於選單內項目；`/api/connections` 仍於首次展開 `Websites` 時載入一次。
- Dashboard 改為 hero（問候、說明與主要動作按鈕）加上工具卡片格；卡片加上 icon tile、hover 位移與箭頭提示。
- 登入頁改為左右版面：左側品牌說明、右側登入／註冊卡片（tab 結構、`role="alert"` 錯誤訊息與所有 id 維持不變）。
- Remote／WebRDP、SSH、Chromium、VLESS 與 FnOS 檔案頁改用同一組 token 與元件樣式；Chromium 網址列與檔案頁輸入框改為深色 inset 樣式。
- `frontend/static/css/files.css` 以共用 token 重寫（檔案列表、分享面板、breadcrumbs、上傳欄位），不再使用獨立的灰藍色硬編碼。
- `frontend/*.html` 的樣式版本參數更新為 `?v=20260917-ui2`，避免部署後瀏覽器沿用舊 CSS。
- 重新建置 `website-part/public` 產物，並更新 `test/frontend/nav.test.mjs`：改為驗證分組選單（Workspaces／Manage）、`page-visibility` 於選單內仍生效，以及一次僅開啟一個選單。
- 更新 README／README_HK（新增設計系統段落，並修正 Discord 伺服器管理頁的新導覽路徑）與 `.gitignore`（涵蓋 symlink 形式嘅 `node_modules` 及瀏覽器 crash dump）。
- 驗證：`npm run check`（JSX／Node 語法檢查、Vite 建置、251 項測試）全數通過；另以本機 Chromium 對 13 個頁面與 390／1024／1280／1440 寬度截圖比對版面（截圖僅為本機驗證，未納入版本庫）。

## 已推送：FnOS 檔案管理與分享（`d17e122` → `6f6e233`）

- 新增 Router 網站 FnOS 檔案管理與分享功能，限定存取已設定嘅儲存目錄。
- 依 `31efd56` 的 React 架構移植前端：`frontend/files.html` 與 `frontend/share.html` 掛載共用 bundle，邏輯在 `frontend/src/pages/FilesPage.jsx`、`SharePage.jsx`，API 包裝在 `frontend/src/lib/filesApi.mjs`，樣式在 `frontend/static/css/files.css`。
- 支援目錄導覽、目前目錄搜尋、串流下載、上傳、新增資料夾、同磁碟重新命名及刪除檔案／空目錄；上傳上限 1 GiB 且不覆蓋同名檔案。
- 綁定 LiuLian 帳號 ID 管理讀取、寫入及分享授權，其他帳號可提出存取申請。
- 新增免登入分享碼，支援 1 至 168 小時期限、子目錄瀏覽、撤銷及 SHA-256 雜湊儲存。
- 新增 migration `018` 建立檔案權限及分享資料表；用戶 ID 相關欄位依 migration `017` 使用 `VARCHAR(64)`，避免 UUID 寫入失敗。
- 新增 migration `019` 修正版本衝突：舊版未發佈的檔案 migration 曾佔用 `017`，令部分資料庫略過 UUID 欄位加寬，`019` 會重新逐欄檢查並套用。
- 新增 SFTP 主機金鑰驗證、路徑與權限測試，以及前端 `files_page`／`share_page` 測試與無障礙頁面條目測試。
- 已重建 `website-part/public` 建置產物，並更新 README／README_HK、`docs/API.md`、`docs/file-browser.md`。


## 版本總覽

- **Discord Bot 基礎與核心功能**：建立 Discord Bot、指令／本地化、MySQL 私人語音頻道、R6 地圖與幹員抽選、伺服器事件記錄。
- **架構重整與網站管理台**：拆分 Discord／Website runtime，建立共用資料層、帳號／RBAC、連線管理、代理與行動版頁面。
- **可靠性與安全性**：補強資料庫 migration、非同步與更新流程、session／認證、輸入驗證、錯誤資訊遮罩、遠端連線 allowlist 與 Chromium 安全邊界。
- **活動、遠端工作區與 VLESS**：加入社群活動與排程公告、SSH／RDP／WebRDP、Chromium CDP 工作區，以及 VLESS Reality 設定輸出。
- **品質與維運**：建立 Python／Website 測試基線、CI、Docker／PM2 啟動方式、API／部署／migration 文件與可及性改善。

## 目前版本重點

- Discord 端支援 R6 抽選、私人語音頻道、權限與管理指令、多語系、事件／稽核記錄及 Git 更新器。
- Website 端為 React（Vite 建置）多頁應用，支援帳號與 session、RBAC、群組／伺服器管理、活動公告、連線代理、SSH／RDP／WebRDP、Chromium CDP 與 VLESS Tunnel。
- 部署需特別確認 session secret、SSH／RDP／Chromium allowlist、資料庫設定、簽署 Git commit 信任鏈及網站服務啟動方式。


## 2026-09-05 — RDP 客戶端重建

- 以模組化客戶端取代舊 webrdp.js：集中連線狀態、bitmap 解碼與輸入生命週期。
- 修正重連時累積事件監聽、全域鍵盤攔截、縮放座標與擴充鍵旗標。
- 修正未壓縮畫面的像素格式／方向，以及舊 RLE 解碼器的 24-bit 紅藍通道；解碼資料在釋放記憶體前複製。
- 增加連線逾時、取消、晚到事件防護與輸入驗證；實際連線使用驗證後 IP。
- 連線前重載 session；斷線與關機會清理仍在協商中的 RDP TCP socket。
- 密碼送出後清空，斷線後需手動重連；保留現有設定檔與 .rdp 下載功能。
- 新增 RDP 單元／回歸測試與可重跑的 Puppeteer 瀏覽器 smoke test。
- 真實 Windows RDP 主機未連線測試；完整網站測試另有兩項既有失敗（session secret 測試值與代理 CSP 預期）。

## 2026-09-05 — RDP 內網允許清單修正

- 依使用者授權，允許明確符合 RDP_ALLOWED_HOSTS 的內網主機或 IPv4 CIDR。
- 修正通過允許清單後仍被內網 IP 檢查拒絕的問題；空清單及清單外限制維持不變。
- 保留驗證後 IP 連線與現有 SSH 規則。
- 補上 .env 範例、README 與回歸測試，包含文件範例網段 192.0.2.0/24 嘅寫法。

## 2026-09-05 — 每帳號多組加密 RDP 設定

- 新增 migration 016 與 website_rdp_profiles，支援每位使用者多組命名連線。
- 新增帳號隔離的清單、新增、讀取、更新及刪除 API；清單不回傳密碼。
- 依使用者要求，連線資料與密碼使用 AES-256-GCM 加密保存；不寫入 localStorage。
- 新增設定選單、名稱、新增／載入／儲存／刪除控制；更新時密碼留空保留舊密碼。
- 保留舊版單組設定，提供另存為命名設定的流程；需設定 REMOTE_CREDENTIAL_ENCRYPTION_KEY。
- 補上 API、加密、跨帳號隔離、migration 及前端操作測試與文件。
- 驗證：新增測試與瀏覽器 smoke test 通過；完整網站測試 230 通過、2 項既有失敗。未連線實際 MySQL 或 Windows 主機驗證。


## 2026-09-05 — 修正網站 CI 測試

- 修正 production session secret 測試 fixture，使其符合程式要求的至少 32 字元長度。
- 更新 WebSocket proxy header 測試，驗證目前保留 upstream browser security policy headers 的行為。
- 本機工作區工具暫時無法啟動，因此修正已直接提交至 `master`，待 GitHub Actions 重新驗證。

## 2026-09-17 — 網站前端改寫為 React

- 以 React 18 與 Vite 重寫 website-part 前端，Express 路由、session、頁面權限與 page visibility 行為維持不變。
- 保留原本的頁面網址（`/login.html`、`/index.html`、`/roller.html`、`/admin.html`、`/remote.html` 等），每個入口只掛載同一個 React bundle。
- 新增 `website-part/frontend/`：`src/pages` 為各頁面元件、`src/components` 為導覽／tabs／modal／toast、`src/hooks` 為 auth、page visibility、busy-state 與 toast hooks。
- 與框架無關的邏輯改放在 `frontend/src/lib`：API client、auth store、dialog 焦點管理、Chromium session 及 RDP client／input／bitmap。
- CSS、圖示、manifest 與 Socket.IO／RDP 解碼器等第三方資源移至 `frontend/static`，建置後輸出到 `website-part/public`（含 `/assets/*.js`，已納入版本控制）。
- 前端測試改為 React 元件測試，使用 `node:test` + jsdom，並以 esbuild JSX loader 轉換 `.jsx` 與 JSX 測試檔；CI 新增重建檢查，`website-part/public` 過期會直接失敗。
- 未連線實際 Windows RDP 主機或 MySQL 驗證；`npm run check`（語法檢查、建置、227 項測試）全部通過。

## 2026-09-17 — 修正新資料庫無法註冊帳號

- 實際啟動網站後發現註冊 API 回 500：`ER_DATA_TOO_LONG: Data too long for column 'id'`。
- 原因：migration 001 將 `website_users.id` 及所有 `user_id`／`created_by` 欄位設為 `VARCHAR(30)`，但程式使用 `crypto.randomUUID()`（36 字元），因此由 migration 建立的新資料庫完全無法新增帳號。
- 新增 migration 017：先由 `information_schema` 讀出參照 `website_users` 的外鍵（含刪除／更新規則）並 drop，將上述欄位擴為 `VARCHAR(64)`，再依原規則重建外鍵；長度已足夠的欄位會跳過，可安全重跑。
- 驗證：以本機 MariaDB 10.11 實際套用，16 個欄位變為 `varchar(64)`、9 個外鍵全部還原，之後註冊、登入、頁面與 API 請求全部成功；另新增 2 個 migration 回歸測試。

## 2026-09-21 — 檔案頁新增 ZIP 打包下載

- 檔案列表新增核取方塊與表頭全選；勾選後可按「打包成 ZIP 下載」，資料夾列的「•••」選單亦提供「打包下載」。
- 新增 `POST /api/files/archive`：直接從 FnOS 串流讀取並產生單一 ZIP，Router 不暫存整份內容；同樣需要 `X-Files-Request` 標頭與讀取權限。
- 新增 `src/services/zip_archive.js`：不依賴第三方套件，以 deflate／store、資料描述元、CRC-32 與 UTF-8 檔名串流寫入 ZIP。
- 限制：單次最多 50 個選取項目、2000 個壓縮項目，未壓縮內容上限 4 GiB；目錄遞迴展開並保留空資料夾，符號連結略過，已壓縮的影音／壓縮檔以原樣存放。
- 不同磁碟的同名項目改用儲存目錄相對路徑避免覆蓋；單選檔名為「名稱.zip」，多選為 `FnOS-YYYYMMDD-HHMM.zip`，非 ASCII 名稱以 `Content-Disposition` 的 UTF-8 形式傳遞。
- 前端在使用者點擊當下先取得儲存位置並把建議檔名送到伺服器（伺服器會重新驗證檔名後回應相同名稱）；不支援 File System Access API 時回退為 blob 下載，取消儲存對話框不會送出打包請求。
- 更新 `docs/file-browser.md`、`docs/API.md`、`README.md` 及 `README_HK.md`。
- 驗證：`npm run check` 全數通過（語法檢查、重新建置 `public/`、286 項測試）；產出的 ZIP 另以獨立解壓實作讀回驗證。

## 2026-09-22 — 分享頁可打包成 ZIP

- 分享頁新增核取方塊、表頭全選與「打包成 ZIP 下載」；選取內容以重複的 `paths` 表單欄位送到 `POST /api/files/shared/archive`，由瀏覽器原生下載，不在前端暫存整份壓縮檔。
- 打包一律以分享的 `source_path` 為界重新解析，無法存取分享以外的內容；單一檔案分享、空選取及超過 50 個項目回應 `400`，分享碼無效／過期回應 `404`。
- 修正實機發現的問題：`ZipArchive` 寫完壓縮檔後沒有結束 HTTP 回應，瀏覽器會一直等待；`finish()` 現在會關閉輸出，並新增以真實 HTTP 驗證「回應以 ZIP 結尾記錄結束」的測試。
- 修正另一個實機發現的問題：空字串名稱會解析到分享根目錄並開始打包整個資料夾；兩個打包端點與儲存層都改為拒絕空名稱。
- 更新 `docs/file-browser.md`、`docs/API.md`、`README.md`、`README_HK.md`；`npm run check` 全數通過（291 項測試）。

## 2026-09-24 — 分享資料夾一鍵下載

- 分享頁新增「下載整個分享資料夾」，直接以原生表單下載 ZIP，無須逐項勾選。
- 新增 `POST /api/files/shared/archive-all`，驗證分享碼及資料夾類型後，以既有串流 ZIP 打包分享根目錄及子目錄；維持 2000 項目與 4 GiB 上限。
- 新增前後端測試，涵蓋一鍵送出、單檔分享拒絕、無效與過期分享碼；`npm run check` 通過（292 項測試）。
- 更新 README 與檔案功能說明，重建已納入版本控制的 `website-part/public`。

### 修正下載按鈕沒有反應

- 分享頁原本把下載表單送進隱藏 iframe；伺服器若回傳錯誤，頁面無法顯示。改為由目前分頁接收下載，成功時瀏覽器照常儲存附件，失敗時可看到伺服器回應。
- 此次修正涵蓋整個資料夾、勾選打包與單檔下載的表單行為。
