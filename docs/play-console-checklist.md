# Play Console の操作（帰宅後、アカウント kaz@re-x.info。TapSign と同じ開発者アカウント）

## A. 内部テストに出すまで（これだけで参加リンクが出る）
1. 「アプリを作成」：アプリ名 `Corp Libre VPN`／既定の言語 日本語／アプリ／無料／宣言 2 つにチェック。
2. 「テストとリリース → テスト → 内部テスト」→「新しいリリースを作成」。
3. アプリの署名：**「Google が生成する鍵」は選ばず**、「アプリ署名鍵を変更」→「Java KeyStore から鍵をエクスポートしてアップロード」。画面の `pepk.jar` と暗号化の公開鍵をダウンロードし、画面のコマンドの `--keystore` に `~/keys/corp-libre-vpn/app-signing.jks`、`--alias` に `app-signing` を指定して実行、できた zip を登録。パスワードはキーチェーンの `rex.release.corp-libre-vpn`。
4. AAB を画面からアップロード：`~/work/cc-multivpn-client/demo/release-v19/corp-libre-vpn-v19-upload.aab`
   リリースノート：`内部テストの最初の版です。` → 保存 → 公開。
5. 「テスター」タブ：メールのリストを作り（自分を入れる）、**参加リンクをコピー**（これを返してください）。
6. 「ユーザーと権限」：出荷用サービスアカウントに、このアプリの「テスト版トラックへのリリース」を付ける（次回から fastlane）。

## B. 聞かれたら入れる内容（内部テストでは一部は後でよい）
| 項目 | 入れる内容 |
|---|---|
| 短い説明／詳しい説明 | `fastlane/metadata/android/ja-JP/` の 2 ファイル |
| アイコン／スクリーンショット | 同 `images/`（版17 の画面） |
| VpnService | 「VPN が主な機能のアプリです。利用者または組織の管理者が指定した接続先へ、WireGuard または IKEv2/IPsec で暗号化した通信路を作ります。指定されたアプリの通信だけを通すことができます。通信の内容を収集・販売せず、広告もありません。」 |
| フォアグラウンドサービス（systemExempted） | 「VPN 接続を保つためのサービスです。VpnService を使うアプリとして systemExempted の型で動かします。」 |
| データの安全性 | 収集なし・共有なし（解析・広告の SDK は入れていない。接続先の設定は端末内にだけ保存） |
| 広告／対象年齢／カテゴリ | 広告なし／18 歳以上／ツール（または仕事効率化） |
| 権限 | INTERNET、VIBRATE、FOREGROUND_SERVICE（systemExempted）、起動完了の受信 |

## C. 一般公開の前に残るもの（内部テストには不要）
- 個人情報の扱いのページの公開（下の文案。公開場所は要決定）と問い合わせ先
- 端末内の開示画面、90 秒以内の審査用動画、審査担当が使える接続先と設定ファイル
- 掲載用の横長画像（1024×500）

### 個人情報の扱い（文案、未公開）
> Corp Libre VPN（提供：株式会社RE-X）は、利用者の情報を当社へ送信・収集しません。接続の設定（鍵や証明書を含む）は端末内にのみ保存し、アプリを削除すると消えます。通信は、利用者または組織の管理者が指定した接続先へ送られます。その先での取り扱いは、接続先を運営する組織の定めによります。解析・広告の仕組みは使いません。問い合わせ：（窓口を記入）

## D. Windows PC の Chrome で進める場合（操作する担当向け）
- ログイン（パスワード・2段階認証）は user 本人が入力する。URL: https://play.google.com/console （kaz@re-x.info）
- AAB は WSL から取りに来る：`scp kaz@192.168.210.178:/Users/kaz/work/cc-multivpn-client/demo/release-v19/corp-libre-vpn-v19-upload.aab /mnt/c/Users/kazus/Downloads/`
  取得後の sha256 が `255c4d37752c9e91ba5b44c1c54f2304cf6fac80c05c9df78290891b5b6a335a` であること。
- **署名鍵（~/keys/）は Windows へコピーしない。** A-3 は、Console から `pepk.jar` と暗号化の公開鍵をダウンロードし、画面に出るコマンドと2つのファイルの場所を libre-vpn 担当へ渡す（Mac へは `scp … kaz@192.168.210.178:/Users/kaz/work/cc-multivpn-client/demo/play-signing/`）。担当が Mac で実行し、できた zip の場所を返すので、それを Windows に取って登録する。
- A-6 と fastlane（2回目以降の出荷）は Mac 側で担当が行う。最初の AAB は画面からアップロードする。
