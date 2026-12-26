package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"

	"github.com/daulet/tokenizers"
	ort "github.com/yalue/onnxruntime_go"
)

// firstToken and lastToken stand around every window: <bos> and <eos>, as in
// tokenizer.json. The cls_token_id in the model's config.json is wrong.
const (
	firstToken = 2
	lastToken  = 1
)

// wolf is Wolf Defender Base, with its original tokenizer.
type wolf struct {
	tokenizer *tokenizers.Tokenizer
	session   *ort.DynamicAdvancedSession
}

func loadWolf(folder string) (*wolf, error) {
	data, err := os.ReadFile(filepath.Join(folder, "tokenizer.json")) //nolint:gosec // our own image
	if err != nil {
		return nil, fmt.Errorf("load tokenizer: %w", err)
	}
	// A page can contain the text "<eos>". This reads it as text, not as the end.
	tokenizer, err := tokenizers.FromBytes(data, tokenizers.WithEncodeSpecialTokens())
	if err != nil {
		return nil, fmt.Errorf("load tokenizer: %w", err)
	}
	ort.SetSharedLibraryPath("/usr/lib/libonnxruntime.so")
	if err := ort.InitializeEnvironment(ort.WithLogLevelError()); err != nil {
		return nil, fmt.Errorf("start onnx runtime: %w", err)
	}
	options, err := ort.NewSessionOptions()
	if err != nil {
		return nil, fmt.Errorf("session options: %w", err)
	}
	defer func() { _ = options.Destroy() }()
	// GOMAXPROCS follows the container's CPU limit, and ONNX Runtime doesn't.
	if err := options.SetIntraOpNumThreads(runtime.GOMAXPROCS(0)); err != nil {
		return nil, fmt.Errorf("session options: %w", err)
	}
	session, err := ort.NewDynamicAdvancedSession(filepath.Join(folder, "model.onnx"),
		[]string{"input_ids", "attention_mask"}, []string{"logits"}, options)
	if err != nil {
		return nil, fmt.Errorf("load model: %w", err)
	}
	return &wolf{tokenizer: tokenizer, session: session}, nil
}

func (w *wolf) tokens(text string) ([]token, error) {
	encoded, err := w.tokenizer.EncodeWithOptionsErr(text, false, tokenizers.WithReturnOffsets())
	if err != nil {
		return nil, fmt.Errorf("tokenize: %w", err)
	}
	if len(encoded.Offsets) != len(encoded.IDs) {
		return nil, errors.New("tokenize: a place is missing")
	}
	tokens := make([]token, len(encoded.IDs))
	for i, id := range encoded.IDs {
		tokens[i] = token{id: int64(id), from: int(encoded.Offsets[i][0]), to: int(encoded.Offsets[i][1])}
	}
	return tokens, nil
}

func (w *wolf) probability(ctx context.Context, window []token) (float64, error) {
	ids, mask := make([]int64, len(window)+2), make([]int64, len(window)+2)
	ids[0], ids[len(ids)-1] = firstToken, lastToken
	for i, token := range window {
		ids[i+1] = token.id
	}
	for i := range mask {
		mask[i] = 1
	}
	shape := ort.NewShape(1, int64(len(ids)))
	idTensor, err := ort.NewTensor(shape, ids)
	if err != nil {
		return 0, fmt.Errorf("run model: %w", err)
	}
	defer func() { _ = idTensor.Destroy() }()
	maskTensor, err := ort.NewTensor(shape, mask)
	if err != nil {
		return 0, fmt.Errorf("run model: %w", err)
	}
	defer func() { _ = maskTensor.Destroy() }()
	logits, err := ort.NewEmptyTensor[float32](ort.NewShape(1, 2))
	if err != nil {
		return 0, fmt.Errorf("run model: %w", err)
	}
	defer func() { _ = logits.Destroy() }()

	options, err := ort.NewRunOptions()
	if err != nil {
		return 0, fmt.Errorf("run model: %w", err)
	}
	defer func() { _ = options.Destroy() }()
	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(stopped)
		_ = options.Terminate()
	})
	err = w.session.RunWithOptions([]ort.Value{idTensor, maskTensor}, []ort.Value{logits}, options)
	if !stop() {
		<-stopped // It still uses options, which are freed when we return.
	}
	if err != nil {
		return 0, fmt.Errorf("run model: %w", err)
	}
	// The first number is for harmless, the second for an injection.
	values := logits.GetData()
	return 1 / (1 + math.Exp(float64(values[0]-values[1]))), nil
}
