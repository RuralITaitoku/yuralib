package main

import (
	"flag"
	"log"
	"image"
	"image/png"
	"image/draw"
	"image/color"
	"math"
	"os"
	"time"

	"github.com/go-vgo/robotgo"
	"github.com/kbinani/screenshot"
)

type MatchResult struct {
	Found bool
	X     int
	Y     int
	Score float64 // 0.0 に近いほど一致度が高い（平均ピクセル差 0.0〜1.0）
}

func main() {
	log.Println("start")
	displayIdx := flag.Int("d", 0, "target display index (0-based)")
	flag.Usage = func() {
		log.Printf("Usage: %s [-d display number] target_image_path\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}
	targetPath := flag.Arg(0)

	numDisplays := screenshot.NumActiveDisplays()
	if numDisplays == 0 {
		log.Println("Error: no active displays found")
		os.Exit(1)
	}
	if *displayIdx < 0 || *displayIdx >= numDisplays {
		log.Printf("Error: display -d %d is out of range (active displays: 0..%d)\n", *displayIdx, numDisplays-1)
		os.Exit(1)
	}

	targetImg, err := loadImage(targetPath)
	if err != nil {
		log.Printf("Error loading target image: %v\n", err)
		os.Exit(1)
	}

	bounds := screenshot.GetDisplayBounds(*displayIdx)
	screenImg, err := screenshot.CaptureRect(bounds)
	if err != nil {
		log.Printf("Error capturing display %d: %v\n", *displayIdx, err)
		os.Exit(1)
	}

	// 許容誤差（0.02 = 約2%以内の色差を許容。完全一致のみにしたい場合は 0.0 にする）
	const maxAllowedDiff = 0.02

	result := findSubImage(screenImg, targetImg, maxAllowedDiff)
	if result.Found {
		// ディスプレイ全体の座標系に変換して表示
		absX := bounds.Min.X + result.X
		absY := bounds.Min.Y + result.Y
		log.Printf("Found target image on display %d at (%d, %d) [diff: %.4f]\n", *displayIdx, absX, absY, result.Score)
	} else {
		log.Printf("Target image not found on display %d\n", *displayIdx)
	}
	x, y := 100, 100
	// 操作対象ウィンドウへ切り替える余裕を作る場合
	time.Sleep(2 * time.Second)

	// (x, y) へマウスカーソルを移動
	if err := robotgo.Move(x, y); err != nil {
		fmt.Println("移動エラー:", err)
		return
	}

	// 移動後に少し待機してからクリックすると安定しやすい
	time.Sleep(100 * time.Millisecond)

	// 左クリック（第1引数: "left", 第2引数: ダブルクリックなら true）
	robotgo.Click("left", false)
}}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

// findSubImage は screen 内に target と一致する領域があるか探索する
func findSubImage(screen image.Image, target image.Image, threshold float64) MatchResult {
	sBounds := screen.Bounds()
	tBounds := target.Bounds()

	sW, sH := sBounds.Dx(), sBounds.Dy()
	tW, tH := tBounds.Dx(), tBounds.Dy()

	if tW <= 0 || tH <= 0 || tW > sW || tH > sH {
		return MatchResult{Found: false}
	}

	best := MatchResult{
		Found: false,
		Score: math.MaxFloat64,
	}

	// 探索範囲（左上が (x, y) のとき、右下は (x+tW, y+tH)）
	for y := 0; y <= sH-tH; y++ {
		for x := 0; x <= sW-tW; x++ {
			diff := calcRegionDiff(screen, sBounds.Min.X+x, sBounds.Min.Y+y, target, tBounds.Min.X, tBounds.Min.Y, tW, tH, best.Score)
			if diff < best.Score {
				best.Score = diff
				best.X = x
				best.Y = y
			}
			// 完全一致が見つかったら即終了
			if best.Score == 0 {
				best.Found = true
				return best
			}
		}
	}

	if best.Score <= threshold {
		best.Found = true
	}
	err := savePNG("screen.png", screen)
	if err != nil {
		log.Println("save error")
	}
	return best
}

// calcRegionDiff は指定位置の RGB 平均絶対差（0.0〜1.0）を計算する
// 途中で bestScore を超えた場合は早期打ち切りして高速化する
func calcRegionDiff(
	screen image.Image, sx, sy int,
	target image.Image, tx, ty int,
	w, h int,
	cutoff float64,
) float64 {
	var totalDiff float64
	totalSamples := float64(w * h * 3)
	limitSum := cutoff * totalSamples

	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			sr, sg, sb, _ := screen.At(sx+dx, sy+dy).RGBA()
			tr, tg, tb, _ := target.At(tx+dx, ty+dy).RGBA()

			diff := float64(0.0)
			diff += math.Abs(float64(sr)-float64(tr)) / 65535.0
			diff += math.Abs(float64(sg)-float64(tg)) / 65535.0
			diff += math.Abs(float64(sb)-float64(tb)) / 65535.0
			totalDiff += diff
			if diff > 0.1 {
				return math.MaxFloat64
			}
			if totalDiff > limitSum {
				return math.MaxFloat64
			}
		}
	}

	return totalDiff / totalSamples
}

// デバッグ用にスクリーンショットを保存したい場合に使えるヘルパー
func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

/**
 * @brief src 画像上に、指定された矩形 (r) を指定された色 (c) の枠線で描画する関数
 *
 * 矩形の上下左右の各辺を2ピクセル幅（内側方向へ1ピクセル拡張）で描画します。
 *
 * @param src 描画対象の画像（ミュータブルな画像インターフェース）
 * @param r   描画する矩形領域の座標
 * @param c   枠線に適用する色
 */
func drawRect(src draw.Image, r image.Rectangle, c color.Color) {
	// 上辺
	for x := r.Min.X; x < r.Max.X; x++ {
		src.Set(x, r.Min.Y, c)
		src.Set(x, r.Min.Y+1, c) // 線を太く
	}
	// 下辺
	for x := r.Min.X; x < r.Max.X; x++ {
		src.Set(x, r.Max.Y-1, c)
		src.Set(x, r.Max.Y-2, c)
	}
	// 左辺
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src.Set(r.Min.X, y, c)
		src.Set(r.Min.X+1, y, c)
	}
	// 右辺
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src.Set(r.Max.X-1, y, c)
		src.Set(r.Max.X-2, y, c)
	}
}

