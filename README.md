# QR Code Reader CLI

Go言語で作成されたQRコード読み取りCLIツールです。

## 機能

- 画像ファイルからQRコードを読み取り
- クリップボードの画像からQRコードを読み取り（オプション）
- PNG、JPEG形式をサポート

## インストール

### 基本的なビルド

```bash
go build -o qr-reader .
```

### Makefileを使用したビルド

このプロジェクトにはMakefileが含まれており、より便利なビルドとインストールが可能です：

```bash
# 基本的なビルド
make build

# システムにインストール（/usr/local/bin）
make install

# システムからアンインストール
make uninstall

# 依存関係のインストール
make deps
```

### 利用可能なMakeコマンド

| コマンド | 説明 |
|----------|------|
| `make build` | バイナリをビルドします |
| `make install` | システムパス（/usr/local/bin）にインストールします |
| `make uninstall` | システムからアンインストールします |
| `make deps` | 依存関係をインストールし、整理します |
| `make test` | テストを実行します |
| `make fmt` | コードをフォーマットします |
| `make vet` | go vetを実行します |
| `make clean` | ビルド生成物を削除します |
| `make help` | ヘルプメッセージを表示します |

## 使用方法

### 画像ファイルから読み取り

```bash
./qr-reader -f path/to/qrcode.png
```

### クリップボードの画像から読み取り

```bash
./qr-reader -c
```

## オプション

- `-f <file_path>`: QRコードが含まれた画像ファイルのパス
- `-c`: クリップボードの画像から読み取り
- `-h`: ヘルプを表示

## 使用ライブラリ

- [gozxing](https://github.com/makiuchi-d/gozxing): QRコード読み取り
- [golang.design/x/clipboard](https://golang.design/x/clipboard): クリップボードアクセス

## 例

```bash
# ファイルから読み取り
./qr-reader -f sample.png

# クリップボードから読み取り
./qr-reader -c
```