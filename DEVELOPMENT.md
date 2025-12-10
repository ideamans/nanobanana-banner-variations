# 開発・実験ガイド

このドキュメントでは、実験の再現方法、内部実装、環境構築について説明します。

## クイックスタート

### 必要な環境

- **Go 1.24以上**: [公式サイト](https://go.dev/dl/)からインストール
- **ImageMagick**: convert.shで使用（`brew install imagemagick` など）
- **jq**: banner.shでJSON解析に使用（`brew install jq` など）
- **Google AI API Key**: Nano Banana Pro (Gemini 3) を利用するため

### APIキーの設定

```bash
export GOOGLE_API_KEY="your-api-key-here"
```

または `.env` ファイルに記載してシェルで読み込んでください。

### 実験の実行

```bash
./banner.sh
```

これで `generated/` ディレクトリに6種類のバナーが生成されます。

## ファイル構成

```
.
├── banner.sh              # メインの実行スクリプト
├── convert.sh             # PNG→JPEG変換スクリプト
├── main.go                # Go実装（バナー生成ロジック）
├── go.mod / go.sum        # Go依存関係
├── spec.yml               # バナー仕様（YAML）
├── banner-background.jpg  # 背景画像（入力）
├── creative-example.jpg   # 作例画像（入力）
├── original/              # 元画像（PNG）の保管場所
│   ├── banner-background.png
│   └── creative-example.png
└── generated/             # 生成されたバナー（出力）
```

## 実験の再現・カスタマイズ

### 別の素材で試す

他の画像やコンテンツでバナー生成を試したい場合、以下の3ファイルを差し替えて `banner.sh` を実行します：

1. **banner-background.jpg** - 背景画像
2. **creative-example.jpg** - 完成イメージの作例
3. **spec.yml** - バナーの仕様（テキスト、価格、デザインガイドライン等）

### 素材の準備方法

#### 方法1: JPEGを直接用意

背景画像と作例をJPEG形式で直接用意し、ルートディレクトリに配置します。

#### 方法2: Gemini等で生成したPNGを変換

Gemini 3などで生成した画像はPNG形式でダウンロードされます。PNGはファイルサイズが大きく、APIへの送信時にトークンを多く消費するため、高品質なJPEGに変換することを推奨します。

```bash
# 1. original/ ディレクトリにPNGを配置
cp your-background.png original/banner-background.png
cp your-example.png original/creative-example.png

# 2. 変換スクリプトを実行
./convert.sh
```

これで品質90、クロマサブサンプリング4:4:4のJPEGがルートに生成されます。

### spec.yml の書き方

YAMLファイルには厳密なスキーマはありません。自然言語でバナーの内容を記述すれば、AIが解釈してくれます。

```yaml
campaign_info:
  brand_name: "ブランド名"
  product_name: "製品名"
  target_audience: "ターゲット層の説明"

content_assets:
  identity:
    brand_logo_text:
      text: "ロゴテキスト"
      priority: "high"

  copywriting:
    main_catch:
      text: "メインのキャッチコピー"
      priority: "high"
    sub_catch:
      text: "サブコピー"
      priority: "mid"

  pricing:
    price_display:
      text: "¥10,000（税込）"
      priority: "high"

  features:
    - item:
        text: "特徴1"
        priority: "mid"
    - item:
        text: "特徴2"
        priority: "low"

  design_guidelines:
    font_family: "使いたいフォント"
    text_color: "#FFFFFF"
    layout_note: "レイアウトに関する指示"
```

#### priority について

`priority` は以下の3段階で指定します：

- **high**: 小さいバナーでも必ず表示したい要素
- **mid**: 中程度のバナーサイズなら表示したい要素
- **low**: 大きいバナーでのみ表示すればよい要素

これにより、バナーサイズに応じて表示内容を選択する意図をAIに伝えられます。ただし、AIが必ずしもこの指示に従うとは限りません。

#### 自由に書いてOK

上記以外のフィールドも自由に追加できます。例えば：

```yaml
atmosphere: "高級感のある雰囲気で"
avoid: "派手な色は避けてください"
reference: "Apple風のミニマルなデザイン"
```

### 生成サイズの変更

`banner.sh` 内の `SIZES` 配列を編集します：

```bash
SIZES=(
    "160x600"
    "300x250"
    "728x90"
    "320x50"
    "300x600"
    "1200x628"
)
```

任意のサイズを追加・削除できます。

## 内部実装

### main.go の処理フロー

```
1. コマンドライン引数をパース
   ./banner-gen banner <size> <output>

2. 入力ファイルを読み込み
   - spec.yml（YAML仕様）
   - banner-background.jpg（背景画像）
   - creative-example.jpg（作例）

3. Gemini APIにリクエスト
   - システムプロンプト: 解像度順守を強調
   - ユーザープロンプト: YAML仕様 + 背景画像 + 作例 + サイズ指示

4. 生成画像を受信

5. 後処理（resizeAndCrop関数）
   - Lanczos3アルゴリズムでリサイズ
   - センタークロップで正確なサイズに調整

6. JPEG（品質90）で保存

7. 統計情報をJSON出力
```

### 使用ライブラリ

| ライブラリ | 用途 |
|-----------|------|
| `google.golang.org/genai` | Gemini API クライアント |
| `github.com/nfnt/resize` | 画像リサイズ（Lanczos3） |
| `image/jpeg`, `image/png` | 標準画像処理 |

### 後処理（resizeAndCrop）の動作

AIが生成する画像は、指定したアスペクト比と異なる場合があります。このため、後処理で正確なサイズに調整しています：

1. **リサイズ**: ターゲット領域をカバーする最小サイズに縮小/拡大
2. **センタークロップ**: 中央を基準に余分な部分を切り取り

この処理により、AIがアスペクト比を守れなかった場合でも、最終出力は正確なサイズになります。ただし、横長バナーでは上下が大きく切り取られ、内容が失われる問題が発生します。

### 統計情報（JSON出力）

```json
{
  "requested_size": "300x250",
  "requested_width": 300,
  "requested_height": 250,
  "requested_aspect_ratio": 1.2,
  "original_width": 1136,
  "original_height": 944,
  "original_size": "1136x944",
  "original_aspect_ratio": 1.203,
  "aspect_ratio_diff": 0.003,
  "final_width": 300,
  "final_height": 250,
  "final_size": "300x250",
  "file_size_bytes": 21504,
  "mime_type": "image/png",
  "prompt_tokens": 1107,
  "candidate_tokens": 1350,
  "total_tokens": 2569,
  "duration_ms": 22130,
  "output_file": "generated/banner-300x250.jpg"
}
```

## 開発

### ビルド

```bash
go build -o banner-gen .
```

`banner.sh` は `main.go` が更新されていれば自動でビルドします。

### 依存関係の更新

```bash
go mod tidy
```

### 単一サイズの生成（デバッグ用）

```bash
./banner-gen banner 300x250 test-output.jpg
```

## トラブルシューティング

### "GOOGLE_API_KEY not set" エラー

環境変数 `GOOGLE_API_KEY` を設定してください。

### 横長バナーが正しく生成されない

Nano Banana Proの制約です。極端な横長（アスペクト比 > 2:1程度）は苦手なため、複数回生成して選別するか、別のアプローチを検討してください。

### ビルドエラー

Go 1.24以上が必要です。バージョンを確認してください：

```bash
go version
```

### convert.sh が動作しない

ImageMagickがインストールされているか確認してください：

```bash
convert --version
```

## 発展的な実験アイデア

- **プロンプトの改善**: システムプロンプトやユーザープロンプトを調整して、アスペクト比の順守率を向上させる
- **複数回生成**: 同じサイズを複数回生成し、最も良い結果を選別
- **別モデルの試用**: 他の画像生成モデルとの比較
- **背景画像のバリエーション**: 異なる背景画像での結果比較
- **YAMLの詳細化**: より詳細な指示を与えた場合の効果検証
