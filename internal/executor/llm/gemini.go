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
		return nil, err
	}

	type data struct {
		Urls []string
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Urls: urls}); err != nil {
		zap.S().Errorw("Error while executing Go template", "err", err)
		return nil, err
	}

	processed := result.String()

	zap.S().Debugw("Sending request to LLM", "request", processed)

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

func (gp *GeminiProcessor) MapPage(
	ctx context.Context,
	prompt string,
	model string,
	schema json.RawMessage,
	content string,
) (dto.LLMResponse, error) {
	zap.S().Debugw("Started mapping page")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		zap.S().
			Errorw("Error while parsing prompt into Go template", "err", err)
		return nil, err
	}

	type data struct {
		Content string `json:"content"`
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Content: content}); err != nil {
		zap.S().Errorw("Error while executing template", "err", err)
		return nil, err
	}
	processed := result.String()

	parsedSchema, err := gp.deserializeSchema(schema)
	if err != nil {
		zap.S().
			Errorw("Error while deserializing schema to genai.Schema", "err", err)
		return nil, err
	}

	zap.S().Debugw("LLM request", "request", processed)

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

	text := r.Candidates[0].Content.Parts[0].Text

	var response json.RawMessage
	zap.S().Debugw("LLM response", "response", text)
	if err = json.Unmarshal([]byte(text), &response); err != nil {
		zap.S().Errorw(
			"Error while unmarshalling response",
			"error", err,
		)
		return nil, err
	}

	return response, nil
}

func (gp *GeminiProcessor) ReduceTaskResults(
	ctx context.Context,
	prompt string,
	model string,
	schema json.RawMessage,
	results []json.RawMessage,
) (dto.LLMResponse, error) {
	zap.S().Debugw("Started reducing task results")
	tmpl, err := template.New("prompt").Parse(prompt)
	if err != nil {
		return nil, err
	}

	type data struct {
		Content []string `json:"content"`
	}

	content := functools.Map(results, func(r json.RawMessage) string {
		return string(r)
	})

	parsedSchema, err := gp.deserializeSchema(schema)
	if err != nil {
		return nil, err
	}

	var result bytes.Buffer
	if err = tmpl.Execute(&result, data{Content: content}); err != nil {
		return nil, err
	}
	processed := result.String()
	zap.S().Debugw("LLM request", "request", processed)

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
		return nil, err
	}

	text := r.Candidates[0].Content.Parts[0].Text

	var response json.RawMessage
	zap.S().Debugw("LLM response", "response", text)
	if err = json.Unmarshal([]byte(text), &response); err != nil {
		zap.S().Errorw(
			"Error while unmarshalling response",
			"error", err,
		)
		return nil, err
	}

	return response, nil
}
