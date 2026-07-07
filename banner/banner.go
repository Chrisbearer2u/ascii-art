package banner

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) ([]string, error) {

	//Reading file
	data, err := os.ReadFile(filename)
	if err != nil {

		//Checking for particular banner
		if os.IsNotExist(err) {
			return nil, errors.New("Missing banner file")
		}
		return nil, err
	}

	//Checking if the banner file is empty
	trim := strings.TrimSpace(string(data))
	if len(trim) == 0 {
		return nil, errors.New("Empty banner file")
	}

	// Clean carriage returns for cross-compatibility, then split into lines
	othersystems := strings.ReplaceAll(string(data), "\r", "")
	lines := strings.Split(othersystems, "\n")
	return lines, nil
}
