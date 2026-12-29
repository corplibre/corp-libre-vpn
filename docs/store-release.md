# ストア公開（Corp Libre VPN）— 段取りと判断点

状態（2026-12-13）：版16 の APK と AAB はビルドできる。**署名が開発用の公開鍵（React Native の debug.keystore）のまま**なので、Play には上げられない。Play・App Store への申請や登録はしていない。

## 1. リリース署名への切り替え
- 今の鍵は誰でも持てる。掲載に関係なく切り替える。
- **利用者のデータ**：鍵の系譜（APK 署名の v3 ローテーション、旧＝debug 鍵 → 新）を付けた版を先に上書きで配れば、入れ直しは要らない見込み（poc が仮想端末で確認、Xperia は未確認）。**系譜なしで切り替えると上書きできず、アンインストール＝接続先などの保存データが消える**。MDM 配布も失敗する。
- Android 9 未満は系譜に対応しない（このアプリの下限は 7）。該当端末があれば入れ直しになる。
- Play App Signing：**当社の鍵を持ち込む**（Google 生成にすると、横から入れた版と Play の版で署名が違い、乗り換えが入れ直しになる）。最初の登録で決まる。あわせてアップロード鍵を別に作る。
- 鍵の置き場と控え（紛失するとアップロードができなくなる）は user の判断。**確認が来るまで鍵は作らない**。
- 電話アプリとの状態の受け渡しはパッケージ名で確認しているので、鍵の切り替えの影響は受けない。

## 2. Play 内部テストまで（あなた＝user の操作は ★）

用意済み：鍵の作成手順（`scripts/release-keys.sh`）、乗り換え用の署名（`scripts/sign-rotation.sh`）、署名した AAB の作り方、掲載の画像（`store/`）。どちらの手順も使い捨ての鍵で通しを確認した（本番の鍵は未作成）。

### 手順 A：鍵（作成済み）
poc 担当が作成した（user 20:39 承認）。置き場 `~/keys/corp-libre-vpn/`、説明 `~/keys/README.md`、パスワードはキーチェーン `rex.release.corp-libre-vpn`。**Mac の外の控えは未作成**（user）。
署名済み AAB（アップロード鍵）：`demo/release-v19/corp-libre-vpn-v19-upload.aab`。

### ★手順 B：Play Console（名義は RE-X。同じアカウントが内部テストに使われているので、登録料と本人確認は済んでいる見込み。画面で未完了の表示があれば、そこで対応）
1. 「アプリを作成」：名前 `Corp Libre VPN`、言語 日本語、アプリ、**無料**。
2. 「テスト → 内部テスト」：テスターのメールのリストを作る。
3. 「新しいリリースを作成」→「アプリの署名」→ **「アプリ署名鍵を変更」→「Java KeyStore から鍵をエクスポートしてアップロード」**。画面が `pepk.jar` と暗号化の公開鍵、実行するコマンドを出す。コマンドの `--keystore` に `app-signing.jks`、`--alias` に `app-signing` を指定して実行し、出力の zip を登録する。（Google 生成の鍵は選ばない。あとで変えられない）
4. 署名した AAB を作る（当方でも、鍵のパスワードを渡さず、あなたの端末で実行できる）：
   `cd app/android && LIBRE_UPLOAD_STORE_FILE=~/keys/corp-libre-vpn/upload.jks KEY_PASSWORD=… ./gradlew bundleRelease`
   出力：`app/android/app/build/outputs/bundle/release/app-release.aab`
5. その AAB を内部テストにアップロードして公開。最初の 1 回は画面から。

### 乗り換え（端末に横から入れた版があるもの）— user の判断待ち
- **推奨：入れ直し**（アンインストールして入れる。**保存した接続先は消える**）。管理端末は MDM の appConfig で配り直せる。それ以外は設定ファイルを読み込み直す。
- 上書き更新が要る場合は、公開の debug 鍵に permission を許可した lineage が要る（試験端末で成功を確認）。その鍵で署名した別アプリが、このアプリの signature 権限を得られる引き換えがある。
- 今の本番 lineage（permission なし）では上書きできない。

### fastlane（user 2026-12-13 20:58：内部リリースは fastlane で）
電話アプリと共通の実行手順は poc の `~/work/cc-mdm-poc/play/`（README.md）。下は、この repo だけで動かす場合。
設定は `fastlane/`（`Fastfile`、`Appfile`、掲載文とリリースノート）。サービスアカウントの鍵は**パスだけ**を環境変数で渡し、repo に入れない。
```bash
export SUPPLY_JSON_KEY=<Play のサービスアカウント JSON のパス>
fastlane play_status                      # 読むだけ
fastlane upload_internal aab:$HOME/work/cc-multivpn-client/demo/release-v19/corp-libre-vpn-v19-upload.aab version_code:19
```
- `upload_internal` は、署名なし・開発用の鍵の AAB と、リリースノートの無い版を送る前に止める。既定は下書き（`release_status:completed` で公開）。
- **画面が要るのは最初だけ**：アプリの作成、アプリ署名鍵の登録、テスターの登録、初回の AAB アップロード（API は、一度も版が無いアプリには使えない）。2 回目以降は上のコマンド。
- サービスアカウントに、このアプリへの権限が要る（Play Console の「ユーザーと権限」、user）。
- 実行はまだしていない（ガードの動作だけ確認）。

## 3. 本番公開の前に直すもの（内部テストには載せられても、一般公開できない）
1. （解消）加入者番号とパスワードで追加する画面は外した（user 18:34）。平文 HTTP の許可も外した。
2. **配布アカウントを、認証後に一覧へ自動で出す仕組み（IdP ログインからの自動発見）が未実装**。今、自動で出るのは MDM で配った端末だけ。それ以外は設定ファイルの読み込みか手動。審査担当には設定ファイルを渡す。
3. IKEv2（加入者認証）の部品 free5gc/ike にライセンスの明示が無い。IKEv2 を含むビルドは内部テスト配布に限り、この件は一般公開の段になったら改めて扱う（2026-12-29 決定。upstream への問い合わせはしない）。n3ue 本体と ursp は `demo/n3ue` に取り込んだ。
4. 端末内の開示画面（接続の同意の前に、何を扱うか）。
5. 個人情報の扱いの公開ページ（URL）、問い合わせ先。
6. 対応端末は arm64 のみ（`app/plugins/with-release-build.js` で絞った）。

## 4. Play の申告と掲載（文案）
- **VpnService の申告**：「Corp Libre VPN は VPN が主な機能のアプリです。利用者または組織の管理者が指定した接続先へ、WireGuard または IKEv2/IPsec で暗号化した通信路を作ります。指定されたアプリの通信だけを通すことができます。通信の内容を収集・販売せず、広告もありません。」（事実の確認が要る点：端末の外へ送る記録が無いこと）
- 審査用の 90 秒以内の動画（起動 → 開示 → 同意する場合としない場合）と、**審査担当が試せる接続先と資格**。今は社内の網しか無いので、公開の試験用サーバーが要る。
- 短い説明：「会社の回線に、安全につなぐ VPN」
- 詳しい説明：「Corp Libre VPN は、組織のネットワークへの暗号化した接続を作るアプリです。WireGuard と IKEv2/IPsec に対応し、管理者が端末管理（MDM）から設定を配れます。接続の状態、通信量、接続時間を一目で確認できます。」
- データの安全性：収集なし、を想定（送信する情報の洗い出し後に確定）。
- 対象 API は 36（現行の要件を満たす）。

## 5. App Store
- **このアプリの iOS 版はまだ無い**（Android のみ）。手元にあるのは Network Extension の試作（`demo/ios`）だけ。App Store は「iOS 版を作る」が最初の作業。
- 要件（[App Review 5.4](https://developer.apple.com/app-store/review/guidelines/)）：組織のアカウント、NEVPNManager（独自のトンネルは Network Extension の権限）、データの扱いの画面内の明示。暗号の輸出の申告（フランスを含む扱いは未確認）。
- GPL の版（strongSwan 同梱）は App Store に出さない。

## 参照
[VpnService の方針](https://support.google.com/googleplay/android-developer/answer/12564964)／[署名](https://developer.android.com/studio/publish/app-signing)／[対象 API](https://support.google.com/googleplay/android-developer/answer/11926878)
