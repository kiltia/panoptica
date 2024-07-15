package htmlparser

import (
	"fmt"
	"os"
	"testing"

	"golang.org/x/net/html"
)

func TestExtractUrls(t *testing.T) {
	parser := New()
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
			urls, warnings := parser.extractUrls(
				doc,
				testCase.baseLink,
			)
			if len(urls) != testCase.expectedNumLinks {
				t.Errorf(
					"The number of links does not match. Got: %d, expected: %d.",
					len(urls),
					testCase.expectedNumLinks,
				)
			}
			if len(warnings) != testCase.expectedNumWarnings {
				t.Errorf(
					"The warnings does not match. Got: %d, expected: %d.",
					len(warnings),
					testCase.expectedNumWarnings,
				)
			}
		})
	}
}

func TextExtractEmails(t *testing.T) {
	parser := New()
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

			foundEmails := parser.extractEmails(doc)
			if len(foundEmails) != len(testCase.expectedEmails) {
				t.Errorf(
					"The number of emails does not match. Got: %d, expected: %d.",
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
