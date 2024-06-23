<<<<<<< HEAD
package jsf
=======
package ascii
>>>>>>> justify-test

import (
	"fmt"
	"os"
)

func NotBanner(fileName string) bool {
	return fileName != "shadow" && fileName != "standard" && fileName != "thinkertoy"
}

func GetBannerPath(bannerType string) string {
	if NotBanner(bannerType) {
		fmt.Println("Error: banner type not correct!\nUse: shadow, standard, or thinkertoy.")
		os.Exit(1)
	}

	return "./banners/" + bannerType + ".txt"
}
