package generate

import (
	"ascii-art/banner"
	"ascii-art/render"
	"ascii-art/split"
	"ascii-art/validate"
	"fmt"
	"strings"
)

func GenerateASCIIArt(input, bannerFile string) error {
	//Triming literals in the input
	if strings.Trim(input, "\\n") == "" {
		for i := 0; i < strings.Count(input, "\\n"); i++ {
			fmt.Println()
		}
		return nil
	}

	//Loading banner file
	banner, err := banner.LoadBanner(bannerFile)
	if err != nil {
		return err
	}

	//Validating banner file
	if err := validate.ValidateBannerSize(banner); err != nil {
		return err
	}

	//Spliting the input
	words := split.SplitInput(input)

	//Loop through the split input
	for _, word := range words {
		if word == "" {
			fmt.Println()
			continue
		}

		// Loop through the 8 lines of the ASCII template font
		for i := 1; i <= 8; i++ {
			if err := render.RenderLine(word, i, banner); err != nil {
				return err
			}
		}
	}

	return nil
}
