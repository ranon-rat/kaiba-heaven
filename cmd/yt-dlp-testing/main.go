package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/lrstanley/go-ytdlp"
)

func main() {

	ytdlp.MustInstall(context.TODO(), nil)
	fmt.Println("things are installed already")
	dl := ytdlp.New().
		JsRuntimes("deno:/home/ranon-rat/.deno/bin/deno").
		ExtractAudio().
		AudioFormat("m4a").
		AudioQuality("0").
		PrintJSON().
		WriteThumbnail().
		ConvertThumbnails("jpg").
		CompatOptions("filename-sanitization").
		Output("videos/%(extractor)s - %(title)s.%(ext)s")
	res, err := dl.Run(context.TODO(), "https://www.youtube.com/watch?v=pNXIfuOJkjY	")
	if err != nil {
		panic(err)
	}

	infos, err := res.GetExtractedInfo()
	if err != nil {
		panic(err)
	}
	fmt.Println(infos, res.String())
	if len(infos) > 0 && infos[0].Title != nil {
		titulo := *infos[0].Title

		fmt.Println(*infos[0].Extractor, strings.ReplaceAll(titulo, "/", "_"))
		// Usar el título...
	}

}
