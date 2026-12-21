---
form: src/components/InventorySourceForm.vue, src/components/InventorySourceGitFields.vue
---

# ソースを編集

ソースは、Git リポジトリ内のファイルから管理対象インベントリのホストとグループを取り込みます。ファイルは Sync を押すたびに読み込まれ、そこに書かれたホストとグループがファイルと同じ状態に保たれます。サーバーには Ansible とリポジトリへのアクセスが必要です。

## 名前 {#inventorySourceForm-name}

ソースの名前です。カードと、ソースが取り込んだホストの横に表示されます。必須の項目です。

## リポジトリ {#inventorySourceForm-repository}

ファイルを読み込むプロジェクトのリポジトリです。必須の項目です。そのブランチが使われます。

## パス {#inventorySourceForm-path}

リポジトリ内のインベントリファイルのパス (例: `inventory/prod.yml`)、またはインベントリファイルを置いたディレクトリのパスです。必須の項目です。

ファイルは静的な YAML または INI として読み込まれ、スクリプトとプラグインの設定ファイルは拒否されます。ディレクトリでは、Ansible が読み飛ばさないファイルはすべて有効なインベントリである必要があり、そうでなければ同期は失敗し、何も変わりません。Ansible はディレクトリ内で `.cfg`、`.md`、`.txt` など一部の拡張子を読み飛ばします。リポジトリの外を指すリンクを含むリポジトリは拒否されます。

## スケジュールで同期 {#inventorySourceForm-syncEnabled}

Sync を押さなくてもソースが同期されます。オフにするとスケジュールが一時停止し、間隔は保持されます。

## 間隔 {#inventorySourceForm-syncInterval}

同期の終了から次の同期までの分数で、1 から 525600 までです。手動で同期すると間隔は最初から数え直されます。失敗した同期は間隔の後に再試行されます。
