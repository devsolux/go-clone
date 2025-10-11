package html

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// TODO: figure out what was done here at 4am
func arrange(projectDir string) error {
	indexfile := filepath.Join(projectDir, "index.html")

	input, err := os.ReadFile(indexfile)
	if err != nil {
		return err
	}
	lines := strings.Split(string(input), "\n")

	for index, line := range lines {
		r := strings.NewReader(line)
		doc, err := goquery.NewDocumentFromReader(r)
		if err != nil {
			return err
		}

		// Replace JS links in HTML
		doc.Find("script[src]").Each(func(i int, s *goquery.Selection) {
			if data, exists := s.Attr("src"); exists {
				file := filepath.Base(data)
				s.SetAttr("src", "js/"+file)
				if v, _ := s.Attr("src"); v != "" {
					lines[index] = fmt.Sprintf(`<script src="%s"></script>`, v)
				}
			}
		})

		// Replace CSS links in HTML
		doc.Find(`link[rel="stylesheet"]`).Each(func(i int, s *goquery.Selection) {
			if data, exists := s.Attr("href"); exists {
				file := filepath.Base(data)
				s.SetAttr("href", "css/"+file)
				if v, _ := s.Attr("href"); v != "" {
					lines[index] = fmt.Sprintf(`<link rel="stylesheet" type="text/css" href="%s">`, v)
				}
			}
		})

		// Replace IMG links in HTML
		doc.Find("img[src]").Each(func(i int, s *goquery.Selection) {
			if data, exists := s.Attr("src"); exists {
				original := lines[index]
				file := filepath.Base(data)
				s.SetAttr("src", "imgs/"+file)
				if v, _ := s.Attr("src"); v != "" {
					lines[index] = reSrc.ReplaceAllString(original, `src="`+v+`"`)
				}
			}
		})
	}

	output := strings.Join(lines, "\n")
	return os.WriteFile(indexfile, []byte(output), 0o644)
}

var reSrc = regexp.MustCompile(`src\s*=\s*"(.*?)"`)