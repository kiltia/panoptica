package htmlutil

import (
	"fmt"
	"os"
	"testing"

	"golang.org/x/net/html"
)

func TestExtractTitlesText(t *testing.T) {
	testCases := []struct {
		name           string
		filename       string
		expectedTitles []string
	}{
		{
			"Alivetech get text titles",
			"alivetech.html",
			[]string{"Домашняя | СКР"},
		},
		{"Apple get text titles", "apple.html", []string{"Apple"}},
		{
			"Reachmarketing get text titles",
			"reachmarketing.html",
			[]string{
				"Business Email Lists - Rent or Buy Business Email Lists 96% Delivery Rate",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dat, err := os.Open(
				fmt.Sprintf("../../test_cases/%s", testCase.filename),
			)
			if err != nil {
				t.Errorf(
					"Error to parse input file: %s. Error: %v",
					testCase.filename,
					err,
				)
			}

			doc, err := html.Parse(dat)
			if err != nil {
				t.Errorf(
					"Error to parse input file: %s. Error: %v",
					testCase.filename,
					err,
				)
			}

			foundTitles := ExtractTextTitles(doc)
			if len(foundTitles) != len(testCase.expectedTitles) {
				t.Errorf(
					"The number of titles does not match. Got: %d, expected: %d.",
					len(foundTitles),
					len(testCase.expectedTitles),
				)
			}
			for _, expectedTitle := range testCase.expectedTitles {
				found := false
				for _, foundTitle := range foundTitles {
					if expectedTitle == foundTitle {
						found = true
						break
					}
				}
				if !found {
					t.Errorf(
						"Expected title %s doesn't found in html",
						expectedTitle,
					)
				}
			}
		})
	}
}

func TestExtractMetaInfo(t *testing.T) {
	testCases := []struct {
		name                  string
		filename              string
		metaProperty          string
		metaValue             string
		expectedMetaInfoArray []string
	}{
		{
			"Alivetech get meta",
			"alivetech.html",
			"name",
			"keywords",
			[]string{},
		},
		{
			"Apple get text titles",
			"apple.html",
			"property",
			"og:title",
			[]string{"Apple"},
		},
		{
			"Reachmarketing get text titles",
			"reachmarketing.html",
			"name",
			"og:description",
			[]string{},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dat, err := os.Open(
				fmt.Sprintf("../../test_cases/%s", testCase.filename),
			)
			if err != nil {
				t.Errorf(
					"Error to parse input file: %s. Error: %v",
					testCase.filename,
					err,
				)
			}

			doc, err := html.Parse(dat)
			if err != nil {
				t.Errorf(
					"Error to parse input file: %s. Error: %v",
					testCase.filename,
					err,
				)
			}

			foundMetaInfoArray := ExtractMetaInfo(
				doc,
				testCase.metaProperty,
				testCase.metaValue,
			)
			if len(foundMetaInfoArray) != len(testCase.expectedMetaInfoArray) {
				t.Errorf(
					"The number of meta info does not match. Got: %d, expected: %d.",
					len(foundMetaInfoArray),
					len(testCase.expectedMetaInfoArray),
				)
			}
			for _, expectedMetaInfo := range testCase.expectedMetaInfoArray {
				found := false
				for _, foundMetaInfo := range foundMetaInfoArray {
					if expectedMetaInfo == foundMetaInfo {
						found = true
						break
					}
				}
				if !found {
					t.Errorf(
						"Expected meta info %s doesn't found in html",
						expectedMetaInfo,
					)
				}
			}
		})
	}
}
