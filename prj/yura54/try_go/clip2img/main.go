package main

import (
	"bytes"
	"context"
	"errors"
    "log"
	"fmt"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.design/x/clipboard"
)

/**
 * @brief go言語でクリップボードの画像を引数のファイル名で保存するコマンド
 */
func main() {
	if len(os.Args) < 2 {
		// fmt.Fprintln(os.Stderr, "使い方: clipimg <出力ファイル名>")
        log.Fatal("使い方: clipimg <出力ファイル名>")
	}
	outPath := os.Args[1]

	if err := clipboard.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "クリップボードの初期化に失敗しました: %v\n", err)
		os.Exit(1)
	}

	imgBytes, _ := clipboard.Read(context.Background(), clipboard.FmtImage)
	if len(imgBytes) == 0 {
		fmt.Fprintln(os.Stderr, "クリップボードに画像がありません。")
		os.Exit(1)
	}

	if err := saveImage(outPath, imgBytes); err != nil {
		fmt.Fprintf(os.Stderr, "ファイルの保存に失敗しました: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("保存しました: %s\n", outPath)
}

/**
 * @brief クリップボードから取得した PNG バイト列を指定パスへ画像ファイルとして保存する。
 *
 * 出力ファイルの拡張子に応じて形式を切り替え、必要に応じて親ディレクトリを作成する。
 * 拡張子が省略された場合は PNG として書き込む。
 *
 * @param[in] outPath  保存先のファイルパス（.png, .jpg, .jpeg または拡張子なし）。
 * @param[in] pngBytes PNG 形式の画像バイト列。
 *
 * @return 保存に失敗した場合はエラーを返し、成功した場合は nil を返す。
 */
func saveImage(outPath string, pngBytes []byte) error {
	ext := strings.ToLower(filepath.Ext(outPath))

	var dataToWrite []byte
	switch ext {
	case ".jpg", ".jpeg":
		img, err := png.Decode(bytes.NewReader(pngBytes))
		if err != nil {
			return fmt.Errorf("PNGデコード失敗: %w", err)
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
			return fmt.Errorf("JPEGエンコード失敗: %w", err)
		}
		dataToWrite = buf.Bytes()
	case ".png", "":
		dataToWrite = pngBytes
	default:
		return errors.New("未対応の拡張子です（.png, .jpg, .jpeg を指定してください）")
	}

	if dir := filepath.Dir(outPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("ディレクトリ作成失敗: %w", err)
		}
	}

	return os.WriteFile(outPath, dataToWrite, 0o644)
}
