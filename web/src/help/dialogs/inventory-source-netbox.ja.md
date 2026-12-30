---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceNetboxFields.vue
---

# NetBox ソースを編集

ソースは、NetBox のデバイスと仮想マシンから、管理対象インベントリのホストとグループをインポートします。Sync を押すたびに NetBox が読み込まれ、ホストとグループがそれに合わせられます。

## 名前 {#inventorySourceForm-name}

ソースの名前です。カードと、ソースが取り込んだホストの横に表示されます。必須の項目です。

## NetBox のアドレス {#inventorySourceNetbox-url}

NetBox のアドレス。例: `https://netbox.example.com`。このフィールドは必須です。

## トークン {#inventorySourceNetbox-key}

キーストアの文字列タイプのキー。NetBox の API トークンを保持します。読み取り専用のトークンで十分です。このフィールドは必須です。

## 取得対象 {#inventorySourceNetbox-include}

読み込むレコード。デバイスと仮想マシン、デバイスのみ、または仮想マシンのみ。

## 絞り込み {#inventorySourceNetbox-filterAdd}

レコードを選ぶ条件。条件はパラメータと値で、書いたとおりに NetBox へ渡されます。例: `status` = `active`。`has_primary_ip`、`tenant__n`、`cf_env` など、NetBox が知っている任意のパラメータを使えます。同じパラメータを繰り返すと、そのいずれかの値に一致するレコードが対象になり、異なるパラメータは一緒に絞り込みます。`tag` パラメータは例外で、繰り返すとすべてのタグを持つレコードだけが対象になります。NetBox が知らないパラメータはエラーになります。空の場合はすべてのレコードです。

## グループ化の基準 {#inventorySourceNetbox-groupBy}

グループを作る特徴: `site`、`role`、`platform`、`tenant`、`tag` など一覧のもの、またはフィールドのパス(例: `custom_fields.environment`)。グループ名は特徴と値で決まります。例: `site_dc1`、`role_router`、`environment_prod`。空の場合、ホストはグループに入りません。

## 証明書を検証する {#inventorySourceNetbox-verifyCertificate}

NetBox の証明書を検証します。Semaphore が証明書を信頼していない場合は、その認証局の証明書を下のフィールドに貼り付け、検証はオンのままにしてください。検証をオフにすると、ネットワーク上の第三者が NetBox になりすましてトークンを取得できます。

## CA 証明書 {#inventorySourceNetbox-caCert}

NetBox の証明書を発行した認証局のルート証明書を PEM 形式で入力します。Semaphore サーバーがまだ信頼していない場合に必要です。空の場合はシステムの証明書が使われます。

## 接続アドレス {#inventorySourceNetbox-address}

ホストのどのアドレスを `ansible_host` にするか。プライマリアドレスまたはアウトオブバンドアドレス。アウトオブバンドアドレスがないホストにはプライマリアドレスが使われます。

## ホスト名 {#inventorySourceNetbox-hostName}

ホストの呼び名。既定ではレコードの名前です。同じ名前のレコードはすべてスキップされ、その名前はソースのカードに表示されます。名前の中の空白、カンマ、角括弧、コロンは `_` に置き換わります。

## フィールドのパス {#inventorySourceNetbox-hostNameField}

名前を持つレコードのフィールドのパス。例: `custom_fields.fqdn`。フィールドが空のレコードにはレコードの名前が付きます。このフィールドは必須です。

## プラットフォームを ansible_network_os に書き込む {#inventorySourceNetbox-networkOs}

`ansible_network_os` にホストのプラットフォームの短い名前を書き込みます。既定ではオフです。

## 構成コンテキストを追加する {#inventorySourceNetbox-configContext}

ホストの構成コンテキストを変数 `config_context` として追加します。既定ではオフです。

## 複数形の名前 {#inventorySourceNetbox-pluralNames}

グループと変数の名前を複数形にします。グループは `sites_dc1`、`device_roles_router`、変数はリストで `sites: [dc1]`。既定ではオフで、その場合グループは `site_dc1`、`role_router`、変数は `site: dc1` です。

## プレフィックスなしのグループ名 {#inventorySourceNetbox-rawGroupNames}

グループ名を値だけにします。`role_router` ではなく `router`。異なる特徴のグループが同じ名前になると、1 つのグループになります。既定ではオフです。

## 独自の変数 {#inventorySourceNetbox-variableAdd}

レコードのフィールドの値を持つ変数を追加します。名前(例: `bgp_asn`)とパス(例: `custom_fields.asn`)を指定します。値は文字列、数値、リスト、オブジェクトのいずれかです。

## 接続を確認 {#inventorySourceForm-check}

画面の設定で NetBox を読み込み、何も保存しません。同期で取り込まれるホストとグループの数、最初の名前、すでにインベントリにあるホストがどうなるかを表示します。NetBox が拒否した場合は理由を表示します。

## スケジュールで同期 {#inventorySourceForm-syncEnabled}

Sync を押さなくてもソースが同期されます。オフにするとスケジュールが一時停止し、間隔は保持されます。

## 間隔 {#inventorySourceForm-syncInterval}

同期の終了から次の同期までの分数で、1 から 525600 までです。手動で同期すると間隔は最初から数え直されます。失敗した同期は間隔の後に再試行されます。
