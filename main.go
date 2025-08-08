package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	clipboard "golang.design/x/clipboard"
)

func main() {
	var (
		filePath     = flag.String("f", "", "Path to the image file containing QR code")
		useClipboard = flag.Bool("c", false, "Read image from clipboard")
	)
	flag.Parse()

	if !*useClipboard && *filePath == "" {
		fmt.Fprintf(os.Stderr, "Error: Please specify either -f <file_path> or -c flag\n")
		flag.Usage()
		os.Exit(1)
	}

	var img image.Image
	var err error

	if *useClipboard {
		img, err = readImageFromClipboard()
	} else {
		img, err = readImageFromFile(*filePath)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading image: %v\n", err)
		os.Exit(1)
	}

	result, err := decodeQRCode(img)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding QR code: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(result)
}

func readImageFromFile(filePath string) (image.Image, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	return img, nil
}

func readImageFromClipboard() (image.Image, error) {
	err := clipboard.Init()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize clipboard: %w", err)
	}

	data := clipboard.Read(clipboard.FmtImage)
	if len(data) == 0 {
		return nil, fmt.Errorf("no image data found in clipboard")
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode clipboard image: %w", err)
	}

	return img, nil
}

func decodeQRCode(img image.Image) (string, error) {
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", fmt.Errorf("failed to create binary bitmap: %w", err)
	}

	qrReader := qrcode.NewQRCodeReader()
	result, err := qrReader.Decode(bmp, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decode QR code: %w", err)
	}

	return result.GetText(), nil
}
