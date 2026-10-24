# Scoop Web Search (sws)

Scoop アプリ検索 TUI です。[scoop.sh](https://scoop.sh/) の検索 API を使ってアプリ名、バージョン、バケットを検索し、選択したアプリの詳細を表示します。

## 使い方

```powershell
go build -o sws.exe .
.\sws.exe --Sort newest vscode editor
.\sws.exe -u -i "visual studio code"
.\sws.exe -l en vscode
.\sws.exe --Help
.\sws.exe --Version
```

`<search_term>` は空白を含められます。引用符で囲むか、複数の引数に分けて指定できます。検索画面では ↑/↓ または j/k で結果を選び、Enter で詳細を表示します。Tab で検索語を変更し、Esc で終了します。

| オプション | 説明 |
| --- | --- |
| `-h`, `--Help` | ヘルプを表示 |
| `-v`, `--Version` | バージョンを表示 |
| `-s`, `--Sort` | `match`, `name`, `newest` でソート (既定: `match`) |
| `-u`, `--Unofficial` | Official 以外の Bucket も含める (既定: Official のみ) |
| `-i`, `--Indistinct` | 重複 Manifest も含める (既定: Distinct のみ) |
| `-l`, `--Language` | `ja` または `en` で表示言語を指定 (既定: システム言語。未対応言語は英語) |

一覧の上下にある記号と `03/45` のような位置表示でスクロール状態を確認できます。詳細ダイアログは ↑/↓ または PgUp/PgDn でスクロールできます。

検索キーは固定せず、[scoop.sh](https://scoop.sh/) の HTML と JavaScript バンドルから実行時に取得します。サイト側の検索 API やバンドル形式が変わると検索できなくなる場合があります。
