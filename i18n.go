package main

var stringsByLanguage = map[string]map[string]string{
	"ja": {
		"title": "Scoop Web Search", "placeholder": "検索語を入力して Enter", "loading": "scoop.sh に問い合わせ中…",
		"noResults": "該当するアプリはありません。検索語を変えてお試しください。", "prompt": "検索語を入力して Enter。Tab で検索欄と一覧を切り替えます。",
		"name": "アプリ名", "version": "バージョン", "source": "ソース (バケット)", "detailTitle": "アプリ詳細",
		"description": "説明", "notes": "補足", "homepage": "ホームページ", "license": "ライセンス", "updated": "更新日時",
		"scrollUp": "▲", "scrollUpEnd": "△", "scrollDown": "▼", "scrollDownEnd": "▽",
		"listHelp":        "↑/↓ 選択  Enter 詳細  Tab 検索/一覧  Esc 終了",
		"scrollLegend":    "▲/▼: さらに上下に項目あり  △/▽: 一覧の先頭/末尾",
		"detailHelp":      "↑/↓・PgUp/PgDn でスクロール  Esc/Enter で閉じる",
		"errorPrefix":     "エラー: ",
		"help":            "Scoop Web Search — scoop.sh のアプリを検索します\n\n使い方:\n  sws [options] <search_term>\n\noptions:\n  -h, --Help                 このヘルプを表示\n  -v, --Version              バージョンを表示\n  -s, --Sort <sort>          ソート: match, name, newest (既定: match)\n  -u, --Unofficial           Official 以外の Bucket も含める\n  -i, --Indistinct           重複 Manifest も含める\n  -l, --Language <ja|en>     表示言語を選択 (既定: システム言語)\n\nsearch_term は空白を含められます。例: sws -s newest vscode editor\n↑/↓ または j/k で一覧を選択し、Enter で詳細を表示します。\n",
		"usage":           "使い方: sws [options] <search_term>\nヘルプ: sws -h\n",
		"sortMissing":     "%s には match、name、newest のいずれかが必要です",
		"languageMissing": "%s には ja または en が必要です",
		"invalidLanguage": "表示言語 %q は無効です。ja または en を指定してください",
		"unknownOption":   "不明なオプションです: %s",
		"invalidSort":     "ソート値 %q は無効です。match、name、newest から選んでください",
		"errScoopConnect": "scoop.sh に接続できません: %w", "errSiteStatus": "scoop.sh が HTTP %d を返しました",
		"errBundleMissing": "scoop.sh の JavaScript バンドルを特定できませんでした (サイト構成が変わった可能性があります)",
		"errBundleURL":     "JavaScript バンドル URL が不正です: %w", "errConfigConnect": "検索設定を取得できません: %w",
		"errConfigStatus": "検索設定が HTTP %d を返しました", "errKeyMissing": "scoop.sh の公開検索キーを見つけられませんでした (キー名が変更された可能性があります)",
		"errRead": "応答を読み込めません: %w", "errTooLarge": "応答サイズが上限を超えています",
		"errSearchConnect": "検索 API に接続できません: %w", "errSearchStatus": "検索 API が HTTP %d を返しました: %s",
		"errDecode": "検索結果を読み込めません: %w",
	},
	"en": {
		"title": "Scoop Web Search", "placeholder": "Enter a search term and press Enter", "loading": "Searching scoop.sh…",
		"noResults": "No matching apps. Try another search term.", "prompt": "Enter a search term. Press Tab to switch between search and results.",
		"name": "App", "version": "Version", "source": "Source (bucket)", "detailTitle": "App details",
		"description": "Description", "notes": "Notes", "homepage": "Homepage", "license": "License", "updated": "Updated",
		"scrollUp": "▲", "scrollUpEnd": "△", "scrollDown": "▼", "scrollDownEnd": "▽",
		"listHelp":        "↑/↓ select  Enter details  Tab search/list  Esc quit",
		"scrollLegend":    "▲/▼: more items above/below  △/▽: start/end of list",
		"detailHelp":      "↑/↓ / PgUp/PgDn scroll  Esc/Enter close",
		"errorPrefix":     "Error: ",
		"help":            "Scoop Web Search — search apps on scoop.sh\n\nUsage:\n  sws [options] <search_term>\n\nOptions:\n  -h, --Help                 Show this help\n  -v, --Version              Show version\n  -s, --Sort <sort>          Sort: match, name, newest (default: match)\n  -u, --Unofficial           Include non-official buckets\n  -i, --Indistinct           Include duplicate manifests\n  -l, --Language <ja|en>     Set display language (default: system language)\n\nThe search term may contain spaces. Example: sws -s newest vscode editor\nUse ↑/↓ or j/k to select a result, then press Enter for details.\n",
		"usage":           "Usage: sws [options] <search_term>\nHelp: sws -h\n",
		"sortMissing":     "%s requires one of: match, name, newest",
		"languageMissing": "%s requires ja or en",
		"invalidLanguage": "Unsupported display language %q. Choose ja or en",
		"unknownOption":   "Unknown option: %s",
		"invalidSort":     "Invalid sort value %q. Choose match, name, or newest",
		"errScoopConnect": "Could not connect to scoop.sh: %w", "errSiteStatus": "scoop.sh returned HTTP %d",
		"errBundleMissing": "Could not locate the scoop.sh JavaScript bundle (the site structure may have changed)",
		"errBundleURL":     "Invalid JavaScript bundle URL: %w", "errConfigConnect": "Could not fetch search settings: %w",
		"errConfigStatus": "Search settings returned HTTP %d", "errKeyMissing": "Could not find the public search key in scoop.sh (the key name may have changed)",
		"errRead": "Could not read response: %w", "errTooLarge": "Response exceeds the size limit",
		"errSearchConnect": "Could not connect to the search API: %w", "errSearchStatus": "Search API returned HTTP %d: %s",
		"errDecode": "Could not decode search results: %w",
	},
}

func text(language, key string) string {
	if dictionary, ok := stringsByLanguage[language]; ok {
		if value, ok := dictionary[key]; ok {
			return value
		}
	}
	return stringsByLanguage["en"][key]
}

func resolveLanguage(requested string) string {
	if requested == "ja" || requested == "en" {
		return requested
	}
	return systemLanguage()
}
