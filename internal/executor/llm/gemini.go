package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"text/template"
	"time"

	"crawler/pkg/errors"
	"crawler/pkg/models"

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

func (gp *GeminiProcessor) deserializeSchema(
	schema json.RawMessage,
) (*genai.Schema, error) {
	if schema == nil {
		return nil, nil
	}
	marshalled, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var parsedSchema genai.Schema
	if err = json.Unmarshal(marshalled, &parsedSchema); err != nil {
		return nil, err
	}

	return &parsedSchema, nil
}

func (gp *GeminiProcessor) ExtractUsefulUrls(
	ctx context.Context,
	prompt string,
	model string,
	schema json.RawMessage,
	urls []string,
) ([]string, error) {
	zap.S().Debugw("Started extracting useful URLs")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		zap.S().
			Errorw("Error while parsing prompt into Go template", "err", err)
		return nil, err
	}

	parsedSchema, err := gp.deserializeSchema(schema)
	if err != nil {
		zap.S().
			Errorw("Error while deserializing schema to genai.Schema", "err", err)
		return nil, errors.NewBadRequestError(
			"invalid_argument",
			"Error while deserializing schema to genai.Schema, you should probably check input schemas",
			nil,
			err,
		)
	}

	type data struct {
		Urls []string
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Urls: urls[:min(len(urls), 1000)]}); err != nil {
		zap.S().Errorw("Error while executing Go template", "err", err)
		return nil, err
	}

	processed := result.String()

	ctx, cancel := context.WithTimeout(ctx, gp.timeout)
	defer cancel()

	r, err := gp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   parsedSchema,
		},
	)
	if err != nil {
		zap.S().
			Errorw("Error while generating content using Gemini", "err", err)
		return nil, err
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
		return []string{}, errors.NewLLMError(
			"LLM response is not valid JSON",
			map[string]any{"response": string(text)},
		)
	}

	return response, nil
}

func (gp *GeminiProcessor) Process(
	ctx context.Context,
	prompt string,
	model string,
	schema json.RawMessage,
	content string,
) (models.LLMResponse, error) {
	zap.S().Debugw("Started processing page using Gemini processor")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		zap.S().
			Errorw("Error while parsing prompt into Go template", "err", err)
		return models.LLMResponse{}, err
	}

	parsedSchema, err := gp.deserializeSchema(schema)
	if err != nil {
		zap.S().
			Errorw("Error while deserializing schema to genai.Schema", "err", err)

		return nil, errors.NewBadRequestError(
			"invalid_argument",
			"Error while deserializing schema to genai.Schema, you should probably check input schemas",
			nil,
			err,
		)
	}

	type data struct {
		Content string `json:"content"`
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Content: string(content)}); err != nil {
		zap.S().Errorw("Error while executing template", "err", err)
		return models.LLMResponse{}, err
	}
	processed := result.String()

	ctx, cancel := context.WithTimeout(ctx, gp.timeout)
	defer cancel()

	r, err := gp.client.Models.GenerateContent(
		ctx,
		model,
		genai.Text(processed),
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema:   parsedSchema,
		},
	)
	if err != nil {
		zap.S().
			Errorw("Error while generating content using Gemini", "err", err)
		return models.LLMResponse{}, err
	}

	var text []byte
	for _, parts := range r.Candidates[0].Content.Parts {
		text = append(text, parts.Text...)
	}
	if json.Valid(text) {
		return models.LLMResponse(text), nil
	} else {
		return text, errors.NewLLMError("LLM response is not valid JSON", map[string]any{"response": string(text)})
	}
}
