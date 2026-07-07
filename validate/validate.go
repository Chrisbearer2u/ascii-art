package validate

import "errors"

func ValidateBannerSize(banner []string) error {
	//checking for when a banner file is not complete 
	if len(banner) < 855 {
		return errors.New("incomplete banner file")
	}
	return nil
}

func IsValidIndex(index, bannerLength int) bool {
	return index >= 0 && index < bannerLength
}
