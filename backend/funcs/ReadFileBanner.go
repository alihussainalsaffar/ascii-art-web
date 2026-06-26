package asciiart

import (
	"fmt"

	"os"
)

func ReadBannerFile(banner string) (string, error) {
	content, err := os.ReadFile(banner)
	if err != nil {
		url := "https://gitea.com/alialsaffar/Downloadable_files/raw/branch/main/ascii-art-files/" + banner
		err = DownloadFile(url, banner)
		if err != nil {
			return "", fmt.Errorf("failed to read or download banner: %v", err)
		}
		content, err = os.ReadFile(banner)
		if err != nil {
			return "", fmt.Errorf("failed to read banner after download: %v", err)
		}
	}
	return string(content), nil
}
