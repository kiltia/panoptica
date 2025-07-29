package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"time"

	"crawler/pkg/errors"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"go.uber.org/zap"
	"google.golang.org/genai"
)

type GeminiProcessor struct {
	client  *genai.Client
	timeout time.Duration
}

func (gp *GeminiProcessor) Available() bool {
	return gp.client != nil
}

func NewGeminiProcessor(
	client *genai.Client,
	timeout time.Duration,
) *GeminiProcessor {
	return &GeminiProcessor{client: client, timeout: timeout}
}

func (gp *GeminiProcessor) deserializeConfig(
	config json.RawMessage,
) (*genai.GenerateContentConfig, error) {
	if config == nil {
		return nil, nil
	}
	marshalled, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	var parsedSchema genai.GenerateContentConfig
	if err = json.Unmarshal(marshalled, &parsedSchema); err != nil {
		return nil, err
	}
	parsedSchema.ResponseMIMEType = "application/json"

	return &parsedSchema, nil
}

func (gp *GeminiProcessor) ExtractUsefulUrls(
	ctx context.Context,
	prompt string,
	model string,
	generateConfig json.RawMessage,
	candidates []urls.ScrapedURL,
) ([]urls.ScrapedURL, string, error) {
	zap.S().Debugw("Started extracting useful URLs")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		zap.S().
			Errorw("Error while parsing prompt into Go template", "err", err)
		return nil, "", err
	}

	parsedConfig, err := gp.deserializeConfig(generateConfig)
	if err != nil {
		zap.S().
			Errorw("Error while deserializing schema to genai.Schema", "err", err)
		return nil, "", errors.New(
			errors.ErrorTypeBadRequest,
			"Error while deserializing schema to genai.Schema, you should probably check input schemas",
			errors.WithInner(err),
		)
	}

	type data struct {
		Urls string
	}

	short := make(map[string][]string)

	for _, u := range candidates {
		_, ok := short[u.FinalURL()]
		if !ok {
			short[u.FinalURL()] = []string{}
		}
		if u.AnchorText != nil {
			short[u.FinalURL()] = append(short[u.FinalURL()], *u.AnchorText)
		}
	}

	content := ""
	for k, v := range short {
		content += fmt.Sprintf(
			"---\nURL: %s\nAnchor text: %s\n",
			k,
			strings.Join(v, "\n"),
		)
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Urls: content}); err != nil {
		zap.S().Errorw("Error while executing Go template", "err", err)
		return nil, "", err
	}

	processed := result.String()

	zap.S().Debugw("Processed template", "processed", processed)

	ctx, cancel := context.WithTimeout(ctx, gp.timeout)
	defer cancel()

	r, err := gp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		parsedConfig,
	)
	if err != nil {
		zap.S().
			Errorw("Error while generating content using Gemini", "err", err)
		return nil, processed, err
	}

	var text []byte
	for _, parts := range r.Candidates[0].Content.Parts {
		text = append(text, parts.Text...)
	}

	var response []string
	// TODO(nrydanov): Handle this situation better
	if err = json.Unmarshal(text, &response); err != nil {
		zap.S().Warnw(
			"Error while unmarshalling response, no URLs will be returned",
			"error", err,
		)
		return []urls.ScrapedURL{}, processed, errors.New(
			errors.ErrorTypeComponent,
			"LLM response is not valid JSON",
			errors.WithDebugInfo(map[string]any{"response": string(text)}),
			errors.WithErrorCode(errors.ErrorCodeLLMError),
		)
	}

	var resultUrls []urls.ScrapedURL
	for _, cand := range candidates {
		if slices.Contains(response, cand.FinalURL()) {
			resultUrls = append(resultUrls, cand)
		}
	}

	return resultUrls, processed, nil
}

func (gp *GeminiProcessor) Process(
	ctx context.Context,
	prompt string,
	model string,
	generateConfig json.RawMessage,
	content string,
) (models.LLMResponse, string, error) {
	zap.S().Debugw("Started processing page using Gemini processor")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		zap.S().
			Errorw("Error while parsing prompt into Go template", "err", err)
		return models.LLMResponse{}, "", err
	}

	parsedConfig, err := gp.deserializeConfig(generateConfig)
	if err != nil {
		zap.S().
			Errorw("Error while deserializing schema to genai.Schema", "err", err)
		return nil, "", errors.New(
			errors.ErrorTypeBadRequest,
			"Error while deserializing schema to genai.Schema, you should probably check input schemas",
			errors.WithInner(err),
		)
	}

	type data struct {
		Content string `json:"content"`
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Content: string(content)}); err != nil {
		zap.S().Errorw("Error while executing template", "err", err)
		return models.LLMResponse{}, "", err
	}
	processed := result.String()

	ctx, cancel := context.WithTimeout(ctx, gp.timeout)
	defer cancel()

	r, err := gp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		parsedConfig,
	)
	if err != nil {
		zap.S().
			Errorw("Error while generating content using Gemini", "err", err)
		return models.LLMResponse{}, processed, err
	}

	var text []byte
	for _, parts := range r.Candidates[0].Content.Parts {
		text = append(text, parts.Text...)
	}
	if json.Valid(text) {
		return models.LLMResponse(text), processed, nil
	} else {
		return text, processed, errors.New(
			errors.ErrorTypeComponent,
			"LLM response is not valid JSON",
			errors.WithErrorCode(errors.ErrorCodeLLMError),
			errors.WithDebugInfo(
				map[string]any{"response": string(text)},
			),
		)
	}
}
