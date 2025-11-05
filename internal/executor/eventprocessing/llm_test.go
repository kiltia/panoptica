package eventprocessing

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"crawler/internal/executor/llm"
	"crawler/pkg/config"
	"crawler/pkg/executor"
	"crawler/pkg/log"
	"crawler/pkg/scraper"
	"crawler/pkg/urls"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/genai"
)

var UrlSelectionPrompt = `
Your goal is to extract all information about employees and leadership of the company with contact information.\nPlease do not include people that are not working in the company, but anyway mentioned in the website. In other words exclude testimonials and feedback contact data from your output. Consider full_name and title fields as non-null mandatory and phone and email as nullable optional fields. Consider that the website maybe in swedish language and your response should contain full names and titles exactly as they in website using the original language of the website.\n\nBEGIN OUTPUT EXAMPLE\n{\n \"corporate_emails\": [\"info@company.com\", \"feedback@company.com\"],\n \"contacts\": [\n {\n \"full_name\": \"John Doe\",\n \"title\": \"Director of Engineering\",\n \"phone\": \"+380111234567\",\n \"email\": \"johndoe@company.com\"\n },\n {\n \"full_name\": \"Jane Doe\",\n \"title\": \"Senior Vice President\",\n \"phone\": \"+380117654321\",\n \"email\": \"janedoe@company.com\"\n }\n ]\n}\nEND OUTPUT EXAMPLE\n\nBEGIN NOTES\n+ conider corporate emails in header and footer\n+ add only people that somehow relevant to the company\n+ exclude testimonials, feedback, review, investor people\n+ respond stricly with valid JSON\nEND NOTES BEGIN CONTENT\n {{.Content}}\n END CONTENT
`

var ResultProcessingPrompt = `
Deduplicate and merge all results (emails to emails, phones to phones) into single dictionary. BEGIN CONTENT\n {{.Content}}\n END CONTENT
`

var PageProcessingPrompt = `
The goal is to find as many URLs as possible, which have high probability of containing information about the leadership and employees of the company and web contacts of the company itself and people from the company. Typical URLs examples are: our team, meet us, about us, leadership, board of directors, contacts, etc. Sort this URLs by priority from the most important to less. Also select diverse URLs and try to ignore URLs that a different only by language code. \n Here's list of urls you will be working on: \n{{.Urls}}
`

type MockLLMProvider struct {
	mock.Mock
}

func (m *MockLLMProvider) ExtractUsefulUrls(
	ctx context.Context,
	prompt string,
	model string,
	generateConfig json.RawMessage,
	presentUrls []urls.ScrapedURL,
) ([]urls.ScrapedURL, string, error) {
	args := m.Called(ctx, prompt, model, generateConfig, presentUrls)
	return args.Get(0).([]urls.ScrapedURL), args.String(1), args.Error(2)
}

func (m *MockLLMProvider) Process(
	ctx context.Context,
	prompt string,
	model string,
	generateConfig json.RawMessage,
	content string,
) (json.RawMessage, string, error) {
	args := m.Called(ctx, prompt, model, generateConfig, content)
	return args.Get(0).(json.RawMessage), args.String(1), args.Error(2)
}

func prepareMock() *MockLLMProvider {
	llmProvider := &MockLLMProvider{}
	llmProvider.On(
		"ExtractUsefulUrls",
		mock.Anything,
		"Select useful URLs",
		"model",
		mock.Anything,
		mock.Anything,
	).Return([]urls.ScrapedURL{
		{Resolved: "https://example.com"},
		{Resolved: "https://example.com/about"},
		{Resolved: "https://example.com/legal"},
		{Resolved: "https://example.com/contact"},
	}, "response", nil)

	llmProvider.On(
		"Process",
		mock.Anything,
		"Make page summary",
		"model",
		mock.Anything,
		mock.Anything,
	).Return(json.RawMessage(`{"content": "generated content"}`), "response", nil)

	llmProvider.On(
		"Process",
		mock.Anything,
		"Make pages summary",
		"model",
		mock.Anything,
		mock.Anything,
	).Return(json.RawMessage(`{"content": "generated contents"}`), "response", nil)

	return llmProvider
}

func prepareResponses(t *testing.T) []scraper.ScrapeResponse {
	type content struct {
		Responses []scraper.ScrapeResponse `json:"responses"`
	}

	// read testdata/responses.json file

	b, err := os.ReadFile("testdata/responses.json")
	require.NoError(t, err)

	var c content
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}

	return c.Responses
}

func prepareOptions(t *testing.T) executor.LLMExecutionOptions {
	type content struct {
		Options executor.LLMExecutionOptions `json:"options"`
	}
	var c content
	b, err := os.ReadFile("testdata/config.json")
	require.NoError(t, err)
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	return c.Options
}

// func llmProcessingStep(
// 	ctx context.Context,
// 	llmProvider LLMProvider,
// 	request *executor.LLMExecutorRequest,
// 	responses []scraper.ScrapeResponse,
// ) (*executor.ExecutionResult, error) {

func TestLLMProcessing(t *testing.T) {
	log.Init(&config.LogConfig{Level: zap.NewAtomicLevelAt(zap.DebugLevel)})
	ctx := context.Background()
	var mockLLM LLMProvider = prepareMock()
	request := &executor.LLMExecutorRequest{
		RecursiveRequest: executor.RecursiveRequest{
			MaxUsefulUrls: 20,
			Depth:         2,
			StableURLs:    true,
		},
		LLMExecutionOptions: executor.LLMExecutionOptions{
			URLSelection: executor.TaskOptions{
				Prompt: "Select useful URLs",
				Config: json.RawMessage{},
			},
			PageProcessing: executor.TaskOptions{
				Prompt: "Make page summary",
				Config: json.RawMessage{},
			},
			ResultProcessing: executor.TaskOptions{
				Prompt: "Make pages summary",
				Config: json.RawMessage{},
			},
			Model: "model",
		},
	}
	responses := prepareResponses(t)

	result, err := llmProcessingStep(ctx, mockLLM, request, responses)
	require.NoError(t, err)
	require.NotNil(t, result)

	zap.S().Infow("Result", "result", result)
}

// NOTE(nrydanov): Uncomment this to run with real LLM provider
func TestRealLLMProcessing(t *testing.T) {
	log.Init(&config.LogConfig{Level: zap.NewAtomicLevelAt(zap.DebugLevel)})
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: os.Getenv("GEMINI_API_KEY"),
	})
	require.NoError(t, err)

	llmProvider := llm.NewGeminiProcessor(client, time.Second*10)

	request := &executor.LLMExecutorRequest{
		RecursiveRequest: executor.RecursiveRequest{
			MaxUsefulUrls: 20,
			Depth:         2,
			StableURLs:    true,
		},
		LLMExecutionOptions: prepareOptions(t),
	}
	responses := prepareResponses(t)

	result, err := llmProcessingStep(ctx, llmProvider, request, responses)
	require.NoError(t, err)
	require.NotNil(t, result)

	zap.S().Infow("Result", "result", result)
}
