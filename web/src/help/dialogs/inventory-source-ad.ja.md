---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceAdFields.vue
---

# Active Directory ソースを編集

ソースは、Active Directory ドメインのコンピューターアカウントから、管理対象インベントリのホストとグループを取り込みます。Sync を押すたびにドメインが読み込まれ、ホストとグループがドメインと同じ状態に保たれます。

## 名前 {#inventorySourceForm-name}

ソースの名前です。カードと、ソースが取り込んだホストの横に表示されます。必須の項目です。

## ドメインコントローラー {#inventorySourceAd-servers}

ドメインコントローラーの完全な DNS 名です (例: `dc01.corp.example.com`)。名前を入力するたびに Enter を押します。名前はコントローラーの証明書に含まれる名前のいずれかである必要があるため、ドメイン名や IP アドレスは通常使えません。ポートも付けられます: `dc01.corp.example.com:636`。複数のコントローラーは指定した順に試され、前のものが応答しないときに次のものが使われます。必須の項目です。

## アカウント {#inventorySourceAd-key}

キーのストアにある、パスワードでログインのタイプのキーです。コンピューターアカウントを読み取れる通常のドメインアカウントを保存します。ユーザー名にはドメインを含める必要があります: `svc@corp.example.com` または `CORP\svc`。必須の項目です。

## フォルダー {#inventorySourceAd-searchBases}

読み込む組織単位の識別名です (例: `OU=Servers,DC=corp,DC=example,DC=com`)。内側のフォルダーにあるコンピューターも読み込まれます。各フォルダーがグループになり、内側のフォルダーはパスで名付けられた子グループになります (例: `servers_web`)。空の場合はドメイン全体です。

## Windows サーバーへの接続 {#inventorySourceAd-windowsConnection}

Windows ホストに設定する接続変数を選びます。WinRM (5985) は `ansible_connection: winrm`、ポート 5985、NTLM を設定します。SSH は `ansible_connection: ssh` とシェル `cmd` を設定します。設定しないを選ぶと何も書き込まないため、変数はグループまたはホストで自分で設定してください。Windows 以外のホストには設定されません。サーバー用のユーザー名とパスワードは、インベントリの「ユーザー資格情報」から取得されます。

## 暗号化 {#inventorySourceAd-encryption}

LDAPS はポート 636 に接続します。StartTLS はポート 389 に接続してから暗号化を有効にします。ポート 636 が閉じている場合は StartTLS を使ってください。暗号化なしの接続はできません。

## CA 証明書 {#inventorySourceAd-caCert}

ドメインの認証局のルート証明書を PEM 形式で入力します。Semaphore サーバーがまだ信頼していない場合に必要です。空の場合はシステムの証明書が使われます。ドメインに参加しているマシンでは `certutil -ca.cert root.cer` で保存できます。その後、`certutil -encode root.cer root.pem` で PEM に変換します。

## 無効なコンピューターを含める {#inventorySourceAd-includeDisabled}

ディレクトリで無効になっているコンピューターアカウントも取り込みます。既定ではオフです。

## フィルター {#inventorySourceAd-filter}

レコードを選ぶ LDAP フィルターです。既定は `(objectCategory=computer)` です。サーバーだけを取り込むには `(&(objectCategory=computer)(operatingSystem=*Server*))` を使います。

## ホスト名の属性 {#inventorySourceAd-hostNameAttribute}

ホスト名を取得するディレクトリのフィールドです。既定は `dNSHostName` です。値が空のレコードはスキップされます。

## 追加の属性 {#inventorySourceAd-extraAttributes}

ホスト変数に `ad_<名前>` としてコピーする、ディレクトリのその他のフィールドです。たとえば `description` は `ad_description` になります。

## 接続を確認 {#inventorySourceForm-check}

画面の設定でディレクトリを読み取り、何も保存しません。同期で取り込まれるホストとグループの数、最初のいくつかの名前、すでにインベントリにあるホストがどうなるかを表示します。ディレクトリが拒否した場合は理由を表示します。

## スケジュールで同期 {#inventorySourceForm-syncEnabled}

Sync を押さなくてもソースが同期されます。オフにするとスケジュールが一時停止し、間隔は保持されます。

## 間隔 {#inventorySourceForm-syncInterval}

同期の終了から次の同期までの分数で、1 から 525600 までです。手動で同期すると間隔は最初から数え直されます。失敗した同期は間隔の後に再試行されます。ユーザー名またはパスワードが拒否されると、スケジュールは止まります。アカウントを直してから、手動で同期を開始してください。
