package main

import (
	"fmt"
	"shazam/download"
)

/*
	- Downdload (error)
1. downloadWAV(url String) ([] string,error)
	+ getSongMetadata( url String) ([] track) ( SPOTIFY)
	+ FindYoutubeUrl (tracks []track) ([]track) (YOUTUBE)
	CONVERT track ---> videoURL []String
	+ DownloadYoutubeAudio ( videoURL []string) ( [] string)

2. ModifySpectrogram ([][]64) (error)
3. ExtractPeakSpectrogram (
4. StorePeakIntoDatabase
*/
//import ()
//
//func download () {
//	downloadWAV(url String) (urlPath [] string)
//}
func download1(url string) {
	err := download.DownloadWAV(url)
	fmt.Println(err)
}
