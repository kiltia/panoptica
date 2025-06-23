package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"text/template"

	"crawler/pkg/dto"
	"crawler/pkg/util/functools"

	"go.uber.org/zap"
	"google.golang.org/genai"
)

type GeminiProcessor struct {
	client *genai.Client
}

func (gp *GeminiProcessor) Available() bool {
	return gp.client != nil
}

func NewGeminiProcessor(client *genai.Client) *GeminiProcessor {
	return &GeminiProcessor{client: client}
}

func (lp *GeminiProcessor) ExtractUsefulUrls(
	ctx context.Context,
	prompt string,
	model string,
	urls []dto.ScrapedUrl,
) ([]string, error) {
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		return nil, err
	}

	extracted := functools.Map(
		urls,
		func(u dto.ScrapedUrl) string {
			return u.FinalUrl
		},
	)

	type data struct {
		Urls []string
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Urls: extracted}); err != nil {
		return nil, err
	}

	processed := result.String()

	r, err := lp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema: &genai.Schema{
				Type: genai.TypeArray,
				Items: &genai.Schema{
					Type: genai.TypeString,
				},
			},
		},
	)
	if err != nil {
		return nil, err
	}

	text := r.Candidates[0].Content.Parts[0].Text

	var response []string
	if err = json.Unmarshal([]byte(text), &response); err != nil {
		zap.S().Errorw(
			"Error while unmarshalling response",
			"error", err,
		)
		return nil, err
	}

	return response, nil
}

func (lp *GeminiProcessor) MapPage(
	ctx context.Context,
	prompt string,
	model string,
	content string,
	cfg *genai.GenerateContentConfig,
) (dto.LLMResponse, error) {
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		return nil, err
	}

	type data struct {
		Content string
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Content: content}); err != nil {
		return nil, err
	}

	processed := result.String()

	r, err := lp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		cfg,
	)
	if err != nil {
		return nil, err
	}

	text := r.Candidates[0].Content.Parts[0].Text

	var response map[string]any
	if err = json.Unmarshal([]byte(text), &response); err != nil {
		zap.S().Errorw(
			"Error while unmarshalling response",
			"error", err,
		)
		return nil, err
	}

	return response, nil
}

func (lp *GeminiProcessor) ReduceTaskResults(
	ctx context.Context,
	prompt string,
	model string,
	cfg *genai.GenerateContentConfig,
	results []map[string]any,
) (dto.LLMResponse, error) {
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		return nil, err
	}

	type data struct {
		Results []map[string]any
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Results: results}); err != nil {
		return nil, err
	}
	processed := result.String()

	r, err := lp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		cfg,
	)
	if err != nil {
		return nil, err
	}

	text := r.Candidates[0].Content.Parts[0].Text

	var response map[string]any
	if err = json.Unmarshal([]byte(text), &response); err != nil {
		zap.S().Errorw(
			"Error while unmarshalling response",
			"error", err,
		)
		return nil, err
	}

	return response, nil
}
