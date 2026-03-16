package download

/*
1. downloadWAV(url String) ([] string,error)
+ getSongMetadata( url String) ([] track) ( SPOTIFY)
+ FindYoutubeUrl (tracks []track) ([]track) (YOUTUBE)
CONVERT track ---> videoURL []String
+ DownloadYoutubeAudio ( videoURL []string) ( [] string)
*/

func DownloadWAV(url string) error {
	tracks, err := getTracksMetadata(url)
	if err != nil {
		return err
	}
	tracks = FindYoutubeUrl(tracks)
	if err != nil {
		return err
	}
	// Download YoutubeAudio(Tracks) ( filePath)
	// Download FFmpeg
	return nil
}
