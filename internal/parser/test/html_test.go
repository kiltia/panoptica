package parser_test

import (
	"fmt"
	"os"
	"testing"

	"crawler/internal/parser/contparser"

	"golang.org/x/net/html"
)

func TestGetLinks(t *testing.T) {
	parser := contparser.NewHtmlParser()
	testCases := []struct {
		name                string
		filename            string
		baseLink            string
		expectedNumLinks    int
		expectedNumWarnings int
	}{
		{
			"Alivetech get links",
			"alivetech.html",
			"https:://dsc.alivetech.org",
			22,
			0,
		},
		{"Apple get links", "apple.html", "https://apple.com", 275, 0},
		{
			"Reachmarketing get links",
			"reachmarketing.html",
			"https://reachmarketing.com/business-email-lists/",
			424,
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dat, err := os.Open(
				fmt.Sprintf("test_cases/%s", testCase.filename),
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
			urls, warnings := parser.GetUrls(doc, testCase.baseLink)
			if len(urls) != testCase.expectedNumLinks {
				t.Errorf(
					"The number of links does not match. Gotten: %d, expected: %d.",
					len(urls),
					testCase.expectedNumLinks,
				)
			}
			if len(warnings) != testCase.expectedNumWarnings {
				t.Errorf(
					"The warnings does not match. Gotten: %d, expected: %d.",
					len(warnings),
					testCase.expectedNumWarnings,
				)
			}
		})
	}
}

func TestGetEmails(t *testing.T) {
	parser := contparser.NewHtmlParser()
	testCases := []struct {
		name           string
		filename       string
		expectedEmails []string
	}{
		{
			"Alivetech get emails",
			"alivetech.html",
			[]string{},
		},
		{"Apple get emails", "apple.html", []string{}},
		{
			"Reachmarketing get emails",
			"reachmarketing.html",
			[]string{
				"info@reachmarketing.com",
				"mailto:info@reachmarketing.com",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dat, err := os.Open(
				fmt.Sprintf("test_cases/%s", testCase.filename),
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

			foundEmails := parser.GetEmails(doc)
			if len(foundEmails) != len(testCase.expectedEmails) {
				t.Errorf(
					"The number of emails does not match. Gotten: %d, expected: %d.",
					len(foundEmails),
					len(testCase.expectedEmails),
				)
			}
			for _, expectedEmail := range testCase.expectedEmails {
				found := false
				for _, foundEmail := range foundEmails {
					if expectedEmail == foundEmail {
						found = true
						break
					}
				}
				if !found {
					t.Errorf(
						"Expected email %s doesn't found in html",
						expectedEmail,
					)
				}
			}
		})
	}
}

func TestGetTitlesText(t *testing.T) {
	parser := contparser.NewHtmlParser()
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
				fmt.Sprintf("test_cases/%s", testCase.filename),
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

			foundTitles := parser.GetTextTitles(doc)
			if len(foundTitles) != len(testCase.expectedTitles) {
				t.Errorf(
					"The number of titles does not match. Gotten: %d, expected: %d.",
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

func TestGetMeta(t *testing.T) {
	parser := contparser.NewHtmlParser()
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
				fmt.Sprintf("test_cases/%s", testCase.filename),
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

			foundMetaInfoArray := parser.GetMeta(
				doc,
				testCase.metaProperty,
				testCase.metaValue,
			)
			if len(foundMetaInfoArray) != len(testCase.expectedMetaInfoArray) {
				t.Errorf(
					"The number of meta info does not match. Gotten: %d, expected: %d.",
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
