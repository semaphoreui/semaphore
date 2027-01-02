---
form: src/components/ExecutionEnvironmentForm.vue
---

# 実行環境

タスクに必要なツールを含むコンテナーイメージに名前を付けたものです。テンプレートは環境を選択するか、プロジェクトの既定値を使います。Claude と Codex のテンプレートは既定値を使いません。タスクがコンテナーで実行されるのは、Docker または Kubernetes のエグゼキューターを使うランナーだけです。

## 名前 {#executionEnvironment-name}

一覧に表示される環境の名前です。プロジェクト内で一意です。必須です。

## 説明 {#executionEnvironment-description}

環境の用途です。一覧で名前の下に表示されます。

## Image {#executionEnvironment-image}

タスクのコンテナーを起動するイメージです。例: `quay.io/ansible/awx-ee:24.6.1`。必須です。

タグもダイジェストもない場合は `latest` となり、タスクの間に変わることがあるため、バージョンを指定してください。変更は新しいタスクにのみ適用され、タスクは作成時のイメージを保持します。

## Pull policy {#executionEnvironment-pullPolicy}

ランナーがイメージを取得するタイミングです。**Always** はタスクごと、**If not present** はランナーにない場合のみ、**Never** は取得しません。**As set on the runner** はランナーの設定に従います。Docker では、その設定の `always` または `never` がこの項目より優先されます。

共有ランナーにすでにある非公開イメージのコピーは、ここでの選択にかかわらず他のプロジェクトも使えます。Docker でこれを防ぐには、ランナーの設定でポリシーを `always` にしてください。

## Registry credential {#executionEnvironment-registryKeyId}

ランナーがレジストリへのログインに使う、このプロジェクトのログインとパスワードのキーです。公開イメージの場合は空のままにします。

イメージのレジストリが変わると、パスワードが別のホストに送られないようにキーは消去されます。
